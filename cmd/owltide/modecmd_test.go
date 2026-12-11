package main

import (
	"testing"

	"github.com/FuYue-WanJie/owltide/core/permode"
)

func TestResolvePermMode(t *testing.T) {
	cases := []struct {
		cfg, override string
		want          permode.Mode
		bad           bool
	}{
		{"", "", permode.Workspace, false},
		{"full", "", permode.Full, false},
		{"full", "auto", permode.Auto, false}, // CLI wins over config
		{"", "yolo", permode.Auto, false},     // alias
		{"auto", "read-only", permode.ReadOnly, false},
		{"bogus", "", "", true},
		{"", "bogus", "", true},
	}
	for _, c := range cases {
		got, err := resolvePermMode(c.cfg, c.override)
		if c.bad {
			if err == nil {
				t.Errorf("resolvePermMode(%q,%q) = %v, want error", c.cfg, c.override, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("resolvePermMode(%q,%q) = %v,%v; want %v", c.cfg, c.override, got, err, c.want)
		}
	}
}

func TestModeCommand(t *testing.T) {
	no := func(string) bool { return false }
	yes := func(string) bool { return true }

	h := permode.NewHolder(permode.Workspace)
	if !handleModeCommand(h, "/mode", nil) || h.Mode() != permode.Workspace {
		t.Fatal("/mode without args must report the current mode only")
	}
	// Escalating to auto without confirmation is cancelled.
	if !handleModeCommand(h, "/mode auto", no) || h.Mode() != permode.Workspace {
		t.Fatal("auto without confirmation must be cancelled")
	}
	if !handleModeCommand(h, "/mode auto", yes) || h.Mode() != permode.Auto {
		t.Fatal("auto with confirmation must switch")
	}
	// Dropping to a lower mode never asks.
	called := false
	ask := func(string) bool { called = true; return true }
	if !handleModeCommand(h, "/mode read-only", ask) || h.Mode() != permode.ReadOnly || called {
		t.Fatal("de-escalation must not prompt")
	}
	if !handleModeCommand(h, "/mode bogus", nil) || h.Mode() != permode.ReadOnly {
		t.Fatal("invalid mode must be rejected without changing state")
	}
	if handleModeCommand(h, "/allow list", nil) {
		t.Fatal("non-/mode lines must pass through")
	}
}
