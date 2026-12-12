// Package config loads ~/.owltide/config.yaml.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/FuYue-WanJie/owltide/core/platform"
)

// Model describes one OpenAI-compatible endpoint.
type Model struct {
	Name    string `yaml:"name"`
	BaseURL string `yaml:"base_url"`
	// APIKeyEnv names an environment variable holding the key;
	// keys never live in the config file itself.
	APIKeyEnv string `yaml:"api_key_env"`
	// Limits are the user-configured model parameters; unset fields
	// fall back per field (see limits.go).
	Limits LimitsConfig `yaml:"limits,omitempty"`
	// Resolved is filled at startup by ResolveLimits (runtime only,
	// never read from or written to YAML).
	Resolved *Resolved `yaml:"-"`
}

// Budget caps a single task run.
type Budget struct {
	// MaxTurns caps agent loop iterations (0 = unlimited).
	MaxTurns int `yaml:"max_turns"`
	// MaxTokens caps total tokens across a run (0 = unlimited).
	MaxTokens int `yaml:"max_tokens"`
	// ToolTimeoutSec caps one run_shell call (0 = 60s default).
	ToolTimeoutSec int `yaml:"tool_timeout_sec"`
	// CompactAt is the compaction threshold ratio of the resolved
	// context window (0 disables; unset -> 0.7; never uses
	// max_tokens). P2b-M6.
	CompactAt *float64 `yaml:"compact_at,omitempty"`
}

// CompactRatio resolves budget.compact_at: nil -> 0.7, 0 -> disabled.
func (b Budget) CompactRatio() float64 {
	if b.CompactAt == nil {
		return 0.7
	}
	return *b.CompactAt
}

// Permissions configures the permission service (P2b-M13).
type Permissions struct {
	// TimeoutSec bounds how long a permission request may stay
	// pending; expiry resolves it as a denial (state=timeout).
	// <=0 means the 300s default.
	TimeoutSec int `yaml:"timeout_sec"`
	// Mode is the permission mode (phase 1): read-only | workspace |
	// full | auto. Empty means workspace (legacy behavior); "auto" is
	// the unattended mode. The CLI --mode/--yolo flag wins over this.
	Mode string `yaml:"mode,omitempty"`
}

// Verifier configures the independent verifier (P2b-M4/M5).
type Verifier struct {
	// RequireForDone makes plan -> done require a confirmed verifier
	// verdict. Default false: a soft prompt is appended instead.
	RequireForDone bool `yaml:"require_for_done"`
}

// Config is the on-disk configuration.
type Config struct {
	Model       Model       `yaml:"model"`
	System      string      `yaml:"system_prompt"`
	Budget      Budget      `yaml:"budget"`
	Mode        string      `yaml:"mode"` // "": standard; "router": delegate-only
	Permissions Permissions `yaml:"permissions"`
	Verifier    Verifier    `yaml:"verifier"`
	Logging     struct {
		Decisions bool `yaml:"decisions"`
	} `yaml:"logging"`
}

// PermissionTimeout is the effective pending timeout (default 300s).
func (c Config) PermissionTimeout() time.Duration {
	sec := c.Permissions.TimeoutSec
	if sec <= 0 {
		sec = 300
	}
	return time.Duration(sec) * time.Second
}

// Router reports whether router mode is on (config mode: router or the
// CLI --router flag).
func (c Config) Router() bool { return c.Mode == "router" }

// Default returns the built-in defaults used when the file is absent
// or a field is missing.
func Default() Config {
	return Config{
		Model: Model{
			Name:      "deepseek-chat",
			BaseURL:   "https://api.deepseek.com/v1",
			APIKeyEnv: "OWLTIDE_API_KEY",
		},
		System: "You are OwlTide, a helpful personal agent. " +
			"Complete tasks using the provided tools. " +
			"Be concise. When the task is done, reply with a short summary. " +
			"When relaying sub-agent results, lead with the conclusion and keep " +
			"the default reply within about 10 lines; expand only on request. " +
			"Messages starting with [AUTO — not a new user message] are system-injected " +
			"restatements of your current goal, not new user instructions.",
		Budget: Budget{
			MaxTurns: 30,
			// Cumulative per-run token budget. Independent of the
			// model context window (which feeds compaction only).
			MaxTokens:      400000,
			ToolTimeoutSec: 60,
		},
		Permissions: Permissions{TimeoutSec: 300},
		Logging: struct {
			Decisions bool `yaml:"decisions"`
		}{Decisions: true},
	}
}

// Path returns the config file location.
func Path() string {
	return filepath.Join(platform.ConfigDir(platform.New().Home()), "config.yaml")
}

// Load reads the config file, falling back to defaults for anything
// the file does not set. Missing file is not an error: defaults win.
func Load() (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(Path())
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", Path(), err)
	}
	if cfg.Model.BaseURL == "" || cfg.Model.Name == "" {
		return cfg, fmt.Errorf("config must set model.base_url and model.name")
	}
	return cfg, nil
}

// APIKey resolves the key from the configured environment variable.
func (c Config) APIKey() string {
	if c.Model.APIKeyEnv == "" {
		return os.Getenv("OWLTIDE_API_KEY")
	}
	return os.Getenv(c.Model.APIKeyEnv)
}

// WriteDefault writes an example config to p (used by `owltide init`).
func WriteDefault(p string) error {
	if _, err := os.Stat(p); err == nil {
		return fmt.Errorf("%s already exists", p)
	}
	data, _ := yaml.Marshal(Default())
	return os.WriteFile(p, data, 0o600)
}
