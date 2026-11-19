package agent

// P2b-M6 end-to-end (fake model server): a long multi-turn task under a
// small context window must compact at turn boundaries, persist records
// and still finish. The fake server is local — no real model calls.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/FuYue-WanJie/owltide/core/compaction"
	"github.com/FuYue-WanJie/owltide/core/config"
	"github.com/FuYue-WanJie/owltide/core/model"
	"github.com/FuYue-WanJie/owltide/core/tool"
)

func TestCompactionEndToEnd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("line of big content for compaction e2e test\n", 400)), 0600); err != nil {
		t.Fatal(err)
	}
	var calls int32
	var outputs int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "text/event-stream")
		var req struct {
			Messages []model.Message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		for _, m := range req.Messages {
			if m.Role == model.RoleTool && m.Name == "read_file" && strings.Contains(m.Content, "line of big content") {
				atomic.AddInt32(&outputs, 1)
			}
			if strings.Contains(m.Content, "ERROR:") {
				t.Errorf("tool call failed: %s", m.Content)
			}
		}
		var body string
		if n%5 != 0 {
			// Every step asks for one more file read. The arguments
			// differ each step so the loop detector does not (correctly)
			// stop an identical repeat.
			args, _ := json.Marshal(map[string]any{"path": path, "hint": n})
			tc := map[string]any{"id": "c" + string(rune('a'+n%26)), "type": "function",
				"function": map[string]any{"name": "read_file",
					"arguments": string(args)}}
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
				"delta": map[string]any{"tool_calls": []any{tc}}}}})
			body = "data: " + string(b) + "\n\ndata: [DONE]\n\n"
		} else {
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
				"delta": map[string]any{"content": "任务完成：所有步骤已执行。" + strings.Repeat("完成说明", 120)}}}})
			body = "data: " + string(b) + "\n\ndata: [DONE]\n\n"
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	reg := tool.NewRegistry()
	_ = reg.Register(tool.ReadFile{})
	cfg := config.Default()
	cfg.Budget.MaxTurns = 40
	cfg.Model.BaseURL = srv.URL
	cfg.Model.Name = "fake-model"
	opts := agentOptions(cfg, model.NewClient(srv.URL, "k", nil), reg, nil)
	opts.WorkDir = dir
	var recs []compaction.Record
	var folds int32
	// Small window: the spilled excerpts alone cross the threshold.
	opts.Compact = &CompactOptions{
		ContextTokens: 1000, Ratio: 0.7,
		Persist: func(rs []compaction.Record) error { recs = append(recs, rs...); return nil },
		OnFold:  func(res compaction.Result) { atomic.AddInt32(&folds, 1) },
	}
	a := New(opts)
	for turn := 0; turn < 3; turn++ {
		final, err := a.Run(context.Background(), "长任务第"+string(rune('1'+turn))+"轮：读取 big.txt 并汇总")
		if err != nil {
			t.Fatalf("run %d error: %v", turn, err)
		}
		if !strings.Contains(final, "任务完成") {
			t.Fatalf("run %d did not complete: %q", turn, final)
		}
	}
	if atomic.LoadInt32(&folds) == 0 {
		t.Fatal("compaction never fired")
	}
	if atomic.LoadInt32(&outputs) == 0 {
		t.Fatal("no successful file read reached the model")
	}
	if len(recs) == 0 {
		t.Fatal("no compaction records")
	}
	if a.messages[0].Role != model.RoleSystem {
		t.Fatalf("system prompt lost after folds: head=%q", a.messages[0].Role)
	}
}
