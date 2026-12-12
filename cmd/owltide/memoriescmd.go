package main

// `owltide memories` (P2b-M10): list / show / forget / prune the
// cross-session memory entries. The same data backs the read-only
// serve endpoint GET /api/memories.

import (
	"fmt"
	"os"
	"strings"

	"github.com/FuYue-WanJie/owltide/core/memory"
	"github.com/FuYue-WanJie/owltide/core/store"
)

// memoryViews is the read-only projection used by serve (ids and
// metadata only; bodies stay on disk).
func memoryViews(st *memory.Store) []map[string]any {
	all, err := st.List()
	if err != nil {
		return nil
	}
	out := make([]map[string]any, 0, len(all))
	for _, e := range all {
		out = append(out, map[string]any{
			"id": e.ID, "scope": e.Scope, "project": e.Project,
			"tags": e.Tags, "status": e.Status,
			"created": e.Created, "updated": e.Updated,
		})
	}
	return out
}

func runMemoriesCmd(args []string) {
	st, err := openStore()
	must(err)
	workDir, _ := os.Getwd()
	mem := memory.New(st.Dir, workDir)
	sub := "list"
	if len(args) > 0 {
		sub = args[0]
	}
	locked := func(id string) bool { return st.IsLocked("memory:" + id + ".md") }
	commit := func(reason string) {
		if _, _, err := st.AutoCommit(store.CommitMeta{Who: "user", Reason: reason}); err != nil {
			fmt.Fprintln(os.Stderr, "warning: memory auto-commit:", err)
		}
	}
	switch sub {
	case "list":
		all, err := mem.List()
		must(err)
		if len(all) == 0 {
			fmt.Println("no memories")
			return
		}
		for _, e := range all {
			status := e.Status
			if status == "" {
				status = "active"
			}
			line := strings.Join(strings.Fields(e.Body), " ")
			if r := []rune(line); len(r) > 60 {
				line = string(r[:60]) + "…"
			}
			fmt.Printf("%s\t%s\t%s\t%s\n", e.ID, e.Scope, status, line)
		}
	case "show":
		if len(args) < 2 {
			fmt.Println("usage: owltide memories show <id>")
			os.Exit(2)
		}
		e, ok, err := mem.Get(args[1])
		must(err)
		if !ok {
			fmt.Println("no such memory:", args[1])
			os.Exit(1)
		}
		fmt.Print(e.Render())
	case "forget":
		if len(args) < 2 {
			fmt.Println("usage: owltide memories forget <id>")
			os.Exit(2)
		}
		ok, err := mem.Forget(args[1], locked)
		must(err)
		if !ok {
			fmt.Println("memory not found or already archived:", args[1])
			return
		}
		commit("memory_forget " + args[1])
		fmt.Println("archived", args[1])
	case "prune":
		n, err := mem.Prune()
		must(err)
		if n > 0 {
			commit("memory_prune")
		}
		fmt.Printf("pruned %d archived memories\n", n)
	default:
		fmt.Println("usage: owltide memories [list|show <id>|forget <id>|prune]")
		os.Exit(2)
	}
}
