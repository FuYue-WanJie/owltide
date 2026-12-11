package agent

import (
	"encoding/json"
	"testing"

	"github.com/FuYue-WanJie/owltide/core/config"
	"github.com/FuYue-WanJie/owltide/core/permode"
	"github.com/FuYue-WanJie/owltide/core/tool"
)

func writeRegistry(t *testing.T) *tool.Registry {
	t.Helper()
	reg := tool.NewRegistry()
	for _, p := range []*probeTool{
		{name: "read_file", caps: tool.CapReads},
		{name: "write_file", caps: tool.CapWrites},
		{name: "run_shell", caps: tool.CapExec},
	} {
		if err := reg.Register(p); err != nil {
			t.Fatal(err)
		}
	}
	return reg
}

func TestModeDenyReadOnly(t *testing.T) {
	reg := writeRegistry(t)
	cases := []struct {
		mode permode.Mode
		tool string
		want bool
	}{
		{permode.ReadOnly, "read_file", false},
		{permode.ReadOnly, "write_file", true},
		{permode.ReadOnly, "run_shell", true},
		{permode.Workspace, "write_file", false},
		{permode.Full, "run_shell", false},
		{permode.Auto, "write_file", false},
	}
	for _, c := range cases {
		a := New(Options{Config: config.Default(), Tools: reg, PermMode: c.mode})
		if got, _ := a.modeDeny(c.tool); got != c.want {
			t.Errorf("mode=%s tool=%s deny=%v, want %v", c.mode, c.tool, got, c.want)
		}
	}
}

// TestOutsideWorkspaceApproval: workspace mode asks before writing
// outside the workspace; auto/full never ask; a refused approval denies.
func TestOutsideWorkspaceApproval(t *testing.T) {
	inside := json.RawMessage(`{"path":"notes.md"}`)
	outside := json.RawMessage(`{"path":"/etc/hosts"}`)
	for _, c := range []struct {
		name     string
		mode     permode.Mode
		path     json.RawMessage
		approve  *bool
		wantNeed bool
		wantOK   bool
	}{
		{"inside", permode.Workspace, inside, nil, false, true},
		{"outside-approved", permode.Workspace, outside, boolp(true), true, true},
		{"outside-refused", permode.Workspace, outside, boolp(false), true, false},
		{"outside-no-answerer", permode.Workspace, outside, nil, true, false},
		{"outside-full", permode.Full, outside, nil, false, true},
		{"outside-auto", permode.Auto, outside, nil, false, true},
	} {
		var asked bool
		opts := Options{
			Config:   config.Default(),
			Tools:    writeRegistry(t),
			WorkDir:  "/work/project",
			PermMode: c.mode,
		}
		if c.approve != nil {
			opts.RequestApproval = func(kind, detail string) bool {
				asked = true
				return *c.approve
			}
		}
		a := New(opts)
		need, ok := a.outsideWorkspaceApproval("write_file", c.path)
		if need != c.wantNeed || ok != c.wantOK {
			t.Errorf("%s: need=%v ok=%v, want need=%v ok=%v", c.name, need, ok, c.wantNeed, c.wantOK)
		}
		if c.approve != nil && asked != c.wantNeed {
			t.Errorf("%s: asked=%v, want %v", c.name, asked, c.wantNeed)
		}
	}
}

func boolp(b bool) *bool { return &b }
