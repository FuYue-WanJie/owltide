package memory

// The memory tools (P2b-M9): memory_save writes one entry through the
// permission service (kind memory_save; auto mode approves immediately),
// memory_forget soft-deletes by id and refuses locked entries. Both are
// main-agent tools; sub-agents only read the injected block.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/FuYue-WanJie/owltide/core/tool"
	"github.com/FuYue-WanJie/owltide/internal/perm"
)

// SaveTool is memory_save.
type SaveTool struct {
	St        *Store
	Perm      *perm.Service
	SessionID string
	// Commit auto-commits the config store after a write.
	Commit func(reason string)
	// Event writes decisions events (id/scope only, never the body).
	Event func(event string, fields map[string]any)
	// Prompt asks the local terminal to approve the save. It runs only
	// when the request is still pending after Ask (auto mode answers
	// first). nil means no answerer: the request times out as a denial.
	Prompt func(body string, tags []string) bool
}

func (SaveTool) Caps() tool.Caps { return tool.CapWrites }

func (SaveTool) Schema() tool.Definition {
	return tool.Definition{Type: "function", Function: tool.FunctionSchema{
		Name: "memory_save",
		Description: "Save one cross-session memory (at most two sentences) that will be " +
			"injected into future sessions. Requires tags. The write goes through user " +
			"approval (auto mode approves immediately). Identical bodies are deduplicated.",
		Parameters: json.RawMessage(`{"type":"object",` +
			`"properties":{"body":{"type":"string","description":"the memory, <= 2 sentences"},` +
			`"tags":{"type":"array","items":{"type":"string"},"description":"keywords for retrieval"},` +
			`"scope":{"type":"string","enum":["project","user"],"description":"project (default; bound to this workspace) or user (global)"}},` +
			`"required":["body","tags"]}`),
	}}
}

func (t *SaveTool) Call(_ context.Context, args json.RawMessage) (string, error) {
	var a struct {
		Body  string   `json:"body"`
		Tags  []string `json:"tags"`
		Scope string   `json:"scope"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return "", err
	}
	if strings.TrimSpace(a.Body) == "" || len(a.Tags) == 0 {
		return "", fmt.Errorf("memory_save: body and tags are required")
	}
	if a.Scope == "" {
		a.Scope = ScopeProject
	}
	// Payload stays in memory only (never in the decisions event).
	if t.Perm != nil {
		req, err := t.Perm.Ask(perm.KindMemorySave,
			perm.Source{Agent: "main", Session: t.SessionID},
			map[string]any{"body": a.Body, "tags": a.Tags, "scope": a.Scope})
		if err != nil {
			return "", err
		}
		// Auto mode (or another endpoint) may have answered already.
		if out, gerr := t.Perm.Get(req.ID); gerr == nil && out.Request.State.Terminal() {
			if out.Request.State != perm.StateApproved {
				return "", fmt.Errorf("memory_save not approved (%s)", out.Request.State)
			}
		} else {
			ok := false
			if t.Prompt != nil {
				ok = t.Prompt(a.Body, a.Tags)
			}
			state := perm.StateDenied
			if ok {
				state = perm.StateApproved
			}
			_, _ = t.Perm.Answer(req.ID, state, "cli")
			out, werr := t.Perm.Wait(context.Background(), req.ID)
			if werr != nil {
				return "", werr
			}
			if out.Request.State != perm.StateApproved {
				return "", fmt.Errorf("memory_save not approved (%s)", out.Request.State)
			}
		}
	}
	e, err := t.St.Save(a.Scope, a.Body, a.Tags, "session:"+t.SessionID)
	if err != nil {
		return "", err
	}
	if t.Commit != nil {
		t.Commit("memory_save " + e.ID)
	}
	if t.Event != nil {
		t.Event("memory_save", map[string]any{"id": e.ID, "scope": e.Scope})
	}
	return fmt.Sprintf("saved %s (%s)", e.ID, e.Scope), nil
}

// ForgetTool is memory_forget.
type ForgetTool struct {
	St        *Store
	SessionID string
	// Locked reports whether a memory id is in the protected set.
	Locked func(id string) bool
	Commit func(reason string)
	Event  func(event string, fields map[string]any)
}

func (ForgetTool) Caps() tool.Caps { return tool.CapWrites }

func (ForgetTool) Schema() tool.Definition {
	return tool.Definition{Type: "function", Function: tool.FunctionSchema{
		Name:        "memory_forget",
		Description: "Soft-delete a memory by id (status: archived). Locked memories are refused.",
		Parameters: json.RawMessage(`{"type":"object",` +
			`"properties":{"id":{"type":"string","description":"memory id (mem-...)"}},` +
			`"required":["id"]}`),
	}}
}

func (t *ForgetTool) Call(_ context.Context, args json.RawMessage) (string, error) {
	var a struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return "", err
	}
	ok, err := t.St.Forget(a.ID, t.Locked)
	if err != nil {
		return "", err
	}
	if !ok {
		return fmt.Sprintf("memory %s not found or already archived", a.ID), nil
	}
	if t.Commit != nil {
		t.Commit("memory_forget " + a.ID)
	}
	if t.Event != nil {
		t.Event("memory_forget", map[string]any{"id": a.ID})
	}
	return "archived " + a.ID, nil
}
