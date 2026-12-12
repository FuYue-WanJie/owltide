// Package memory implements cross-session memory (P2b-M9/M10): small
// Markdown entries under ~/.owltide/memory/<scope>/, injected into the
// session's stable prefix once at startup.
//
// File format (frontmatter + one-line body):
//
//	---
//	kind: memory
//	id: mem-<date>-<rand>
//	scope: project | user
//	project: <workdir hash prefix>   # project scope only
//	tags: [owltide, go]
//	created: RFC3339
//	updated: RFC3339
//	source: session:<id>
//	status: active | archived
//	---
//	<body: at most two sentences>
//
// Writes go through the memory_save tool (permission service kind
// memory_save), so the config store auto-commit and `owltide changes`
// show exactly what the model remembered. memory_forget is a soft
// delete (status: archived); a locked memory can never be forgotten.
package memory

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Scopes.
const (
	ScopeProject = "project"
	ScopeUser    = "user"
)

// StatusArchived marks a forgotten (soft-deleted) entry.
const StatusArchived = "archived"

// DefaultLimit is how many entries are injected at most.
const DefaultLimit = 20

// InjectBudget caps the total characters of the injected block.
const InjectBudget = 4000

// Entry is one memory document.
type Entry struct {
	ID      string
	Scope   string
	Project string
	Tags    []string
	Created string
	Updated string
	Source  string
	Status  string
	Body    string
	Path    string
}

// Active reports whether the entry is not archived.
func (e Entry) Active() bool { return e.Status != StatusArchived }

// Store reads and writes the memory directory of one config root.
type Store struct {
	Root    string // ~/.owltide
	WorkDir string // current workspace (project scope binding)
	Now     func() time.Time
}

// New returns a store rooted at the config dir.
func New(root, workDir string) *Store {
	return &Store{Root: root, WorkDir: workDir}
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// ProjectKey is the workspace binding for project-scoped memories:
// the first 12 hex chars of sha256(absolute workdir). Stable across
// sessions in the same directory, different elsewhere.
func ProjectKey(workDir string) string {
	abs, err := filepath.Abs(workDir)
	if err != nil {
		abs = workDir
	}
	sum := sha256.Sum256([]byte(filepath.Clean(abs)))
	return hex.EncodeToString(sum[:])[:12]
}

// dir is memory/<scope>.
func (s *Store) dir(scope string) string { return filepath.Join(s.Root, "memory", scope) }

// projectOf returns the binding for an entry's scope.
func (s *Store) projectOf(scope string) string {
	if scope == ScopeProject {
		return ProjectKey(s.WorkDir)
	}
	return ""
}

// Save writes one memory entry. Tags are required; the body is deduped
// by sha256 within the same scope (and project): an identical body is
// refused, not stored twice.
func (s *Store) Save(scope, body string, tags []string, source string) (Entry, error) {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		scope = ScopeProject
	}
	if scope != ScopeProject && scope != ScopeUser {
		return Entry{}, fmt.Errorf("memory: scope must be %q or %q", ScopeProject, ScopeUser)
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return Entry{}, fmt.Errorf("memory: body is required")
	}
	var clean []string
	for _, t := range tags {
		t = strings.TrimSpace(strings.ToLower(t))
		if t != "" {
			clean = append(clean, t)
		}
	}
	if len(clean) == 0 {
		return Entry{}, fmt.Errorf("memory: at least one tag is required")
	}
	proj := s.projectOf(scope)
	sum := sha256.Sum256([]byte(body))
	existing, err := s.List()
	if err != nil {
		return Entry{}, err
	}
	for _, e := range existing {
		if e.Scope != scope || e.Project != proj {
			continue
		}
		other := sha256.Sum256([]byte(strings.TrimSpace(e.Body)))
		if other == sum {
			return Entry{}, fmt.Errorf("memory: identical entry already saved as %s (deduplicated)", e.ID)
		}
	}
	now := s.now().UTC()
	e := Entry{
		ID:      fmt.Sprintf("mem-%s-%s", now.Format("20060102"), randHex(4)),
		Scope:   scope,
		Project: proj,
		Tags:    clean,
		Created: now.Format(time.RFC3339Nano),
		Updated: now.Format(time.RFC3339Nano),
		Source:  source,
		Status:  "active",
		Body:    body,
	}
	e.Path = filepath.Join(s.dir(scope), e.ID+".md")
	if err := os.MkdirAll(filepath.Dir(e.Path), 0o755); err != nil {
		return Entry{}, err
	}
	if err := atomicWrite(e.Path, []byte(e.Render())); err != nil {
		return Entry{}, err
	}
	return e, nil
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())[:n*2]
	}
	return hex.EncodeToString(b)
}

// Render serializes the entry (frontmatter + body).
func (e Entry) Render() string {
	var b strings.Builder
	b.WriteString("---\nkind: memory\n")
	b.WriteString("id: " + e.ID + "\n")
	b.WriteString("scope: " + e.Scope + "\n")
	if e.Project != "" {
		b.WriteString("project: " + e.Project + "\n")
	}
	b.WriteString("tags: [" + strings.Join(e.Tags, ", ") + "]\n")
	b.WriteString("created: " + e.Created + "\n")
	b.WriteString("updated: " + e.Updated + "\n")
	if e.Source != "" {
		b.WriteString("source: " + e.Source + "\n")
	}
	status := e.Status
	if status == "" {
		status = "active"
	}
	b.WriteString("status: " + status + "\n---\n")
	b.WriteString(strings.TrimSpace(e.Body) + "\n")
	return b.String()
}

// List reads every entry (both scopes), newest first.
func (s *Store) List() ([]Entry, error) {
	var out []Entry
	for _, scope := range []string{ScopeProject, ScopeUser} {
		dir := s.dir(scope)
		ents, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, de := range ents {
			if de.IsDir() || !strings.HasSuffix(de.Name(), ".md") {
				continue
			}
			p := filepath.Join(dir, de.Name())
			data, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			if e, ok := parseEntry(string(data)); ok {
				e.Path = p
				out = append(out, e)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Created != out[j].Created {
			return out[i].Created > out[j].Created
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

// Get returns one entry by id.
func (s *Store) Get(id string) (Entry, bool, error) {
	all, err := s.List()
	if err != nil {
		return Entry{}, false, err
	}
	for _, e := range all {
		if e.ID == id {
			return e, true, nil
		}
	}
	return Entry{}, false, nil
}

// Forget soft-deletes one entry. locked is consulted first: a locked
// memory is never forgotten.
func (s *Store) Forget(id string, locked func(id string) bool) (bool, error) {
	e, ok, err := s.Get(id)
	if err != nil || !ok {
		return false, err
	}
	if locked != nil && locked(e.ID) {
		return false, fmt.Errorf("memory %s is locked; unlock it first (owltide unlock)", e.ID)
	}
	if !e.Active() {
		return false, nil
	}
	e.Status = StatusArchived
	e.Updated = s.now().UTC().Format(time.RFC3339Nano)
	return true, atomicWrite(e.Path, []byte(e.Render()))
}

// Prune hard-deletes archived entries and returns how many files it
// removed.
func (s *Store) Prune() (int, error) {
	all, err := s.List()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range all {
		if e.Active() {
			continue
		}
		if err := os.Remove(e.Path); err != nil && !os.IsNotExist(err) {
			return n, err
		}
		n++
	}
	return n, nil
}

// Render injects the memory block: entries matching the current project
// (or user-scoped), active only, newest first. Over the limit, only the
// top-K by tag overlap with the task text survive; the block is also
// capped by InjectBudget characters (newest entries win). Empty when
// nothing matches.
func (s *Store) Render(task string, limit int) string {
	if limit <= 0 {
		limit = DefaultLimit
	}
	all, err := s.List()
	if err != nil {
		return ""
	}
	proj := ProjectKey(s.WorkDir)
	var cand []Entry
	for _, e := range all {
		if !e.Active() {
			continue
		}
		if e.Scope == ScopeProject && e.Project != "" && e.Project != proj {
			continue // another workspace's memory
		}
		cand = append(cand, e)
	}
	if len(cand) == 0 {
		return ""
	}
	if len(cand) > limit {
		words := map[string]bool{}
		for _, w := range strings.Fields(strings.ToLower(task)) {
			words[strings.Trim(w, ".,:;!?`'\"()[]{}")] = true
		}
		score := func(e Entry) int {
			n := 0
			for _, t := range e.Tags {
				if words[strings.ToLower(t)] {
					n++
				}
			}
			return n
		}
		sort.SliceStable(cand, func(i, j int) bool {
			si, sj := score(cand[i]), score(cand[j])
			if si != sj {
				return si > sj
			}
			return cand[i].Created > cand[j].Created
		})
		cand = cand[:limit]
	}
	var b strings.Builder
	b.WriteString("\n\n## Relevant memories\n")
	used := b.Len()
	for _, e := range cand {
		line := fmt.Sprintf("- [%s] (%s%s) %s\n", e.ID, e.Scope,
			func() string {
				if len(e.Tags) > 0 {
					return ", tags: " + strings.Join(e.Tags, ",")
				}
				return ""
			}(),
			strings.Join(strings.Fields(e.Body), " "))
		if used+len(line) > InjectBudget {
			break
		}
		b.WriteString(line)
		used += len(line)
	}
	return b.String()
}

// ApplyToSystem appends the memory block to a system prompt (called once
// at startup: the result becomes part of the stable prefix).
func (s *Store) ApplyToSystem(system, task string) string {
	return system + s.Render(task, DefaultLimit)
}

// ---- parsing ----

// parseEntry reads the frontmatter + body written by Render.
func parseEntry(text string) (Entry, bool) {
	if !strings.HasPrefix(text, "---\n") {
		return Entry{}, false
	}
	rest := text[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return Entry{}, false
	}
	fm := rest[:end]
	body := strings.TrimSpace(rest[end+len("\n---\n"):])
	e := Entry{Body: body, Status: "active"}
	for _, line := range strings.Split(fm, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "id":
			e.ID = v
		case "scope":
			e.Scope = v
		case "project":
			e.Project = v
		case "tags":
			v = strings.Trim(v, "[]")
			for _, t := range strings.Split(v, ",") {
				if t = strings.TrimSpace(t); t != "" {
					e.Tags = append(e.Tags, t)
				}
			}
		case "created":
			e.Created = v
		case "updated":
			e.Updated = v
		case "source":
			e.Source = v
		case "status":
			e.Status = v
		}
	}
	return e, e.ID != ""
}

// atomicWrite is write-to-temp + rename (same-directory unique temp).
func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".mem-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}
