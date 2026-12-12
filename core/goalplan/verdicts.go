package goalplan

// Verifier verdicts (P2b-M5): the sub-agent manager parses a verifier's
// structured verdict and hands it here through Hooks.OnVerdict-style
// callbacks. The log is a plain JSONL file under ~/.owltide/logs (never
// committed); the plan-done gate reads the latest record for a plan id.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// VerdictConfirmed is the only verdict that satisfies the plan-done
// gate. (The subagent package owns the full vocabulary; goalplan only
// needs this one word, so no import cycle.)
const VerdictConfirmed = "confirmed"

// VerdictRecord is one parsed verifier result.
type VerdictRecord struct {
	TS      string `json:"ts"`
	Plan    string `json:"plan,omitempty"`
	Goal    string `json:"goal,omitempty"`
	Verdict string `json:"verdict"`
	Sub     string `json:"sub"`
}

// VerdictLog is the append-only verdict store (one JSONL file).
type VerdictLog struct {
	Path string
	// Now overrides the clock (tests); nil means time.Now.
	Now func() time.Time
}

// NewVerdictLog returns a log at path (the file is created lazily).
func NewVerdictLog(path string) *VerdictLog { return &VerdictLog{Path: path} }

// Append records one verdict for every plan/goal id among refs. It is a
// no-op (nil error) when refs name neither.
func (v *VerdictLog) Append(refs []string, verdict, sub string) error {
	if v == nil || v.Path == "" {
		return nil
	}
	now := v.Now
	if now == nil {
		now = time.Now
	}
	var lines []byte
	for _, r := range refs {
		r = strings.TrimSpace(r)
		rec := VerdictRecord{Verdict: verdict, Sub: sub, TS: now().UTC().Format(time.RFC3339)}
		switch {
		case strings.HasPrefix(r, "plan:"):
			rec.Plan = strings.TrimPrefix(r, "plan:")
		case strings.HasPrefix(r, "goal:"):
			rec.Goal = strings.TrimPrefix(r, "goal:")
		default:
			continue
		}
		if rec.Plan == "" && rec.Goal == "" {
			continue
		}
		b, err := json.Marshal(rec)
		if err != nil {
			return err
		}
		lines = append(append(lines, b...), '\n')
	}
	if len(lines) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(v.Path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(v.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(lines)
	return err
}

// LastFor returns the latest verdict recorded for a plan id (last line
// wins; malformed lines are skipped).
func (v *VerdictLog) LastFor(planID string) (string, bool) {
	if v == nil || v.Path == "" || planID == "" {
		return "", false
	}
	data, err := os.ReadFile(v.Path)
	if err != nil {
		return "", false
	}
	verdict, found := "", false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var rec VerdictRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue
		}
		if rec.Plan == planID {
			verdict, found = rec.Verdict, true
		}
	}
	return verdict, found
}
