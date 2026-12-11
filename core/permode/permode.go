// Package permode defines the four permission modes (phase 1) and the
// runtime holder that lets `/mode` switch them mid-session.
//
// Modes:
//
//	read-only  reads only; writes and shell are refused
//	workspace  writes inside the workspace; outside writes and risk
//	           commands go through the permission service (legacy)
//	full       writes anywhere; risk commands still ask
//	auto       every approval / plan_approval / memory_save / goal_unblock
//	           is approved immediately by the "auto" answerer; ask_user
//	           returns the timeout semantic. Locks, budgets, loop
//	           detection, secretscan, channel read-only and the
//	           catastrophic set still apply.
package permode

import (
	"fmt"
	"strings"
	"sync"
)

// Mode is one permission mode.
type Mode string

const (
	ReadOnly  Mode = "read-only"
	Workspace Mode = "workspace"
	Full      Mode = "full"
	Auto      Mode = "auto"
)

// Default is the mode used when nothing is configured: the legacy
// behavior.
const Default = Workspace

// Parse validates a mode name. "yolo" is accepted as an alias for auto
// (CLI --yolo). Empty input yields Default.
func Parse(s string) (Mode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return Default, nil
	case "read-only", "readonly", "read_only", "ro":
		return ReadOnly, nil
	case "workspace", "ws":
		return Workspace, nil
	case "full":
		return Full, nil
	case "auto", "yolo":
		return Auto, nil
	}
	return "", fmt.Errorf("unknown permission mode %q (want read-only|workspace|full|auto)", s)
}

// Writable reports whether the mode allows write-class tools at all.
func (m Mode) Writable() bool { return m != ReadOnly }

// Holder stores the current mode for the runtime. It is safe for
// concurrent use: the permission service consults it per request and
// the chat loop switches it.
type Holder struct {
	mu       sync.RWMutex
	mode     Mode
	onChange func(from, to Mode, by string)
}

// NewHolder returns a holder initialized to mode.
func NewHolder(mode Mode) *Holder { return &Holder{mode: mode} }

// Mode returns the current mode.
func (h *Holder) Mode() Mode {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.mode
}

// IsAuto reports whether the current mode is auto (perm.Autoer).
func (h *Holder) IsAuto() bool { return h.Mode() == Auto }

// SetOnChange installs the audit/notification callback (mode_changed).
func (h *Holder) SetOnChange(fn func(from, to Mode, by string)) {
	h.mu.Lock()
	h.onChange = fn
	h.mu.Unlock()
}

// Set switches the mode and reports the transition. by names the actor
// ("cli", "serve", ...). No-op transitions are silent.
func (h *Holder) Set(to Mode, by string) {
	h.mu.Lock()
	from := h.mode
	h.mode = to
	fn := h.onChange
	h.mu.Unlock()
	if from != to && fn != nil {
		fn(from, to, by)
	}
}
