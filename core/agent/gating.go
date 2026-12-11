package agent

// Phase 1 permission-mode enforcement at the tool executor:
//
//	read-only  write/exec tools are refused outright
//	workspace  outside-workspace writes ask the permission service
//	full       writes pass; the permission service can still ask
//	auto       everything passes (the service auto-approves)
//
// Shell commands are gated by their own danger/risk checks plus the
// catastrophic hard deny; the mode only decides whether a write leaves
// the workspace without asking.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/FuYue-WanJie/owltide/core/permode"
	"github.com/FuYue-WanJie/owltide/core/tool"
)

// writePathArg maps a write-class tool to the argument naming its target
// path ("" when the tool has no single file target).
func writePathArg(toolName string) string {
	switch toolName {
	case "write_file", "edit_file":
		return "path"
	}
	return ""
}

// modeDeny reports whether the mode refuses this tool outright
// (read-only) and returns the refusal text.
func (a *Agent) modeDeny(toolName string) (bool, string) {
	mode := a.opts.PermMode
	if mode == "" {
		mode = permode.Default
	}
	if mode != permode.ReadOnly || a.opts.Tools == nil {
		return false, ""
	}
	caps, ok := a.opts.Tools.Caps(toolName)
	if !ok {
		return false, ""
	}
	if caps&(tool.CapWrites|tool.CapExec) != 0 {
		return true, "只读权限模式（read-only）：" + toolName + " 被拒绝。切换到 workspace/full/auto 后再试。"
	}
	return false, ""
}

// outsideWorkspaceApproval reports whether a write-class call needs an
// approval because its target is outside the workspace. It returns
// (needed, allowed).
func (a *Agent) outsideWorkspaceApproval(toolName string, args json.RawMessage) (bool, bool) {
	mode := a.opts.PermMode
	if mode == "" {
		mode = permode.Default
	}
	if mode != permode.Workspace {
		return false, true
	}
	argName := writePathArg(toolName)
	if argName == "" || a.opts.WorkDir == "" {
		return false, true
	}
	var m map[string]any
	if err := json.Unmarshal(args, &m); err != nil {
		return false, true
	}
	raw, _ := m[argName].(string)
	if raw == "" {
		return false, true
	}
	abs := raw
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(a.opts.WorkDir, abs)
	}
	abs = filepath.Clean(abs)
	root := filepath.Clean(a.opts.WorkDir)
	rel, err := filepath.Rel(root, abs)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return false, true
	}
	if a.opts.RequestApproval == nil {
		return true, false
	}
	return true, a.opts.RequestApproval("approval",
		"写工作区外文件："+abs+"（工具 "+toolName+"）")
}
