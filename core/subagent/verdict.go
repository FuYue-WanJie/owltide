package subagent

// Verifier verdicts (P2b-M5): the verifier role answers with a
// structured verdict line; the manager parses it and records a
// "verified" audit event (plus, via OnVerdict, the persistent verdict
// log the plan-done gate reads).
//
// Accepted spellings: the canonical set is confirmed|rejected|
// inconclusive (task book). The verifier prompt of p2b.md §2 used
// partial|refuted; they are aliases of inconclusive|rejected so an
// older prompt or model paraphrase still lands in a known bucket.

import (
	"strings"
)

// Verdict values recorded in the audit log and the verdict store.
const (
	VerdictConfirmed    = "confirmed"
	VerdictRejected     = "rejected"
	VerdictInconclusive = "inconclusive"
)

// ParseVerdict extracts the first "verdict: <x>" line from a verifier
// summary. Unknown words yield ok=false (never guessed).
func ParseVerdict(summary string) (string, bool) {
	for _, line := range strings.Split(summary, "\n") {
		l := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "#*-` "))
		low := strings.ToLower(l)
		if !strings.HasPrefix(low, "verdict:") {
			continue
		}
		word := strings.TrimSpace(strings.Trim(low[len("verdict:"):], " `*_<>[]()"))
		word = strings.TrimSuffix(word, ".")
		switch {
		case strings.HasPrefix(word, VerdictConfirmed):
			return VerdictConfirmed, true
		case strings.HasPrefix(word, VerdictRejected), strings.HasPrefix(word, "refuted"):
			return VerdictRejected, true
		case strings.HasPrefix(word, VerdictInconclusive), strings.HasPrefix(word, "partial"):
			return VerdictInconclusive, true
		}
		return "", false
	}
	return "", false
}

// verdictRefs splits context refs into plan and goal ids (the only
// forms a verdict is recorded against).
func verdictRefs(refs []string) (plans, goals []string) {
	for _, r := range refs {
		r = strings.TrimSpace(r)
		switch {
		case strings.HasPrefix(r, "plan:"):
			plans = append(plans, strings.TrimPrefix(r, "plan:"))
		case strings.HasPrefix(r, "goal:"):
			goals = append(goals, strings.TrimPrefix(r, "goal:"))
		}
	}
	return plans, goals
}
