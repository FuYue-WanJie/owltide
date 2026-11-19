package main

// P2b-M3: `owltide goals` — list the current workspace's goals (id,
// status, title, linked plans, updated) with an optional --json form,
// plus a store health report (goal/plan/todo counts and frontmatter
// validation failures; report-only, never repairs).

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/FuYue-WanJie/owltide/core/goalplan"
	"github.com/FuYue-WanJie/owltide/core/platform"
)

// storeDir is the config-store root (~/.owltide), matching setup().
func storeDir() string { return platform.ConfigDir(platform.New().Home()) }

// runGoalsCmd implements the subcommand.
func runGoalsCmd(args []string) {
	asJSON := false
	dir := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--json":
			asJSON = true
		case args[i] == "--dir" && i+1 < len(args):
			dir = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--dir="):
			dir = strings.TrimPrefix(args[i], "--dir=")
		case args[i] == "--help" || args[i] == "-h":
			fmt.Println("usage: owltide goals [--json] [--dir <config-dir>]")
			return
		default:
			fmt.Fprintf(os.Stderr, "owltide goals: unknown argument %q\n", args[i])
			fmt.Fprintln(os.Stderr, "usage: owltide goals [--json] [--dir <config-dir>]")
			os.Exit(2)
		}
	}
	if dir == "" {
		dir = storeDir()
	}

	if asJSON {
		b, err := goalsJSON(dir)
		if err != nil {
			must(err)
		}
		fmt.Println(string(b))
		return
	}
	goals, rep, err := goalsData(dir)
	if err != nil {
		must(err)
	}

	if len(goals) == 0 {
		fmt.Println("（没有 goal 文档）")
	} else {
		fmt.Printf("%-12s %-9s %-28s %-14s %s\n", "ID", "STATUS", "PLANS", "UPDATED", "TITLE")
		for _, g := range goals {
			plans := strings.Join(g.Plans, ",")
			if plans == "" {
				plans = "-"
			}
			fmt.Printf("%-12s %-9s %-28s %-14s %s\n", g.ID, g.Status, plans, g.Updated, g.Title)
		}
	}
	fmt.Printf("\nstore: goals=%d plans=%d todos=%d\n", rep.Goals, rep.Plans, rep.Todos)
	if len(rep.Invalid) == 0 {
		fmt.Println("frontmatter: all valid")
	} else {
		fmt.Printf("frontmatter failures (%d):\n", len(rep.Invalid))
		for _, e := range rep.Invalid {
			fmt.Printf("  %s: %s\n", e.File, e.Reason)
		}
	}
}

// goalsData is the single read behind both the text and the --json
// forms (and the same goalplan views serve /api/goals and /api/plans).
// todo.md is session-scoped, so the store report covers goals/plans.
func goalsData(dir string) ([]goalplan.GoalView, goalplan.Report, error) {
	m := goalplan.New(dir)
	goals, err := m.GoalViews()
	if err != nil {
		return nil, goalplan.Report{}, err
	}
	rep, err := m.Report("")
	if err != nil {
		return nil, goalplan.Report{}, err
	}
	return goals, rep, nil
}

// goalsJSON renders the --json form: {"goals": [...], "report": {...}}.
func goalsJSON(dir string) ([]byte, error) {
	goals, rep, err := goalsData(dir)
	if err != nil {
		return nil, err
	}
	out := struct {
		Goals  []goalplan.GoalView `json:"goals"`
		Report goalplan.Report     `json:"report"`
	}{Goals: goals, Report: rep}
	return json.MarshalIndent(out, "", "  ")
}
