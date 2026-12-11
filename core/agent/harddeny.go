package agent

// Phase 1 hard-deny backstop: the catastrophic command set is refused at
// the executor, regardless of permission mode (auto included). The
// permission modes gate "waiting on the human" requests; this gate is
// not part of that table and cannot be answered away.

import (
	"encoding/json"

	"github.com/FuYue-WanJie/owltide/core/tool"
)

// hardDeny reports whether a tool call belongs to the non-overridable
// catastrophic set. run_shell is the only tool whose arguments can spell
// a command today; other tools are not affected.
func hardDeny(toolName string, args json.RawMessage) bool {
	if toolName != "run_shell" {
		return false
	}
	var a struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return false
	}
	return tool.IsCatastrophicCommand(a.Command)
}
