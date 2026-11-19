package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/FuYue-WanJie/owltide/core/agent"
	"github.com/FuYue-WanJie/owltide/core/compaction"
	"github.com/FuYue-WanJie/owltide/core/config"
	"github.com/FuYue-WanJie/owltide/core/model"
	"github.com/FuYue-WanJie/owltide/core/sessionlog"
	"github.com/FuYue-WanJie/owltide/core/tool"
)

// Exercise the actual --resume restoration function, then compare the
// complete next provider request with the uninterrupted agent's request.
// Both provider calls are served locally; no real model is contacted.
func TestResumeCLIReplaysCompactedProviderContext(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	const sid = "cli-resume-compact"
	requests := make(chan []model.Message, 16)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []model.Message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		requests <- req.Messages
		w.Header().Set("Content-Type", "text/event-stream")
		body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": strings.Repeat("completed answer ", 100)}}}})
		_, _ = w.Write(append(append([]byte("data: "), body...), []byte("\n\ndata: [DONE]\n\n")...))
	}))
	defer srv.Close()
	log, err := sessionlog.Open(sessionsDir(), sid)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	manager := compaction.New(filepath.Join(storeDir(), "compaction"), sid)
	cfg := config.Default()
	cfg.Model.BaseURL = srv.URL
	opts := agent.Options{Config: cfg, Client: model.NewClient(srv.URL, "", nil), Tools: tool.NewRegistry(), SessionID: sid, SessLog: log,
		Compact: &agent.CompactOptions{ContextTokens: 400, Ratio: .7, Persist: manager.AppendBatch}}
	live := agent.New(opts)
	for i := 0; i < 5; i++ {
		if _, err := live.Run(context.Background(), strings.Repeat("task ", 150)); err != nil {
			t.Fatal(err)
		}
		<-requests
	}
	recs, warn, err := manager.Load()
	if err != nil || warn != "" || len(recs) < 2 {
		t.Fatalf("need repeated committed folds: records=%d warning=%q error=%v", len(recs), warn, err)
	}
	resumedOpts := opts
	resumedOpts.SessLog = nil
	resumedOpts.Compact = &agent.CompactOptions{ContextTokens: 400, Ratio: 0}
	resumed := agent.New(resumedOpts)
	restoreSession(resumed, sid)
	if _, err := live.Run(context.Background(), "continue after interruption"); err != nil {
		t.Fatal(err)
	}
	want := <-requests
	if _, err := resumed.Run(context.Background(), "continue after interruption"); err != nil {
		t.Fatal(err)
	}
	got := <-requests
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("--resume next request differs: got %d messages, want %d", len(got), len(want))
	}
}
