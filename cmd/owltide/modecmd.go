package main

// Permission modes on the CLI (phase 1): startup banner, /mode slash
// command and container detection. Mode semantics live in core/permode
// and internal/perm; this file owns the human-facing terminal parts.

import (
	"fmt"
	"os"
	"strings"

	"github.com/FuYue-WanJie/owltide/core/permode"
)

// resolvePermMode applies the CLI override (--mode/--yolo) over the
// config value; empty override means "use config".
func resolvePermMode(cfgMode, override string) (permode.Mode, error) {
	if override != "" {
		return permode.Parse(override)
	}
	return permode.Parse(cfgMode)
}

// inContainer reports whether the process looks containerized// (/.dockerenv, /run/.containerenv, or container markers in cgroup).
// Used only for a warning: it never blocks.
func inContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		return true
	}
	for _, p := range []string{"/proc/1/cgroup", "/proc/self/cgroup"} {
		if b, err := os.ReadFile(p); err == nil {
			s := string(b)
			for _, k := range []string{"docker", "kubepods", "lxc", "containerd", "podman", "libpod"} {
				if strings.Contains(s, k) {
					return true
				}
			}
		}
	}
	return false
}

// printPermissionMode prints the active mode prominently at startup and
// warns (without blocking) when no container environment is detected.
func printPermissionMode(m permode.Mode) {
	fmt.Printf("\n=== 权限模式：%s ===\n", m)
	if m == permode.Auto {
		fmt.Println("自动通行：审批请求自动同意；ask_user 直接按超时处理（模型自行假设并写明）。")
	}
	if !inContainer() {
		fmt.Println("警告：未检测到容器环境（/.dockerenv、/run/.containerenv、cgroup 特征均无）。" +
			"auto 模式下请自行确认运行环境隔离；本警告不阻止启动。")
	}
}

// handleModeCommand handles the chat /mode slash command. Returns false
// when the line is not a /mode command. Switching UP to auto requires a
// second terminal confirmation; the CLI is the only endpoint that can
// do it (Channel and serve never may).
func handleModeCommand(holder *permode.Holder, line string, confirm func(string) bool) bool {
	fields := strings.Fields(line)
	if len(fields) == 0 || fields[0] != "/mode" {
		return false
	}
	if len(fields) < 2 {
		fmt.Printf("当前权限模式：%s（用法：/mode read-only|workspace|full|auto）\n", holder.Mode())
		return true
	}
	m, err := permode.Parse(fields[1])
	if err != nil {
		fmt.Println(err)
		return true
	}
	if m == permode.Auto && holder.Mode() != permode.Auto {
		prompt := "切换到 auto（自动通行）？所有审批将自动同意，ask_user 将按超时处理"
		if confirm == nil || !confirm(prompt) {
			fmt.Println("已取消（权限模式保持 " + string(holder.Mode()) + "）")
			return true
		}
	}
	holder.Set(m, "cli")
	return true
}
