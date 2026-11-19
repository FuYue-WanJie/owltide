package main

// P2b-M3: `owltide goals` renders the same goalplan views as the serve
// endpoints, plus a report-only store health check.

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/FuYue-WanJie/owltide/internal/serve"

	"github.com/FuYue-WanJie/owltide/core/goalplan"
)

func goalsFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	m := goalplan.New(dir)
	g, err := m.Create(goalplan.KindGoal, "ship", "s-1", "Ship the feature\n- [ ] tests", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Create(goalplan.KindPlan, "ship-steps", "s-1", "- [ ] implement", g.ID); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGoalsDataSharesViews(t *testing.T) {
	dir := goalsFixture(t)
	goals, rep, err := goalsData(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(goals) != 1 || goals[0].Title != "Ship the feature" || goals[0].Status != goalplan.StatusActive {
		t.Fatalf("goals = %+v", goals)
	}
	if len(goals[0].Plans) != 1 {
		t.Fatalf("linked plans = %v", goals[0].Plans)
	}
	if rep.Goals != 1 || rep.Plans != 1 || len(rep.Invalid) != 0 {
		t.Fatalf("report = %+v", rep)
	}
}

func TestGoalsJSONShape(t *testing.T) {
	dir := goalsFixture(t)
	b, err := goalsJSON(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Goals []struct {
			ID     string   `json:"id"`
			Status string   `json:"status"`
			Title  string   `json:"title"`
			Plans  []string `json:"plans"`
		} `json:"goals"`
		Report struct {
			Goals int `json:"goals"`
			Plans int `json:"plans"`
		} `json:"report"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("bad JSON: %v\n%s", err, b)
	}
	if len(got.Goals) != 1 || got.Goals[0].ID == "" || len(got.Goals[0].Plans) != 1 {
		t.Fatalf("goals json = %+v", got.Goals)
	}
	if got.Report.Goals != 1 || got.Report.Plans != 1 {
		t.Fatalf("report json = %+v", got.Report)
	}
}

// TestGoalsCLIEntry runs the real main dispatch in an isolated process, so
// os.Exit failures and accidental setup/model initialization are observable.
func TestGoalsCLIEntry(t *testing.T) {
	if os.Getenv("OWLTIDE_GOALS_TEST_PROCESS") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"owltide"}, os.Args[i+1:]...)
			main()
			os.Exit(0)
		}
	}
	t.Fatal("missing CLI arguments")
}

func goalsCLI(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestGoalsCLIEntry$", "--", "goals"}, args...)...)
	cmd.Env = append(os.Environ(), "OWLTIDE_GOALS_TEST_PROCESS=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil || stderr.Len() != 0 {
		t.Fatalf("goals %v: err = %v, stderr = %s, stdout = %s", args, err, stderr.String(), out)
	}
	return string(out)
}

// Snapshot the entire store, including modes and modification times, to catch
// repairs, migrations, initialization, commits, or writes to healthy documents.
func goalsStoreSnapshot(t *testing.T, dir string) any {
	t.Helper()
	type entry struct {
		Mode     fs.FileMode
		Modified int64
		Data     string
	}
	out := map[string]entry{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		var data []byte
		if !d.IsDir() {
			data, err = os.ReadFile(path)
			if err != nil {
				return err
			}
		}
		out[path] = entry{Mode: info.Mode(), Modified: info.ModTime().UnixNano(), Data: string(data)}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestGoalsCLIReadOnly(t *testing.T) {
	for _, broken := range []bool{false, true} {
		name := "healthy"
		if broken {
			name = "broken"
		}
		t.Run(name, func(t *testing.T) {
			dir := goalsFixture(t)
			if broken {
				for name, body := range map[string]string{
					"goals/20260101-broken.md": "no frontmatter",
					"plans/20260102-torn.md":   "---\nkind: plan\nid: p-0000",
				} {
					if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			before := goalsStoreSnapshot(t, dir)
			m := goalplan.New(dir)
			wantGoals, wantReport, err := goalsData(dir)
			if err != nil {
				t.Fatal(err)
			}
			if broken && (wantReport.Goals != 2 || wantReport.Plans != 2 || len(wantReport.Invalid) != 2) {
				t.Fatalf("broken store report = %+v", wantReport)
			}
			var got struct {
				Goals  []goalplan.GoalView `json:"goals"`
				Report goalplan.Report     `json:"report"`
			}
			out := goalsCLI(t, "--json", "--dir="+dir)
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("JSON: %v\n%s", err, out)
			}
			if !reflect.DeepEqual(got.Goals, wantGoals) || !reflect.DeepEqual(got.Report, wantReport) {
				t.Fatalf("CLI JSON = %+v; want goals %+v, report %+v", got, wantGoals, wantReport)
			}
			// Exercise the HTTP handlers with the same live Manager callbacks.
			state := &serve.State{}
			wireGoalPlanViews(state, m)
			sv := serve.New(serve.Sessions{Dir: filepath.Join(dir, "sessions")}, state)
			for _, path := range []string{"/api/goals", "/api/plans"} {
				rec := httptest.NewRecorder()
				sv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
				if rec.Code != 200 {
					t.Fatalf("%s status = %d: %s", path, rec.Code, rec.Body.String())
				}
				var want any = got.Goals
				if path == "/api/plans" {
					want, err = m.PlanViews()
					if err != nil {
						t.Fatal(err)
					}
				}
				b, err := json.Marshal(want)
				if err != nil {
					t.Fatal(err)
				}
				if strings.TrimSpace(rec.Body.String()) != string(b) {
					t.Fatalf("%s = %s; want %s", path, rec.Body.String(), b)
				}
			}
			text := goalsCLI(t, "--dir", dir)
			for _, want := range []string{"ID", "STATUS", "PLANS", "UPDATED", "TITLE", wantGoals[0].ID, wantGoals[0].Plans[0], wantGoals[0].Status, wantGoals[0].Updated, "Ship the feature", "todos=0"} {
				if !strings.Contains(text, want) {
					t.Fatalf("text missing %q:\n%s", want, text)
				}
			}
			if broken {
				if !strings.Contains(text, "store: goals=2 plans=2 todos=0") || !strings.Contains(text, "frontmatter failures (2):") {
					t.Fatalf("missing health report:\n%s", text)
				}
				for _, entry := range wantReport.Invalid {
					if !strings.Contains(text, entry.File+": "+entry.Reason) {
						t.Fatalf("text hides failure %+v:\n%s", entry, text)
					}
				}
			} else if !strings.Contains(text, "store: goals=1 plans=1 todos=0") || !strings.Contains(text, "frontmatter: all valid") {
				t.Fatalf("missing clean health report:\n%s", text)
			}
			if after := goalsStoreSnapshot(t, dir); !reflect.DeepEqual(after, before) {
				t.Fatalf("read commands changed store: before=%+v after=%+v", before, after)
			}
		})
	}
}

func TestGoalsCLIEmptyStoreReadOnly(t *testing.T) {
	for _, missing := range []bool{false, true} {
		dir := t.TempDir()
		root := dir
		if missing {
			dir = filepath.Join(root, "missing")
		}
		before := goalsStoreSnapshot(t, root)
		out := goalsCLI(t, "--json", "--dir", dir)
		var got struct {
			Goals  []goalplan.GoalView `json:"goals"`
			Report goalplan.Report     `json:"report"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		if got.Goals == nil || len(got.Goals) != 0 || got.Report.Goals != 0 || got.Report.Plans != 0 || got.Report.Todos != 0 || got.Report.Invalid == nil || len(got.Report.Invalid) != 0 {
			t.Fatalf("empty JSON = %s", out)
		}
		text := goalsCLI(t, "--dir="+dir)
		for _, want := range []string{"（没有 goal 文档）", "store: goals=0 plans=0 todos=0", "frontmatter: all valid"} {
			if !strings.Contains(text, want) {
				t.Fatalf("text missing %q:\n%s", want, text)
			}
		}
		if after := goalsStoreSnapshot(t, root); !reflect.DeepEqual(after, before) {
			t.Fatalf("empty read commands changed store: before=%+v after=%+v", before, after)
		}
	}
}

// The report flags broken frontmatter but never repairs it.
func TestGoalsReportIsReportOnly(t *testing.T) {
	dir := goalsFixture(t)
	bad := filepath.Join(dir, "goals", "20260101-broken.md")
	if err := os.WriteFile(bad, []byte("no frontmatter"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, rep, err := goalsData(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Invalid) != 1 || rep.Invalid[0].File != "goals/20260101-broken.md" {
		t.Fatalf("invalid = %+v", rep.Invalid)
	}
	data, err := os.ReadFile(bad)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "no frontmatter" {
		t.Fatalf("report repaired the file: %q", data)
	}
}
