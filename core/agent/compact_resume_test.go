package agent

// P2b-M7: --resume rebuild. The conversation is rebuilt from the
// session log and the persisted compaction records are replayed on top,
// so the resumed context is message-for-message identical to the
// compacted one at the moment the process was interrupted.

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/FuYue-WanJie/owltide/core/compaction"
	"github.com/FuYue-WanJie/owltide/core/config"
	"github.com/FuYue-WanJie/owltide/core/model"
	"github.com/FuYue-WanJie/owltide/core/sessionlog"
	"github.com/FuYue-WanJie/owltide/core/tool"
)

func TestResumeReplaysCompaction(t *testing.T) {
	const sid = "sess-m7"
	root := t.TempDir()
	log, err := sessionlog.Open(root, sid)
	if err != nil {
		t.Fatal(err)
	}
	mgr := compaction.New(t.TempDir(), sid)

	cfg := config.Default()
	cfg.Model.BaseURL = "https://x"
	opts := agentOptions(cfg, model.NewClient("https://x", "k", nil), tool.NewRegistry(), nil)
	opts.SessionID = sid
	opts.SessLog = log
	opts.Compact = &CompactOptions{
		ContextTokens: 200, Ratio: 0.7,
		Persist: mgr.AppendBatch,
	}
	a := New(opts)

	turn := func(i int) {
		a.logMsg(model.Message{Role: model.RoleUser,
			Content: "task " + string(rune('a'+i)) + strings.Repeat("u", 300)})
		a.logMsg(model.Message{Role: model.RoleAssistant,
			Content: "reply " + string(rune('a'+i)) + strings.Repeat("r", 300)})
	}
	for i := 0; i < 4; i++ {
		turn(i)
	}
	if !a.maybeCompact() {
		t.Fatal("first fold expected")
	}
	for i := 4; i < 8; i++ {
		turn(i)
	}
	if !a.maybeCompact() {
		t.Fatal("second fold expected")
	}
	live := append([]model.Message(nil), a.messages...)
	_ = log.Close()

	// The process died here. Rebuild from what is on disk.
	msgs, warn, err := sessionlog.RebuildWithWarning(filepath.Join(root, sid, "messages.jsonl"))
	if err != nil || warn != "" {
		t.Fatalf("rebuild: %v %q", err, warn)
	}
	recs, rwarn, err := mgr.Load()
	if err != nil || rwarn != "" {
		t.Fatalf("load records: %v %q", err, rwarn)
	}
	if len(recs) < 2 {
		t.Fatalf("expected at least two persisted records, got %d", len(recs))
	}

	opts2 := opts
	opts2.SessLog = nil
	b := New(opts2)
	b.RestoreHistoryRepaired(msgs)
	if w := b.ApplyCompaction(recs); w != "" {
		t.Fatalf("apply: %s", w)
	}

	if b.messages[0].Role != model.RoleSystem {
		t.Fatalf("resumed history must start with the system prompt, got %q", b.messages[0].Role)
	}
	if len(b.messages) != len(live) {
		t.Fatalf("resumed %d messages, live %d", len(b.messages), len(live))
	}
	for i := range live {
		if b.messages[i].Role != live[i].Role || b.messages[i].Content != live[i].Content ||
			len(b.messages[i].ToolCalls) != len(live[i].ToolCalls) {
			t.Fatalf("message %d differs:\nresumed=%q\nlive=%q",
				i, b.messages[i].Content, live[i].Content)
		}
	}
}

// TestResumeReplaysMicroPlaceholders: the micro level (old large tool
// outputs replaced by placeholders) is also reproduced byte-for-byte on
// resume — the placeholder text carries the tool name, the argument
// digest and the original length.
func TestResumeReplaysMicroPlaceholders(t *testing.T) {
	const sid = "sess-m7-micro"
	root := t.TempDir()
	log, err := sessionlog.Open(root, sid)
	if err != nil {
		t.Fatal(err)
	}
	mgr := compaction.New(t.TempDir(), sid)

	cfg := config.Default()
	cfg.Model.BaseURL = "https://x"
	opts := agentOptions(cfg, model.NewClient("https://x", "k", nil), tool.NewRegistry(), nil)
	opts.SessionID = sid
	opts.SessLog = log
	// Budget 5600 tokens worth of bytes: the micro level alone has to
	// bring four 12k tool outputs under it.
	opts.Compact = &CompactOptions{ContextTokens: 8000, Ratio: 0.7, Persist: mgr.AppendBatch}
	a := New(opts)

	for i := 0; i < 4; i++ {
		id := "tc" + string(rune('a'+i))
		a.logMsg(model.Message{Role: model.RoleUser, Content: "task " + id})
		a.logMsg(model.Message{Role: model.RoleAssistant, ToolCalls: []model.ToolCall{{
			ID: id, Type: "function",
			Function: model.Function{Name: "run_shell", Arguments: `{"command":"ls"}`},
		}}})
		a.logMsg(model.Message{Role: model.RoleTool, Name: "run_shell", ToolCallID: id,
			Content: strings.Repeat("output ", 1700)})
		a.logMsg(model.Message{Role: model.RoleAssistant, Content: "done " + id})
	}
	if !a.maybeCompact() {
		t.Fatal("micro compaction expected")
	}
	placeholders := 0
	for _, m := range a.messages {
		if strings.HasPrefix(m.Content, "[旧工具输出已压缩]") {
			placeholders++
		}
	}
	if placeholders == 0 {
		t.Fatal("no placeholder installed")
	}
	live := append([]model.Message(nil), a.messages...)
	_ = log.Close()

	msgs, warn, err := sessionlog.RebuildWithWarning(filepath.Join(root, sid, "messages.jsonl"))
	if err != nil || warn != "" {
		t.Fatalf("rebuild: %v %q", err, warn)
	}
	recs, rwarn, err := mgr.Load()
	if err != nil || rwarn != "" {
		t.Fatalf("load records: %v %q", err, rwarn)
	}
	opts2 := opts
	opts2.SessLog = nil
	b := New(opts2)
	b.RestoreHistoryRepaired(msgs)
	if w := b.ApplyCompaction(recs); w != "" {
		t.Fatalf("apply: %s", w)
	}
	if len(b.messages) != len(live) {
		t.Fatalf("resumed %d messages, live %d", len(b.messages), len(live))
	}
	for i := range live {
		if b.messages[i].Content != live[i].Content {
			t.Fatalf("message %d differs:\nresumed=%q\nlive=%q",
				i, b.messages[i].Content, live[i].Content)
		}
	}
}

func TestCompactionCommitFailureKeepsHistory(t *testing.T) {
	a, _ := compactAgent(t, 200, .7)
	for i := 0; i < 4; i++ {
		a.logMsg(model.Message{Role: model.RoleUser, Content: strings.Repeat("u", 500)})
		a.logMsg(model.Message{Role: model.RoleAssistant, Content: strings.Repeat("r", 500)})
	}
	before := append([]model.Message(nil), a.messages...)
	events := 0
	a.opts.Compact.Persist = func([]compaction.Record) error { return errors.New("injected commit failure") }
	a.opts.Compact.OnFold = func(compaction.Result) { events++ }
	if a.maybeCompact() || a.compactErr == nil {
		t.Fatal("failed commit installed a new view")
	}
	if !reflect.DeepEqual(before, a.messages) || len(a.compactRecords) != 0 || events != 0 {
		t.Fatal("failed commit changed history, records, or events")
	}
}

func TestAsyncDeliveryAndRepeatedFoldResume(t *testing.T) {
	const sid = "async-fold"
	root := t.TempDir()
	log, err := sessionlog.Open(root, sid)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	mgr := compaction.New(t.TempDir(), sid)
	a, _ := compactAgent(t, 500, .7)
	a.opts.SessLog = log
	a.opts.Compact.Persist = mgr.AppendBatch
	events := 0
	a.opts.Compact.OnFold = func(r compaction.Result) {
		events++
		if r.Messages != nil || r.NewRecords != nil || r.Level == "" || len(r.Span) != 2 {
			t.Error("decision payload must only contain fold metadata")
		}
	}
	for i := 0; i < 8; i++ {
		// The manager durably writes a pair between two main-agent writes.
		a.logMsg(model.Message{Role: model.RoleUser, Content: strings.Repeat("user task ", 100)})
		call, result := NewResultToolCall(string(rune('a'+i)), strings.Repeat("delivered original ", 100))
		if err := log.AppendMessages(call, result); err != nil {
			t.Fatal(err)
		}
		a.PushResult(call, result)
		a.logMsg(model.Message{Role: model.RoleAssistant, Content: strings.Repeat("answer ", 100)})
		_ = a.viewForModel()
		if i == 3 || i == 7 {
			if !a.maybeCompact() {
				t.Fatal("expected fold")
			}
		}
	}
	if events == 0 {
		t.Fatal("no metadata events")
	}
	full, err := log.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	recs, warn, err := mgr.Load()
	if err != nil || warn != "" {
		t.Fatalf("load: %v %s", err, warn)
	}
	b, _ := compactAgent(t, 500, .7)
	b.RestoreHistoryRepaired(full)
	if warn := b.ApplyCompaction(recs); warn != "" {
		t.Fatal(warn)
	}
	if !reflect.DeepEqual(a.messages, b.messages) {
		t.Fatal("async delivered messages or repeated folds differ after resume")
	}
	// Continue after resume, then compact again with the same source map.
	b.opts.SessLog = log
	b.opts.Compact.Persist = mgr.AppendBatch
	for i := 0; i < 4; i++ {
		b.logMsg(model.Message{Role: model.RoleUser, Content: strings.Repeat("continued ", 100)})
		b.logMsg(model.Message{Role: model.RoleAssistant, Content: strings.Repeat("continued reply ", 100)})
	}
	if !b.maybeCompact() {
		t.Fatal("post-resume fold expected")
	}
	full, err = log.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	recs, warn, err = mgr.Load()
	if err != nil || warn != "" {
		t.Fatal("cannot load continued records")
	}
	c, _ := compactAgent(t, 500, .7)
	c.RestoreHistoryRepaired(full)
	if warn := c.ApplyCompaction(recs); warn != "" {
		t.Fatal(warn)
	}
	if !reflect.DeepEqual(b.messages, c.messages) {
		t.Fatal("post-resume compaction coordinates drifted")
	}
}
