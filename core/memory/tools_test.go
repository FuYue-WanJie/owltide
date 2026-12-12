package memory

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/FuYue-WanJie/owltide/core/permode"
	"github.com/FuYue-WanJie/owltide/internal/perm"
)

type autoOn bool

func (a autoOn) IsAuto() bool { return bool(a) }

// TestSaveToolPermission: auto mode saves without a prompt; without auto
// the terminal prompt decides; events carry ids only.
func TestSaveToolPermission(t *testing.T) {
	st := New(t.TempDir(), "/work/proj")
	svc := perm.New(perm.Options{Timeout: 2 * time.Second})
	h := permode.NewHolder(permode.Auto)
	svc.SetAutoer(h)
	var events []map[string]any
	tool := &SaveTool{
		St: st, Perm: svc, SessionID: "s1",
		Event: func(_ string, f map[string]any) { events = append(events, f) },
		Prompt: func(string, []string) bool {
			t.Fatal("auto mode must not prompt")
			return false
		},
	}
	out, err := tool.Call(context.Background(), json.RawMessage(`{"body":"auto saved","tags":["x"]}`))
	if err != nil || !strings.Contains(out, "saved") {
		t.Fatalf("auto save: %q %v", out, err)
	}
	if len(events) != 1 || events[0]["id"] == nil {
		t.Fatalf("events = %v", events)
	}
	if _, leaked := events[0]["body"]; leaked {
		t.Fatal("event must not carry the body")
	}

	// Non-auto: a refused prompt denies, an accepted one saves.
	h.Set(permode.Workspace, "test")
	refuse := &SaveTool{St: st, Perm: svc, SessionID: "s1", Prompt: func(string, []string) bool { return false }}
	if _, err := refuse.Call(context.Background(), json.RawMessage(`{"body":"denied save","tags":["x"]}`)); err == nil {
		t.Fatal("refused prompt must deny the save")
	}
	accept := &SaveTool{St: st, Perm: svc, SessionID: "s1", Prompt: func(string, []string) bool { return true }}
	if _, err := accept.Call(context.Background(), json.RawMessage(`{"body":"accepted save","tags":["x"]}`)); err != nil {
		t.Fatal(err)
	}
}

// TestForgetToolLocked: the tool routes the lock check.
func TestForgetToolLocked(t *testing.T) {
	st := New(t.TempDir(), "/work/proj")
	e, err := st.Save(ScopeProject, "remember", []string{"x"}, "s")
	if err != nil {
		t.Fatal(err)
	}
	ft := &ForgetTool{St: st, Locked: func(string) bool { return true }}
	if _, err := ft.Call(context.Background(), json.RawMessage(`{"id":"`+e.ID+`"}`)); err == nil {
		t.Fatal("locked memory must be refused")
	}
	ft.Locked = func(string) bool { return false }
	if out, err := ft.Call(context.Background(), json.RawMessage(`{"id":"`+e.ID+`"}`)); err != nil || !strings.Contains(out, "archived") {
		t.Fatalf("forget: %q %v", out, err)
	}
}
