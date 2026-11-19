package compaction

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/FuYue-WanJie/owltide/core/model"
)

func TestMicroOverBudgetWithoutFoldPersists(t *testing.T) {
	full := msgsOf(2, 5000)
	res := Compact(full, Options{ContextTokens: 100, Ratio: 0.7})
	if !res.Changed || res.Level != "micro" || len(res.NewRecords) == 0 || res.After == 0 {
		t.Fatalf("micro-only metadata missing: %+v", res)
	}
	got, warn := ApplyRecords(full, res.NewRecords)
	if warn != "" || !reflect.DeepEqual(got, res.Messages) {
		t.Fatalf("replay drift: %s", warn)
	}
	if !reflect.DeepEqual(full[4:], res.Messages[4:]) {
		t.Fatal("latest turn was touched")
	}
}

func TestFoldPreservesSystemAndOriginalLocator(t *testing.T) {
	raw := msgsOf(5, 3000)
	sys := model.Message{Role: model.RoleSystem, Content: "fixed system instructions"}
	full := append([]model.Message{sys}, raw...)
	res := Compact(full, Options{ContextTokens: 400, Ratio: 0.7, SourceOffset: -1})
	if res.Level != "turn" || !reflect.DeepEqual(res.Messages[0], sys) {
		t.Fatal("system prompt lost")
	}
	summary := res.Messages[1].Content
	if !strings.Contains(summary, `context_expand {"from":0,"to":11}`) {
		t.Fatalf("missing original locator: %s", summary)
	}
	got, warn := ApplyRecords(raw, res.NewRecords)
	if warn != "" || !reflect.DeepEqual(got, res.Messages[1:]) {
		t.Fatalf("raw-log replay drift: %s", warn)
	}
}

func TestControlPromptDoesNotSplitToolBatch(t *testing.T) {
	full := []model.Message{
		{Role: model.RoleUser, Content: "task"},
		{Role: model.RoleAssistant, ToolCalls: []model.ToolCall{
			{ID: "a", Function: model.Function{Name: "read_file", Arguments: "{}"}},
			{ID: "b", Function: model.Function{Name: "read_file", Arguments: "{}"}},
		}},
		{Role: model.RoleTool, ToolCallID: "a", Name: "read_file", Content: strings.Repeat("a", 2000)},
		{Role: model.RoleUser, Content: "System: you are repeating the same tool call with the same result. Change approach, or summarize and finish."},
		{Role: model.RoleTool, ToolCallID: "b", Name: "read_file", Content: strings.Repeat("b", 2000)},
		{Role: model.RoleAssistant, Content: "done"},
	}
	full = append(full, msgsOf(3, 2000)...)
	res := Compact(full, Options{ContextTokens: 200, Ratio: .7})
	if res.Level != "turn" {
		t.Fatal("expected complete-turn fold")
	}
	got, warn := ApplyRecords(full, res.NewRecords)
	if warn != "" || !reflect.DeepEqual(got, res.Messages) {
		t.Fatalf("tool-batch replay drift: %s", warn)
	}
	for _, r := range res.NewRecords {
		if r.Level == "turn" && r.Span[1] < 5 {
			t.Fatalf("split batch: %v", r.Span)
		}
	}
}

func TestIncompleteTurnBlocksPrefixFold(t *testing.T) {
	full := []model.Message{
		{Role: model.RoleUser, Content: "unfinished"},
		{Role: model.RoleAssistant, ToolCalls: []model.ToolCall{{ID: "dangling", Function: model.Function{Name: "read_file"}}}},
	}
	full = append(full, msgsOf(5, 5000)...)
	res := Compact(full, Options{ContextTokens: 100, Ratio: .7})
	for _, r := range res.NewRecords {
		if r.Level == "turn" {
			t.Fatalf("fold crossed an unfinished turn: %v", r.Span)
		}
	}
	if !reflect.DeepEqual(res.Messages[:2], full[:2]) {
		t.Fatal("unfinished turn changed")
	}
	_, warn := ApplyRecords(full, []Record{{Level: "turn", Span: []int{0, 1}, Summary: "bad"}})
	if warn == "" {
		t.Fatal("unsafe replay span accepted")
	}
}

func TestSummaryUTF8AndSpillRefsSurviveDisk(t *testing.T) {
	full := msgsOf(8, 3000)
	for i := range full {
		if full[i].Role == model.RoleUser {
			full[i].Content = strings.Repeat("原文摘要", 300)
		}
		if full[i].Role == model.RoleTool {
			full[i].Content += " spill:ref0123456789"
		}
	}
	res := Compact(full, Options{ContextTokens: 400, Ratio: .7})
	if res.Level != "turn" {
		t.Fatal("expected fold")
	}
	for _, r := range res.NewRecords {
		if r.Level == "turn" && (!utf8.ValidString(r.Summary) || len(r.Summary) > SummaryLimit || !strings.Contains(r.Summary, "spill:ref0123456789")) {
			t.Fatalf("invalid/truncated summary metadata: %q", r.Summary)
		}
	}
	m := New(t.TempDir(), "unicode")
	if err := m.AppendBatch(res.NewRecords); err != nil {
		t.Fatal(err)
	}
	recs, warn, err := m.Load()
	if err != nil || warn != "" {
		t.Fatalf("load: %v %s", err, warn)
	}
	got, warn := ApplyRecords(full, recs)
	if warn != "" || !reflect.DeepEqual(got, res.Messages) {
		t.Fatalf("disk replay drift: %s", warn)
	}
}

func TestAtomicBatchAppendAfterTornTail(t *testing.T) {
	dir := t.TempDir()
	m := New(dir, "torn")
	one := Record{Level: "micro", Span: []int{2, 2}}
	if err := m.AppendBatch([]Record{one, one}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "torn.jsonl")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.WriteString(`{"records":[`); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	recs, warn, err := m.Load()
	if err != nil || warn == "" || len(recs) != 2 {
		t.Fatalf("partial batch exposed: %d %q %v", len(recs), warn, err)
	}
	if err := m.Append(one); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(after), string(before)) {
		t.Fatal("committed summary bytes rewritten")
	}
	recs, warn, err = m.Load()
	if err != nil || warn != "" || len(recs) != 3 {
		t.Fatalf("tail blocked later records: %d %q %v", len(recs), warn, err)
	}
}
