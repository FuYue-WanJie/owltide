package memory

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	return New(t.TempDir(), "/work/proj")
}

func TestSaveDedupe(t *testing.T) {
	s := newStore(t)
	e, err := s.Save(ScopeProject, "OwlTide uses Go.", []string{"owltide", "go"}, "session:s1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(e.ID, "mem-") || e.Project == "" {
		t.Fatalf("entry = %+v", e)
	}
	if _, err := s.Save(ScopeProject, "OwlTide uses Go.", []string{"other"}, "session:s2"); err == nil ||
		!strings.Contains(err.Error(), "deduplicated") {
		t.Fatalf("duplicate body must be refused, got %v", err)
	}
	// Same body in another scope is a different entry.
	if _, err := s.Save(ScopeUser, "OwlTide uses Go.", []string{"go"}, "session:s2"); err != nil {
		t.Fatalf("other scope: %v", err)
	}
}

func TestSaveValidation(t *testing.T) {
	s := newStore(t)
	if _, err := s.Save(ScopeProject, "", []string{"x"}, ""); err == nil {
		t.Fatal("empty body must be refused")
	}
	if _, err := s.Save(ScopeProject, "body", nil, ""); err == nil {
		t.Fatal("missing tags must be refused")
	}
	if _, err := s.Save("galaxy", "body", []string{"x"}, ""); err == nil {
		t.Fatal("bad scope must be refused")
	}
	// Invalid scope dirs must not be created.
	if _, err := s.List(); err != nil {
		t.Fatal(err)
	}
}

// TestRenderProjectScoped: only this workspace's project memories plus
// user memories are injected; archived entries never are.
func TestRenderProjectScoped(t *testing.T) {
	s := newStore(t)
	if _, err := s.Save(ScopeProject, "project fact", []string{"a"}, "s"); err != nil {
		t.Fatal(err)
	}
	u, err := s.Save(ScopeUser, "user fact", []string{"b"}, "s")
	if err != nil {
		t.Fatal(err)
	}
	other := New(s.Root, "/work/other")
	block := other.Render("", 20)
	if strings.Contains(block, "project fact") {
		t.Fatalf("another workspace's memory leaked:\n%s", block)
	}
	if !strings.Contains(block, "user fact") {
		t.Fatalf("user memory missing:\n%s", block)
	}
	if _, err := s.Forget(u.ID, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s.Render("", 20), "user fact") {
		t.Fatal("archived memory must not be injected")
	}
}

// TestRenderLimitKeepsNewest: over the limit the block keeps at most
// limit lines (newest first when scores tie).
func TestRenderLimitKeepsNewest(t *testing.T) {
	s := newStore(t)
	for i := 0; i < 25; i++ {
		body := fmt.Sprintf("fact number %02d", i)
		if _, err := s.Save(ScopeProject, body, []string{"common"}, "s"); err != nil {
			t.Fatal(err)
		}
	}
	block := s.Render("unrelated task", 20)
	n := strings.Count(block, "- [mem-")
	if n != 20 {
		t.Fatalf("injected %d entries, want 20:\n%s", n, block)
	}
}

// TestRenderTopKByTags: over the limit, entries whose tags match the task
// words win over newer unrelated ones.
func TestRenderTopKByTags(t *testing.T) {
	s := newStore(t)
	var target Entry
	for i := 0; i < 21; i++ {
		e, err := s.Save(ScopeProject, fmt.Sprintf("fact %02d", i), []string{"misc"}, "s")
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			target = e // oldest, would lose a pure newest-first cut
		}
	}
	// Give the oldest entry a task-matching tag by rewriting it.
	target.Tags = []string{"compaction"}
	if err := atomicWrite(target.Path, []byte(target.Render())); err != nil {
		t.Fatal(err)
	}
	block := s.Render("how does compaction work", 20)
	if !strings.Contains(block, target.ID) {
		t.Fatalf("tag-matching entry %s must survive top-K:\n%s", target.ID, block)
	}
}

// TestRenderBudget: the block never exceeds InjectBudget.
func TestRenderBudget(t *testing.T) {
	s := newStore(t)
	for i := 0; i < 20; i++ {
		if _, err := s.Save(ScopeProject, fmt.Sprintf("%03d %s", i, strings.Repeat("x", 400)), []string{"big"}, "s"); err != nil {
			t.Fatal(err)
		}
	}
	block := s.Render("", 20)
	if len(block) > InjectBudget+len("\n\n## Relevant memories\n") {
		t.Fatalf("block too large: %d", len(block))
	}
}

// TestForgetLocked: a locked memory is never forgotten; an unlocked one
// is archived (soft delete, file kept).
func TestForgetLocked(t *testing.T) {
	s := newStore(t)
	e, err := s.Save(ScopeProject, "keep me", []string{"x"}, "s")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Forget(e.ID, func(string) bool { return true }); err == nil {
		t.Fatal("locked memory must not be forgotten")
	}
	got, ok, _ := s.Get(e.ID)
	if !ok || !got.Active() {
		t.Fatal("locked memory must stay active")
	}
	ok2, err := s.Forget(e.ID, func(string) bool { return false })
	if err != nil || !ok2 {
		t.Fatalf("forget: %v %v", ok2, err)
	}
	got, _, _ = s.Get(e.ID)
	if got.Active() {
		t.Fatal("forgotten memory must be archived")
	}
	if _, err := os.Stat(got.Path); err != nil {
		t.Fatal("soft delete must keep the file")
	}
	if n, err := s.Prune(); err != nil || n != 1 {
		t.Fatalf("prune = %d, %v", n, err)
	}
}

// TestInjectionStable: the rendered block is byte-identical across calls
// (it feeds the stable prefix) and ApplyToSystem only appends.
func TestInjectionStable(t *testing.T) {
	s := newStore(t)
	if _, err := s.Save(ScopeProject, "stable fact", []string{"x"}, "s"); err != nil {
		t.Fatal(err)
	}
	a := s.ApplyToSystem("SYS", "task")
	b := s.ApplyToSystem("SYS", "task")
	if a != b || !strings.HasPrefix(a, "SYS") || !strings.Contains(a, "stable fact") {
		t.Fatalf("unstable or malformed injection:\n%q\n%q", a, b)
	}
}
