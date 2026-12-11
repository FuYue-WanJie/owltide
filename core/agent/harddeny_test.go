package agent

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/FuYue-WanJie/owltide/core/config"
	"github.com/FuYue-WanJie/owltide/core/model"
	"github.com/FuYue-WanJie/owltide/core/tool"
)

// probeTool is a minimal Tool with explicit caps and a side effect.
type probeTool struct {
	name   string
	caps   tool.Caps
	onCall func()
}

// Caps implements tool.Capability.
func (p *probeTool) Caps() tool.Caps { return p.caps }

func (p *probeTool) Schema() tool.Definition {
	return tool.Definition{Type: "function", Function: tool.FunctionSchema{
		Name:       p.name,
		Parameters: json.RawMessage(`{"type":"object","properties":{}}`),
	}}
}

func (p *probeTool) Call(context.Context, json.RawMessage) (string, error) {
	if p.onCall != nil {
		p.onCall()
	}
	return "ran", nil
}

func TestHardDeny(t *testing.T) {
	cases := []struct {
		tool string
		args string
		want bool
	}{
		{"run_shell", `{"command":"rm -rf /"}`, true},
		{"run_shell", `{"command":"mkfs.ext4 /dev/sda1"}`, true},
		{"run_shell", `{"command":"git push --force origin main"}`, true},
		{"run_shell", `{"command":"rm -rf ./build"}`, false},
		{"run_shell", `{"command":"ls -la"}`, false},
		{"read_file", `{"path":"/"}`, false},
		{"run_shell", `not json`, false},
	}
	for _, c := range cases {
		if got := hardDeny(c.tool, json.RawMessage(c.args)); got != c.want {
			t.Errorf("hardDeny(%s, %s) = %v, want %v", c.tool, c.args, got, c.want)
		}
	}
}

// TestExecToolDeniesCatastrophic: the executor refuses the call in every
// mode (there is no mode input here at all) and reports through the
// audit sink; the tool never runs.
func TestExecToolDeniesCatastrophic(t *testing.T) {
	reg := tool.NewRegistry()
	ran := false
	if err := reg.Register(&probeTool{name: "run_shell", onCall: func() { ran = true }}); err != nil {
		t.Fatal(err)
	}
	var audited []string
	a := New(Options{
		Config: config.Default(),
		Tools:  reg,
		OnCatastrophic: func(name string) {
			audited = append(audited, name)
		},
	})
	rec := a.execTool(t.Context(), model.ToolCall{
		ID: "c1",
		Function: model.Function{
			Name:      "run_shell",
			Arguments: `{"command":"rm -rf /"}`,
		},
	})
	if ran {
		t.Fatal("catastrophic command must not reach the tool")
	}
	if rec.Error == "" {
		t.Fatal("record must carry the denial")
	}
	if len(audited) != 1 || audited[0] != "run_shell" {
		t.Fatalf("audited = %v", audited)
	}
	last := a.messages[len(a.messages)-1]
	if last.Role != model.RoleTool {
		t.Fatalf("last message role = %s", last.Role)
	}
}
