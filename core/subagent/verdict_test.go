package subagent

import "testing"

func TestParseVerdict(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"verdict: confirmed\nchecks:\n- ran go test", VerdictConfirmed, true},
		{"verdict: rejected", VerdictRejected, true},
		{"verdict: refuted", VerdictRejected, true},
		{"verdict: inconclusive", VerdictInconclusive, true},
		{"verdict: partial", VerdictInconclusive, true},
		{"**verdict: confirmed**", VerdictConfirmed, true},
		{"VERDICT: Confirmed.", VerdictConfirmed, true},
		{"no verdict here", "", false},
		{"verdict: maybe", "", false},
	}
	for _, c := range cases {
		got, ok := ParseVerdict(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("ParseVerdict(%q) = %q,%v; want %q,%v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestVerdictRefs(t *testing.T) {
	plans, goals := verdictRefs([]string{"plan:p-1", "goal:g-2", "spill:abc", "notes.md", "plan:p-3"})
	if len(plans) != 2 || plans[0] != "p-1" || plans[1] != "p-3" {
		t.Fatalf("plans = %v", plans)
	}
	if len(goals) != 1 || goals[0] != "g-2" {
		t.Fatalf("goals = %v", goals)
	}
}
