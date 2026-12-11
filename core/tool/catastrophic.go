package tool

// Catastrophic command set (phase 1): the small, HARD-DENY subset that
// even auto mode cannot pass. IsRiskCommand stays the confirmation
// trigger; this is narrower and is refused outright by the executor.
//
// Members: recursive delete of / or the home root, mkfs, dd to a block
// device, shutdown/reboot/power/halt, and git push --force to
// main/master. Static evaluation and wrapper peeling are shared with
// risk.go; anything dynamic is treated as catastrophic (fail closed in
// the conservative direction).

import (
	"path/filepath"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// IsCatastrophicCommand reports whether cmd belongs to the hard-deny
// set. Unparseable input is NOT automatically catastrophic (that would
// deny every typo); dynamic words inside a matching shape are.
func IsCatastrophicCommand(cmd string) bool {
	return isCatastrophic(cmd, 0)
}

func isCatastrophic(cmd string, depth int) bool {
	if depth > 8 {
		return true // runaway nesting: fail closed
	}
	prog, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil {
		return false
	}
	cat := false
	syntax.Walk(prog, func(node syntax.Node) bool {
		if cat {
			return false
		}
		c, ok := node.(*syntax.CallExpr)
		if !ok {
			return true
		}
		ev := evalWords(c.Args)
		if len(ev.words) == 0 {
			return true
		}
		// Privilege escalation: judge the wrapped payload.
		rest, _ := peelWrappersEv(ev)
		if len(rest.words) == 0 {
			return true
		}
		if catCall(rest.words, rest.dynami) {
			cat = true
			return false
		}
		if body, ok := wrappedBody(rest.words); ok && isCatastrophic(body, depth+1) {
			cat = true
			return false
		}
		return true
	})
	return cat
}

// catCall checks one statically-peeled simple command. dynami marks
// words that could not be evaluated; a dynamic word in a dangerous
// position counts as catastrophic.
func catCall(words []string, dynami []bool) bool {
	base := filepath.Base(strings.TrimPrefix(words[0], "\\"))
	dyn := func(i int) bool { return i < len(dynami) && dynami[i] }

	switch {
	case base == "rm":
		recursive, force := false, false
		var targets []string
		for i, w := range words[1:] {
			if strings.HasPrefix(w, "-") && w != "--" {
				if strings.Contains(w, "r") || strings.Contains(w, "R") || w == "--recursive" {
					recursive = true
				}
				if strings.Contains(w, "f") || w == "--force" {
					force = true
				}
				continue
			}
			if w == "--" {
				continue
			}
			if dyn(i + 1) {
				return true // rm -rf $X: unknowable target
			}
			targets = append(targets, w)
		}
		if !(recursive && force) {
			return false
		}
		for _, t := range targets {
			if isRootTarget(t) {
				return true
			}
		}
	case base == "mkfs" || strings.HasPrefix(base, "mkfs."):
		return true
	case base == "dd":
		for i, w := range words[1:] {
			if strings.HasPrefix(w, "of=/dev/") {
				return true
			}
			if w == "of=" && i+2 < len(words) && strings.HasPrefix(words[i+2], "/dev/") {
				return true
			}
			if dyn(i + 1) {
				return true
			}
		}
	case base == "shutdown", base == "reboot", base == "poweroff", base == "halt":
		return true
	case base == "git":
		// git [-C x] [-c k=v] push --force ... main|master
		args := words[1:]
		skip := map[string]bool{"-C": true, "-c": true, "--git-dir": true, "--work-tree": true}
		for len(args) > 0 && strings.HasPrefix(args[0], "-") {
			if skip[args[0]] {
				args = args[1:]
				if len(args) > 0 {
					args = args[1:]
				}
				continue
			}
			args = args[1:]
		}
		if len(args) == 0 || args[0] != "push" {
			return false
		}
		force := false
		var refs []string
		for _, a := range args[1:] {
			if a == "-f" || a == "--force" || strings.HasPrefix(a, "--force-with-lease") {
				force = true
				continue
			}
			if strings.HasPrefix(a, "-") {
				continue
			}
			refs = append(refs, a)
		}
		if !force {
			return false
		}
		if len(refs) == 0 {
			return false // force push of current branch: not provably main
		}
		for _, r := range refs {
			last := r
			if i := strings.LastIndex(r, ":"); i >= 0 {
				last = r[i+1:]
			}
			last = strings.TrimPrefix(last, "refs/heads/")
			if last == "main" || last == "master" {
				return true
			}
		}
	}
	return false
}

// isRootTarget matches / and the home root (the real home is $HOME;
// static text may spell it or use ~).
func isRootTarget(t string) bool {
	if t == "/" || t == "//" || t == "/*" {
		return true
	}
	if t == "~" || t == "~/" || strings.HasPrefix(t, "~/") || t == "$HOME" || t == "${HOME}" ||
		t == "$HOME/" || t == "${HOME}/" {
		return true
	}
	return false
}
