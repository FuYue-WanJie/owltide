// Package compaction implements context compaction (P2b-M6/M7).
//
// Design (docs/design/p2b.md §3.1):
//
//   - The sessionlog stays the single source of truth. Compaction never
//     rewrites it; it only changes the in-memory message array sent to
//     the model.
//   - Records are append-only lines in
//     ~/.owltide/compaction/<session>.jsonl (one Record per fold).
//   - Two levels, light first:
//     1. micro: replace old, large tool outputs of COMPLETED turns with
//     a placeholder (tool name + argument digest + original length +
//     spill reference).
//     2. turn: fold the oldest completed turns (user message, tool
//     pairs, final reply) into one templated summary message.
//   - Folding happens ONLY at turn boundaries: a tool_call is never
//     separated from its tool_result, the in-flight turn and the stable
//     prefix are never touched.
//   - Incremental: each fold appends a new summary block; previous
//     summaries are never rewritten or merged, so the already-folded
//     prefix stays byte-identical (cache friendly).
//   - Template summaries: user first line + final reply first line +
//     tool-name list, plus preserved spill references. No model calls.
//   - Threshold: 0.7 of the resolved context window (config
//     budget.compact_at; 0 disables). The denominator is
//     context_tokens ONLY — never budget.max_tokens.
package compaction

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/FuYue-WanJie/owltide/core/model"
)

// Record is one fold, as persisted (p2b.md §3.1).
type Record struct {
	TS      string `json:"ts"`
	Level   string `json:"level"` // "micro" | "turn"
	Span    []int  `json:"span"`  // folded/summarized message indices (inclusive)
	Summary string `json:"summary,omitempty"`
	Kept    int    `json:"kept"` // messages kept after the fold
	// Before/After are rough token estimates (payload text only).
	Before int `json:"before,omitempty"`
	After  int `json:"after,omitempty"`
}

// DefaultAt is the default compact_at ratio (p2b.md §3.5 Q9: A).
const DefaultAt = 0.7

// SummaryLimit caps one template summary (bytes).
const SummaryLimit = 1200

// PlaceholderLimit is the max length of a micro placeholder.
const PlaceholderLimit = 400

// Manager persists and reads records for one session.
type Manager struct {
	Dir       string // ~/.owltide/compaction
	SessionID string
	mu        sync.Mutex
}

// New builds a manager for one session.
func New(dir, sessionID string) *Manager {
	return &Manager{Dir: dir, SessionID: sessionID}
}

func (m *Manager) path() string {
	return filepath.Join(m.Dir, m.SessionID+".jsonl")
}

// Append commits a single fold. AppendBatch commits a complete pass as
// one JSONL frame, so a torn final frame never exposes half a pass.
func (m *Manager) Append(r Record) error { return m.AppendBatch([]Record{r}) }

func (m *Manager) AppendBatch(records []Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(records) == 0 {
		return nil
	}
	if err := os.MkdirAll(m.Dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(m.path(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := os.ReadFile(m.path())
	if err != nil {
		return err
	}
	// Only incomplete trailing bytes may be removed; valid frames and
	// summary blocks are immutable. Corrupt interior lines fail closed.
	clean := bytes.LastIndexByte(data, '\n') + 1
	if _, _, err := decodeRecords(data[:clean]); err != nil {
		return err
	}
	if err := f.Truncate(int64(clean)); err != nil {
		return err
	}
	if _, err := f.Seek(int64(clean), 0); err != nil {
		return err
	}
	batch := append([]Record(nil), records...)
	for i := range batch {
		if batch[i].TS == "" {
			batch[i].TS = time.Now().UTC().Format(time.RFC3339)
		}
	}
	frame, err := json.Marshal(struct {
		Records []Record `json:"records"`
	}{batch})
	if err != nil {
		return err
	}
	frame = append(frame, '\n')
	if n, err := f.Write(frame); err != nil || n != len(frame) {
		_ = f.Truncate(int64(clean))
		if err != nil {
			return err
		}
		return fmt.Errorf("compaction: short write")
	}
	if err := f.Sync(); err != nil {
		_ = f.Truncate(int64(clean))
		_ = f.Sync()
		return err
	}
	return nil
}

// Load accepts both legacy single-record lines and atomic batch frames.
// An incomplete last frame is ignored with a warning; it is removed
// before the next append, without rewriting any committed records.
func (m *Manager) Load() ([]Record, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, err := os.ReadFile(m.path())
	if os.IsNotExist(err) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	return decodeRecords(data)
}

func decodeRecords(data []byte) ([]Record, string, error) {
	var records []Record
	clean := bytes.LastIndexByte(data, '\n') + 1
	warning := ""
	if clean != len(data) {
		warning = "compaction: ignored incomplete final frame"
	}
	for i, line := range bytes.Split(data[:clean], []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var frame struct {
			Records []Record `json:"records"`
		}
		if err := json.Unmarshal(line, &frame); err != nil {
			return nil, "", fmt.Errorf("compaction: corrupt frame at line %d", i+1)
		}
		if frame.Records != nil {
			records = append(records, frame.Records...)
			continue
		}
		var r Record
		if err := json.Unmarshal(line, &r); err != nil {
			return nil, "", err
		}
		records = append(records, r)
	}
	return records, warning, nil
}

// TokenEstimate is a cheap approximate token count (4 bytes/token;
// deliberately coarse — used only for threshold decisions).
func TokenEstimate(msgs []model.Message) int {
	n := 0
	for _, m := range msgs {
		n += len(m.Content) + len(m.Name)
		for _, tc := range m.ToolCalls {
			n += len(tc.Function.Name) + len(tc.Function.Arguments)
		}
	}
	return n / 4
}

// CompactAt resolves the ratio: 0 disables; unset (negative) means
// DefaultAt.
func CompactAt(configured float64) float64 {
	if configured < 0 {
		return DefaultAt
	}
	if configured > 1 {
		return 1
	}
	return configured
}

// Threshold reports the token budget for compaction given the resolved
// context window and the ratio. A zero ratio or window means off.
func Threshold(contextTokens int, ratio float64) int {
	if contextTokens <= 0 || ratio <= 0 {
		return 0
	}
	return int(float64(contextTokens) * ratio)
}

// ---- the transform itself ----

// Options for one compaction pass.
type Options struct {
	// SourceOffset maps retained message positions to sessionlog indices.
	// Only original messages after the immutable summary prefix use it.
	SourceOffset int
	// ContextTokens is the resolved model context window (the ONLY
	// denominator; budget.max_tokens never participates).
	ContextTokens int
	// Ratio is budget.compact_at (0 disables).
	Ratio float64
	// Blob returns the full tool output for a spill reference (used to
	// build placeholders and to verify references). May be nil.
	Blob func(ref string) (string, error)
}

// Result describes what one pass did.
type Result struct {
	Changed bool
	Level   string // "micro" | "turn" | ""
	Span    []int
	Kept    int
	Before  int
	After   int
	// Messages is the compacted array (records applied) to install as
	// the agent history.
	Messages []model.Message
	// NewRecords are the records to persist (in order).
	NewRecords []Record
	// microTouched are absolute indices of tool results replaced by
	// the micro level (contiguous spans recorded as records).
	microTouched []int
}

// boundary classifies the message array into stable units: a user
// message opens a turn; everything until the next user message
// belongs to it. Tool pairs stay inside their turn.
type turn struct {
	start, end int // [start, end)
	complete   bool
}

func turnsOf(msgs []model.Message) []turn {
	var out []turn
	for i, m := range msgs {
		if m.Role == model.RoleUser && !isControl(m.Content) {
			if len(out) > 0 && out[len(out)-1].end == 0 {
				out[len(out)-1].end = i
			}
			out = append(out, turn{start: i})
		}
	}
	if len(out) > 0 {
		out[len(out)-1].end = len(msgs)
	}
	for i := range out {
		out[i].complete = completeTurn(msgs[out[i].start:out[i].end])
	}
	return out
}

func isControl(s string) bool {
	return s == "System: you are repeating the same tool call with the same result. Change approach, or summarize and finish." ||
		(strings.HasPrefix(s, "System: ") && strings.HasSuffix(s, ". Stop working and give a brief final summary of what was done."))
}

func completeTurn(msgs []model.Message) bool {
	pending := map[string]bool{}
	final := false
	for _, m := range msgs {
		for _, tc := range m.ToolCalls {
			if tc.ID == "" || pending[tc.ID] {
				return false
			}
			pending[tc.ID] = true
			if tc.Function.Name != "agent_result" || !strings.HasPrefix(tc.ID, "subnotice-") {
				final = false
			}
		}
		if m.Role == model.RoleTool {
			if !pending[m.ToolCallID] {
				return false
			}
			delete(pending, m.ToolCallID)
		}
		if m.Role == model.RoleAssistant && len(m.ToolCalls) == 0 && strings.TrimSpace(m.Content) != "" {
			final = true
		}
	}
	return final && len(pending) == 0
}

// keepRecent is the number of trailing turns never folded (the
// in-flight turn is always excluded by the caller).
const keepRecent = 1

// summaries are the folded blocks already installed (the last message
// of previous folds). They are skipped, never re-summarized.
func isSummary(m model.Message) bool {
	return m.Role == model.RoleUser && strings.HasPrefix(m.Content, summaryMark)
}

const summaryMark = "[已折叠的早期对话 — 摘要]"

// Compact performs at most one light pass and one heavy pass per call,
// in that order (p2b.md §3.1: light first).
func Compact(msgs []model.Message, opt Options) Result {
	ratio := CompactAt(opt.Ratio)
	budget := Threshold(opt.ContextTokens, ratio)
	if budget <= 0 || len(msgs) == 0 {
		return Result{Messages: msgs}
	}

	// Work on a copy; the in-flight turn (last turn) is never touched.
	work := append([]model.Message(nil), msgs...)
	before := TokenEstimate(work)
	turns := turnsOf(work)

	res := Result{Messages: work, Before: before, Kept: len(work)}

	// Level 1: micro — replace old large tool results of completed
	// turns with placeholders. Only when over the threshold.
	if TokenEstimate(work) > budget {
		if touched := microCompact(work, turns); len(touched) > 0 {
			res.Changed = true
			res.Level = "micro"
			res.Messages = work
			res.microTouched = touched
		}
	}
	// Micro changes always have records, even if still over budget but
	// no complete turn can safely be folded.
	if res.Changed {
		res.After = TokenEstimate(work)
		res.Kept = len(work)
		for _, sp := range coalesce(res.microTouched) {
			span := []int{sp[0] + opt.SourceOffset, sp[1] + opt.SourceOffset}
			res.NewRecords = append(res.NewRecords, Record{
				Level: "micro", Span: span, Kept: len(work), Before: before, After: res.After,
			})
			res.Span = span
		}
	}
	if TokenEstimate(work) <= budget {
		return res
	}

	// Level 2: turn — fold the oldest completed turns into one
	// template summary, appended after any existing summary block.
	// Candidate turns: completed (never the in-flight one). Existing
	// summary blocks are preserved ahead of the fold, never
	// re-summarized.
	var candidates []int
	for i, t := range turns {
		if i == len(turns)-1 {
			break // in-flight turn — never folded
		}
		if isSummary(work[t.start]) {
			continue // already folded content
		}
		if !t.complete {
			break
		} // never fold across an unfinished/pair-unsafe turn
		candidates = append(candidates, i)
	}
	// Keep the newest keepRecent completed turns unfolded.
	foldCount := len(candidates) - keepRecent
	if foldCount <= 0 {
		return res // nothing safe to fold
	}
	last := candidates[foldCount]       // index of the first kept turn
	start := turns[candidates[0]].start // first message of the first folded turn
	end := turns[last].start
	// Never split a tool pair: the boundary is a user-message start.
	for end < len(work) && work[end].Role != model.RoleUser {
		end++
	}
	if end <= 0 {
		return res
	}

	var toolNames []string
	var spillRefs []string
	var sb strings.Builder
	appendLine := func(s string) {
		if s == "" {
			return
		}
		if sb.Len() > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(s)
	}
	for i := start; i < end; i++ {
		m := work[i]
		switch m.Role {
		case model.RoleUser:
			appendLine("- 用户: " + firstLine(m.Content))
		case model.RoleTool:
			toolNames = append(toolNames, m.Name)
			for _, ref := range spillRefsIn(m.Content) {
				if !containsStr(spillRefs, ref) {
					spillRefs = append(spillRefs, ref)
				}
			}
		case model.RoleAssistant:
			if len(m.ToolCalls) > 0 {
				for _, tc := range m.ToolCalls {
					toolNames = appendUnique(toolNames, tc.Function.Name)
				}
				continue
			}
			if strings.TrimSpace(m.Content) != "" {
				appendLine("- 助手: " + firstLine(m.Content))
			}
		}
	}
	if len(toolNames) > 0 {
		appendLine("- 工具: " + strings.Join(toolNames, ", "))
	}
	span := []int{start + opt.SourceOffset, end - 1 + opt.SourceOffset}
	locator := fmt.Sprintf("\n原文: context_expand {\"from\":%d,\"to\":%d}", span[0], span[1])
	refs := ""
	if len(spillRefs) > 0 {
		refs = "\n- spill 引用: " + strings.Join(spillRefs, ", ")
	}
	// A pointer is always present and all spill refs remain complete. If
	// metadata itself cannot fit, leave the turn intact.
	metadata := summaryMark + locator + refs
	if len(metadata)+1 > SummaryLimit {
		return res
	}
	summary := metadata + "\n" + clipUTF8(sb.String(), SummaryLimit-len(metadata)-1)

	// Everything before the first folded turn is preserved verbatim:
	// the system prompt at the head plus any summary blocks installed
	// by earlier folds. Their bytes never change (prefix stability);
	// the new block is appended after them.
	kept := append([]model.Message{}, work[:start]...)
	kept = append(kept, model.Message{Role: model.RoleUser, Content: summary})
	kept = append(kept, work[end:]...)

	res.Changed = true
	res.Level = "turn"
	res.Messages = kept
	res.Kept = len(kept)
	res.Span = span
	res.After = TokenEstimate(kept)
	res.NewRecords = append(res.NewRecords, Record{
		Level: "turn", Span: res.Span, Summary: summary, Kept: len(kept),
		Before: before, After: res.After,
	})
	return res
}

// microCompact replaces old large tool results in COMPLETED turns.
// Returns the number replaced.
func microCompact(msgs []model.Message, turns []turn) []int {
	const large = 600 // bytes
	var touched []int
	for ti, t := range turns {
		if ti == len(turns)-1 {
			break
		} // in-flight
		if !t.complete || isSummary(msgs[t.start]) {
			continue
		}
		for i := t.start; i < t.end; i++ {
			m := &msgs[i]
			if m.Role != model.RoleTool || len(m.Content) <= large {
				continue
			}
			ph := microPlaceholder(*m, i, msgs)
			if len(ph) > PlaceholderLimit || len(ph) >= len(m.Content) {
				continue
			}
			m.Content = ph
			m.ToolCalls = nil
			touched = append(touched, i)
		}
	}
	return touched
}

// coalesce turns sorted indices into contiguous inclusive spans.
func coalesce(ids []int) [][]int {
	if len(ids) == 0 {
		return nil
	}
	sorted := append([]int(nil), ids...)
	sort.Ints(sorted)
	var out [][]int
	lo, hi := sorted[0], sorted[0]
	for _, v := range sorted[1:] {
		if v == hi+1 {
			hi = v
			continue
		}
		out = append(out, []int{lo, hi})
		lo, hi = v, v
	}
	out = append(out, []int{lo, hi})
	return out
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 120 {
		return string(r[:120]) + "…"
	}
	return s
}

// spillRefsIn extracts spill: references from a text.
func spillRefsIn(s string) []string {
	var out []string
	for {
		i := strings.Index(s, "spill:")
		if i < 0 {
			break
		}
		rest := s[i:]
		end := len(rest)
		for k, r := range rest {
			if r == ' ' || r == '\n' || r == ')' || r == ',' || r == ']' || r == '}' {
				end = k
				break
			}
		}
		ref := rest[:end]
		if len(ref) > len("spill:") {
			if !containsStr(out, ref) {
				out = append(out, ref)
			}
		}
		s = s[i+end:]
	}
	return out
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func appendUnique(list []string, s string) []string {
	if containsStr(list, s) {
		return list
	}
	return append(list, s)
}

// ApplyRecords applies committed records in order to the original
// sessionlog sequence (without the generated system message). Span
// indices never shift: an origin map follows surviving messages, and
// earlier summary blocks are preserved byte-for-byte.
func ApplyRecords(full []model.Message, recs []Record) ([]model.Message, string) {
	cur := append([]model.Message(nil), full...)
	origin := make([]int, len(full))
	for i := range origin {
		origin[i] = i
	}
	fail := func(reason string) ([]model.Message, string) {
		return full, "compaction: " + reason + "; using uncompacted history"
	}
	for _, r := range recs {
		if len(r.Span) != 2 {
			return fail("malformed span")
		}
		lo, hi := r.Span[0], r.Span[1]
		if lo < 0 || hi < lo || hi >= len(full) {
			return fail("span out of range")
		}
		switch r.Level {
		case "micro":
			for i, src := range origin {
				if src < lo || src > hi || cur[i].Role != model.RoleTool || len(cur[i].Content) <= microLargeBytes {
					continue
				}
				ph := microPlaceholder(cur[i], i, cur)
				if len(ph) <= PlaceholderLimit && len(ph) < len(cur[i].Content) {
					cur[i].Content = ph
					cur[i].ToolCalls = nil
				}
			}
		case "turn":
			if r.Summary == "" || !utf8.ValidString(r.Summary) {
				return fail("invalid turn summary")
			}
			if full[lo].Role != model.RoleUser || isControl(full[lo].Content) ||
				(hi+1 < len(full) && (full[hi+1].Role != model.RoleUser || isControl(full[hi+1].Content))) ||
				!completeTurn(full[lo:hi+1]) {
				return fail("unsafe turn boundary")
			}
			start, end := -1, -1
			for i, src := range origin {
				if src == lo {
					start = i
				}
				if src == hi {
					end = i
				}
			}
			if start < 0 || end < start || end-start != hi-lo {
				return fail("overlapping turn spans")
			}
			next := append([]model.Message(nil), cur[:start]...)
			next = append(next, model.Message{Role: model.RoleUser, Content: r.Summary})
			next = append(next, cur[end+1:]...)
			ids := append([]int(nil), origin[:start]...)
			ids = append(ids, -1)
			ids = append(ids, origin[end+1:]...)
			cur, origin = next, ids
		default:
			return fail("unknown record level")
		}
	}
	return cur, ""
}

const microLargeBytes = 600

// microPlaceholder builds the placeholder text for one tool result.
func microPlaceholder(m model.Message, idx int, full []model.Message) string {
	orig := len(m.Content)
	// Recover the argument digest from the matching tool_call (same
	// text as the live path, so rebuilds are byte-identical).
	argsDigest := ""
	for j := idx - 1; j >= 0; j-- {
		if full[j].Role == model.RoleUser && !isControl(full[j].Content) {
			break
		}
		for _, tc := range full[j].ToolCalls {
			if tc.ID == m.ToolCallID {
				sum := sha256.Sum256([]byte(tc.Function.Arguments))
				argsDigest = hex.EncodeToString(sum[:4])
			}
		}
	}
	ph := fmt.Sprintf("[旧工具输出已压缩] tool=%s args=%s 原长=%dB", m.Name, argsDigest, orig)
	if refs := spillRefsIn(m.Content); len(refs) > 0 {
		ph += " spill=" + strings.Join(refs, ",")
	}
	return ph
}

func clipUTF8(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
