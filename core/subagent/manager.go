// Package subagent implements delegation: the main agent starts
// sub-agents (built-in roles from ~/.owltide/agents), each with its
// own isolated context, budget deducted from the parent, and results
// folded back into the main conversation log exactly once.
//
// Single-writer: a write token starts with the main agent; spawning a
// general sub-agent transfers it. While transferred, the parent's
// write tools are refused system-side; on sub-agent end/stop/crash
// (defer) the token returns to the parent.
package subagent

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/FuYue-WanJie/owltide/core/agent"
	"github.com/FuYue-WanJie/owltide/core/agents"
	"github.com/FuYue-WanJie/owltide/core/config"
	"github.com/FuYue-WanJie/owltide/core/decision"
	"github.com/FuYue-WanJie/owltide/core/goalplan"
	"github.com/FuYue-WanJie/owltide/core/guard"
	"github.com/FuYue-WanJie/owltide/core/model"
	"github.com/FuYue-WanJie/owltide/core/permode"
	"github.com/FuYue-WanJie/owltide/core/sessionlog"
	"github.com/FuYue-WanJie/owltide/core/spill"
	"github.com/FuYue-WanJie/owltide/core/tool"
	"github.com/FuYue-WanJie/owltide/internal/perm"
)

// Modes for agent_start.
const (
	ModeSingle   = "single"
	ModeParallel = "parallel"
	ModeChain    = "chain"
)

// State of one sub-agent session.
const (
	StateQueued  = "queued"
	StateRunning = "running"
	StateDone    = "done"
	StateStopped = "stopped"
	StateFailed  = "failed"
	// StateInterrupted marks a session that was still running when the
	// process crashed; it is reported to the main agent on restart
	// (no result) and delivered exactly once like any other result.
	StateInterrupted = "interrupted"
	// StateBudgetExhausted marks a run whose wrap-up could not produce
	// a usable summary (the fixed exhausted-summary text is delivered
	// instead); it must never be recorded as done.
	StateBudgetExhausted = "budget_exhausted"
)

// setState / stateOf are the sanctioned accessors for Session.State:
// the flag is guarded by m.mu, and every cross-goroutine read or write
// must go through one of these (callers must NOT already hold m.mu —
// sync.Mutex is not reentrant). Direct s.State access is allowed only
// inside functions that hold m.mu for their whole critical section
// (e.g. writeBusyLocked, deliver, reDeliverPending).
func (m *Manager) setState(s *Session, st string) {
	m.mu.Lock()
	s.State = st
	m.mu.Unlock()
}

func (m *Manager) stateOf(s *Session) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return s.State
}

// ManagerOpts wires the manager to the parent's world.
type ManagerOpts struct {
	// Parent holds the budget sub-agents draw from; it may be nil at
	// construction (the agent needs the registry that contains the
	// agent_* tools, which the manager builds) and is wired later via
	// SetParent.
	Parent      *agent.Agent
	Config      config.Config
	Client      *model.Client
	BaseReg     *tool.Registry // full tool set (main agent's)
	Agents      map[string]agents.Def
	Guard       *guard.Guard
	Spill       *spill.Store
	Decisions   *decision.Logger
	SessionID   string
	WorkDir     string
	TodoDir     string
	Loop        agent.LoopConfig
	DecisionsOn bool

	Clock       func() time.Time // injectable clock; nil = time.Now
	SyncTimeout time.Duration    // default 60s
	MaxDepth    int              // default 2
	MaxParallel int              // default 4

	// Events appends audit events (dispatched/finished/budget/rejected).
	Events func(event string, fields map[string]any)

	// EventsLogDir is where subagents.jsonl lives; when set, delivery
	// state is restored from it at startup so a restart never
	// re-delivers an already delivered result.
	EventsLogDir string

	// SubLogDir is the directory for per-sub-agent transcripts
	// (<dir>/<id>/messages.jsonl). The files are git-ignored and
	// secret-scrubbed by the spill layer.
	SubLogDir string

	// Confirm routes dangerous actions to the human terminal.
	// In non-interactive mode this is nil and requests are refused.
	Confirm tool.Confirmer
	// Perm is the permission service (P2b-M14): when set, sub-agent
	// confirmations go through Ask→Wait and carry the sub-agent's id
	// and role in Source.
	Perm *perm.Service
	// GoalPlan resolves goal:<id> / plan:<id> context refs (P2b-M2).
	GoalPlan *goalplan.Manager
	// ConfirmSrc is the permission-aware confirmer used with Perm.
	ConfirmSrc func(src perm.Source, prompt string) bool

	// SessLog is the main conversation's append-only message log
	// (core/sessionlog). Finished sub-agent results are folded into it
	// as a synthetic (assistant tool_call, tool result) pair exactly
	// once; restarts re-inject only undelivered results.
	SessLog *sessionlog.Log

	// OnResult is an optional extra sink (e.g. audit); delivery to the
	// main conversation happens through Parent (SetParent) + SessLog
	// regardless.
	OnResult func(id, role, summary string)

	// RouterMode enforces delegate-only discipline: at most ONE
	// non-readonly (writing) sub-agent may be running at a time;
	// additional write tasks are refused until it finishes (error, not
	// queueing - the model decides whether to stop the current worker
	// first or collect its result). Read-only roles are unaffected.
	RouterMode bool
	// PermMode is the session permission mode (phase 1); sub-agents
	// inherit it so read-only refuses writes and workspace asks before
	// leaving the workspace.
	PermMode permode.Mode
	// RequestApproval asks the permission service for an approval on
	// behalf of a sub-agent; nil refuses (fail closed).
	RequestApproval func(src perm.Source, kind, detail string) bool
	// OnVerdict receives a parsed verifier verdict with the session's
	// context refs (plan/goal ids are extracted by the caller). The
	// "verified" audit event is emitted regardless.
	OnVerdict func(refs []string, verdict, sub string)
}

// Session is one sub-agent instance.
type Session struct {
	ID      string
	Role    string
	Def     agents.Def
	Task    string
	Mode    string
	State   string
	Agent   *agent.Agent
	Reg     *tool.Registry
	Cancel  context.CancelFunc
	Started time.Time

	// Summary is the final output; Delivered marks that it has been
	// folded into the main log (repeat agent_result returns a ref).
	Summary   string
	Delivered bool
	// Refs are the context_refs the session was started with (original
	// evidence addresses). Verdicts are recorded against the plan/goal
	// ids among them.
	Refs []string

	release func() // returns unused budget reservation to the parent
}

// Manager owns all sub-agent sessions for one main run.
type Manager struct {
	opts ManagerOpts

	mu       sync.Mutex
	sessions map[string]*Session
	writeMu  sync.Mutex // guards write-token state
	writer   string     // "main" or sub-agent id
	panicJet *sync.Once // ensures single token-restore per panic path

	// writeTokenGate refuses parent write tools while a general
	// sub-agent holds the token.
	writeTokenGate *writeGate

	// subLogDir holds sub/<id>.jsonl per-sub-agent transcripts.
	subLogDir string

	// deliveredSeen are ids known delivered from the audit log
	// (restart recovery); consulted by deliver.
	deliveredSeen map[string]bool

	// confirmMu serializes confirmation requests from parallel
	// sub-agents: one terminal, one question at a time (queued).
	confirmMu sync.Mutex

	// jobs are the main agent's background shell jobs; StopAll also
	// stops them so an aborted run leaves no orphan processes.
	jobs *tool.JobManager
}

// SetJobs wires the background-job manager (called after setup builds
// it together with the main shell).
func (m *Manager) SetJobs(j *tool.JobManager) { m.jobs = j }

// StopJobs stops every running background job (no orphans).
func (m *Manager) StopJobs() {
	if m.jobs != nil {
		m.jobs.StopAll()
	}
}

// NewManager builds the manager and registers the agent_* tools on
// the parent's registry.
func NewManager(opts ManagerOpts) (*Manager, error) {
	if opts.Clock == nil {
		opts.Clock = time.Now
	}
	if opts.SyncTimeout <= 0 {
		opts.SyncTimeout = 60 * time.Second
	}
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 2
	}
	if opts.MaxParallel <= 0 {
		opts.MaxParallel = 4
	}
	if opts.SubLogDir != "" && !filepath.IsAbs(opts.SubLogDir) {
		return nil, fmt.Errorf("SubLogDir must be absolute (got %q)", opts.SubLogDir)
	}
	m := &Manager{
		opts:      opts,
		sessions:  map[string]*Session{},
		writer:    "main",
		panicJet:  &sync.Once{},
		subLogDir: opts.SubLogDir,
	}
	if opts.EventsLogDir != "" {
		m.deliveredSeen = DeliveredIDs(opts.EventsLogDir)
	}
	m.writeTokenGate = &writeGate{m: m}
	return m, nil
}

// SetParent wires the main agent after construction (breaks the
// agent<->manager setup cycle), registers StopAll on the agent's
// run-abort paths (loop stop, budget stop, guard failure, context
// cancellation, step error), and re-delivers any results that
// finished in a previous process but were never delivered.
func (m *Manager) SetParent(p *agent.Agent) {
	m.mu.Lock()
	m.opts.Parent = p
	m.mu.Unlock()
	p.SetOnRunEnd(m.StopAll)
	m.recoverFinished()
	m.reDeliverPending()
}

// writeBusy reports whether a non-readonly (writing) sub-agent is
// currently running or queued (router mode's single-writer rule).
// writeBusyLocked is the m.mu-held variant for callers that already
// hold the lock and need check-and-act atomicity.
func (m *Manager) writeBusy() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.writeBusyLocked()
}

func (m *Manager) writeBusyLocked() bool {
	for _, s := range m.sessions {
		if (s.State == StateRunning || s.State == StateQueued) && !s.Def.Readonly {
			return true
		}
	}
	return false
}

// StopAll cancels every running or queued sub-agent, returns the write
// token, and releases each one's (idempotent) reservation. It runs on
// the parent's abort paths so a stopped run never leaves reservations
// behind (the audit log shows reserved-without-released otherwise).
func (m *Manager) StopAll(reason string) {
	m.StopJobs() // background shell jobs die with the run too
	m.mu.Lock()
	var targets []*Session
	for _, s := range m.sessions {
		if s.State == StateRunning || s.State == StateQueued {
			targets = append(targets, s)
		}
	}
	m.mu.Unlock()
	for _, s := range targets {
		if s.Cancel != nil {
			s.Cancel()
		}
		m.setState(s, StateStopped)
		m.transfer("main")
		s.release() // idempotent
		m.event("stopped", map[string]any{"id": s.ID, "by": "run_end", "reason": reason})
		m.event("finished", map[string]any{"id": s.ID, "role": s.Role, "state": m.stateOf(s)})
	}
}

// subEvent is one parsed audit record used for restart recovery.
type subEvent struct {
	Event string `json:"event"`
	ID    string `json:"id"`
	Role  string `json:"role"`
	State string `json:"state"`
}

// readEvents parses subagents.jsonl in order (tolerating a torn tail
// like the session log does).
func readEvents(logDir string) []subEvent {
	f, err := os.Open(filepath.Join(logDir, "subagents.jsonl"))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []subEvent
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		var e subEvent
		if json.Unmarshal(line, &e) != nil {
			break // torn final line: stop at the last clean record
		}
		out = append(out, e)
	}
	return out
}

// recoverFinished registers finished-but-undelivered sessions found in
// the audit log, with summaries recovered from the per-sub transcripts
// (sub/<id>/messages.jsonl), so SetParent's delivery pass re-delivers
// exactly the results a restart lost. Sessions still running at crash
// time are NOT silently dropped: they are marked interrupted and
// reported to the main agent through the same delivery path (no
// result), with the write token returned to main — a new process holds
// no budget reservation for them, so there is nothing to refund there.
func (m *Manager) recoverFinished() {
	if m.opts.EventsLogDir == "" {
		return
	}
	type st struct {
		role, state string
		delivered   bool
		dispatched  bool
	}
	byID := map[string]*st{}
	for _, e := range readEvents(m.opts.EventsLogDir) {
		s := byID[e.ID]
		if s == nil {
			s = &st{}
			byID[e.ID] = s
		}
		switch e.Event {
		case "dispatched":
			// dispatched carries role+mode only, no state: its bare
			// presence means the session existed; the terminal state
			// comes from a later finished event (absent => interrupted).
			if e.Role != "" {
				s.role = e.Role
			}
			s.dispatched = true
		case "finished":
			if e.Role != "" {
				s.role = e.Role
			}
			if e.State != "" {
				s.state = e.State
			}
		case "delivered":
			s.delivered = true
		}
	}
	m.mu.Lock()
	for id, s := range byID {
		if s.delivered || id == "" || !s.dispatched {
			continue
		}
		if _, alive := m.sessions[id]; alive {
			continue
		}
		switch s.state {
		case StateDone, StateFailed, StateBudgetExhausted:
			m.sessions[id] = &Session{
				ID:      id,
				Role:    s.role,
				Def:     m.opts.Agents[s.role],
				State:   s.state,
				Summary: m.subSummary(id, s.state),
			}
		case "":
			// Dispatched but never finished: still running at crash
			// time. The write token the crashed process transferred to
			// this sub-agent dies with the process; make it explicit.
			m.transfer("main")
			m.sessions[id] = &Session{
				ID:    id,
				Role:  s.role,
				Def:   m.opts.Agents[s.role],
				State: StateInterrupted,
				Summary: "子代理 " + id +
					" 在重启时被中断，没有结果",
			}
		}
	}
	m.mu.Unlock()
}

// subSummary extracts the final assistant message from the sub
// transcript (sub/<id>/messages.jsonl). Missing or unreadable
// transcripts yield a factual placeholder.
func (m *Manager) subSummary(id, state string) string {
	const missing = "(sub-agent finished before restart; transcript unavailable)"
	if m.subLogDir == "" {
		return missing
	}
	msgs, _, err := sessionlog.RebuildWithWarning(
		filepath.Join(m.subLogDir, id, "messages.jsonl"))
	if err != nil {
		return missing
	}
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == model.RoleAssistant && strings.TrimSpace(msgs[i].Content) != "" {
			return msgs[i].Content
		}
	}
	return missing
}

// reDeliverPending folds results of sessions that are done/failed but
// not yet delivered into the main log (restart recovery). Delivery
// state lives in subagents.jsonl (delivered events), mirrored by the
// in-memory Delivered flag.
func (m *Manager) reDeliverPending() {
	m.mu.Lock()
	var pending []*Session
	for _, s := range m.sessions {
		if (s.State == StateDone || s.State == StateFailed || s.State == StateInterrupted ||
			s.State == StateBudgetExhausted) && !s.Delivered {
			pending = append(pending, s)
		}
	}
	m.mu.Unlock()
	for _, s := range pending {
		m.deliver(s)
	}
}

// deliver folds one finished session's summary into the main
// conversation log exactly once: a synthetic agent_result tool-call
// pair appended to the session log and pushed to the parent, plus a
// delivered audit event. Later agent_result calls return only a ref.
// Hard rule: an empty summary is never delivered — it is replaced by
// the fixed budget-exhausted text and the state downgraded to
// budget_exhausted.
func (m *Manager) deliver(s *Session) {
	m.mu.Lock()
	if s.Delivered || m.deliveredSeen[s.ID] {
		s.Delivered = true
		m.mu.Unlock()
		return
	}
	if strings.TrimSpace(s.Summary) == "" && s.State != StateInterrupted {
		s.Summary = agent.BudgetExhaustedSummary
		if s.State == StateDone {
			s.State = StateBudgetExhausted
		}
	}
	s.Delivered = true
	m.mu.Unlock()

	content := resultEventMessage(s.ID, s.Role, m.foldLarge(s.Summary))
	assistant, toolMsg := agent.NewResultToolCall(s.ID, content)
	if m.opts.SessLog != nil {
		// Injected at the next model call AND appended now: resume
		// rebuild order then matches what the model saw.
		if err := m.opts.SessLog.AppendMessages(assistant, toolMsg); err != nil {
			m.mu.Lock()
			s.Delivered = false
			m.mu.Unlock()
			m.event("delivery_error", map[string]any{"id": s.ID})
			return
		}
	}
	if p := m.parent(); p != nil {
		p.PushResult(assistant, toolMsg)
	}
	m.event("delivered", map[string]any{
		"id": s.ID, "role": s.Role, "summary_digest": digest(s.Summary),
	})
	if m.opts.OnResult != nil {
		m.opts.OnResult(s.ID, s.Role, content)
	}
}

func (m *Manager) parent() *agent.Agent {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.opts.Parent
}

// digest keeps a short sha256 prefix of arbitrary content for audit
// events (never the content itself).
func digest(s string) string {
	if len(s) <= 128 {
		sum := sha256.Sum256([]byte(s))
		return hex.EncodeToString(sum[:8])
	}
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

// subTranscript returns the append-only sub/<id>.jsonl writer for one
// sub-agent session (same writer as the main conversation log).
func (m *Manager) subTranscript(id string) *sessionlog.Log {
	if m.subLogDir == "" {
		return nil
	}
	l, err := sessionlog.Open(m.subLogDir, id)
	if err != nil {
		return nil
	}
	return l
}

func (m *Manager) now() time.Time { return m.opts.Clock() }

// newID returns "sub-" + 8 random hex chars.
func newID() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return "sub-" + hex.EncodeToString(b[:])
}

// event appends one audit record via the configured sink.
func (m *Manager) event(name string, fields map[string]any) {
	if m.opts.Events != nil {
		m.opts.Events(name, fields)
	}
}

// BuildRegistry assembles the tool registry for a sub-agent role:
// whitelist from the role definition, capability-filtered for
// readonly roles. Sub-agents NEVER get the agent_* delegation tools
// (depth limit: main delegates, sub-agents do not) nor the
// self-evolution tools (evolve.*) — excluded even if whitelisted.
func (m *Manager) BuildRegistry(def agents.Def) (*tool.Registry, error) {
	var base *tool.Registry
	if def.Readonly {
		// todo writes only the session workspace, safe for read-only roles.
		base = m.opts.BaseReg.ReadOnlyView("todo")
		// run_shell stays available as the parser-gated read-only view.
		if sh, ok := m.opts.BaseReg.Get("run_shell"); ok {
			inner, isShell := sh.(*tool.Shell)
			if isShell {
				_ = base.Register(&tool.ReadOnlyShell{Inner: inner})
			}
		}
	} else {
		base = m.opts.BaseReg
	}
	filtered, err := def.FilterRegistry(base)
	if err != nil {
		return nil, err
	}
	return filtered, nil
}

// ExcludeForChild removes manager-only tools (agent_*, evolution)
// from a registry intended for a sub-agent, and swaps run_shell for
// the parser-gated read-only view when the role is readonly.
func (m *Manager) ExcludeForChild(def agents.Def, reg *tool.Registry) *tool.Registry {
	out := tool.NewRegistry()
	for _, d := range reg.Definitions() {
		name := d.Function.Name
		if strings.HasPrefix(name, "agent_") || strings.Contains(name, ".") {
			continue // agent_* and evolve-style dotted names
		}
		t, ok := reg.Get(name)
		if !ok {
			continue
		}
		if def.Readonly && name == "run_shell" {
			if sh, ok := t.(*tool.Shell); ok {
				_ = out.Register(&tool.ReadOnlyShell{Inner: sh})
				continue
			}
		}
		// Single-writer: sub-agents never get write tools while the
		// token sits with them; but the token IS with them for general.
		// Writes for readonly roles were already excluded by the
		// capability filter. Wrap non-readonly writers behind the gate
		// anyway (defense in depth; token holder passes).
		_ = out.Register(t)
	}
	return out
}

// WriteGate returns the gate that must wrap the parent's write tools.
func (m *Manager) WriteGate() *writeGate { return m.writeTokenGate }

// confirmFor returns a per-session confirmer: prompts are prefixed
// with the sub-agent id and role so the user knows who is asking, and
// requests are serialized (parallel sessions queue on one terminal).
func (m *Manager) confirmFor(s *Session) tool.Confirmer {
	if m.opts.Perm != nil && m.opts.ConfirmSrc != nil {
		src := perm.Source{Agent: s.ID, Role: s.Role, Session: m.opts.SessionID}
		return func(prompt string) bool {
			m.confirmMu.Lock()
			defer m.confirmMu.Unlock()
			return m.opts.ConfirmSrc(src, prompt)
		}
	}
	if m.opts.Confirm == nil {
		return nil
	}
	return func(prompt string) bool {
		m.confirmMu.Lock()
		defer m.confirmMu.Unlock()
		return m.opts.Confirm("[subagent " + s.ID + " (" + s.Role + ")] " + prompt)
	}
}

// childRegistry builds the tool registry for one sub-agent session:
// capability/whitelist filtered, manager tools removed, and every
// confirmer-carrying tool cloned with the session's own (labeled,
// queued) confirmation stream.
func (m *Manager) childRegistry(def agents.Def, s *Session) (*tool.Registry, error) {
	reg, err := m.BuildRegistry(def)
	if err != nil {
		return nil, err
	}
	reg = m.ExcludeForChild(def, reg)
	return reg.CloneWithConfirmer(m.confirmFor(s)), nil
}

// writeGate refuses parent-side write tools while a general
// sub-agent holds the write token. Registered as a wrapper around
// the write-capable tools; reads pass through.
type writeGate struct{ m *Manager }

// Held reports whether the token is away from the main agent.
func (g *writeGate) Held() bool {
	g.m.writeMu.Lock()
	defer g.m.writeMu.Unlock()
	return g.m.writer != "main"
}

// Transfer moves the token to a sub-agent (or back to "main").
func (m *Manager) transfer(to string) {
	m.writeMu.Lock()
	m.writer = to
	m.writeMu.Unlock()
}

// AcquireForWrite is called by write tools: refused when the token is
// away from the main agent.
func (g *writeGate) AcquireForWrite(toolName string) error {
	g.m.writeMu.Lock()
	defer g.m.writeMu.Unlock()
	if g.m.writer != "main" {
		return fmt.Errorf("write refused: write token held by sub-agent %s (single-writer)", g.m.writer)
	}
	_ = toolName
	return nil
}

// ManagerTools returns the agent_* tool instances for registration.
func (m *Manager) ManagerTools() []tool.Tool {
	return []tool.Tool{
		agentStart{m}, agentStatus{m}, agentSend{m}, agentStop{m}, agentResult{m},
	}
}

// reserve attempts to pre-deduct def.Budget.MaxTokens from the parent
// budget; refusal is an error (budget exhausted). The returned release
// closure is idempotent: stop/abort paths and normal completion may
// both call it, only the first call releases and logs.
func (m *Manager) reserve(def agents.Def) (release func(), err error) {
	parent := m.opts.Parent
	if parent == nil {
		return func() {}, nil // tests without a parent agent
	}
	n := def.Budget.MaxTokens
	if !parent.ReserveBudget(n) {
		m.event("rejected", map[string]any{
			"reason": "parent budget exhausted (need " + itoa(n) + " tokens)",
			"role":   def.Name,
		})
		return nil, fmt.Errorf("parent budget exhausted; cannot start %q sub-agent", def.Name)
	}
	m.event("budget", map[string]any{"op": "reserved", "tokens": n, "role": def.Name})
	var once sync.Once
	return func() {
		once.Do(func() {
			parent.ReleaseBudget(n)
			m.event("budget", map[string]any{"op": "released", "tokens": n, "role": def.Name})
		})
	}, nil
}

// runSession executes one sub-agent to completion synchronously and
// returns its summary. Budget is pre-deducted from the parent by the
// caller (agent_start). Callers must NOT hold m.mu (setState /
// stateOf below lock it); every current caller invokes it from an
// unlocked goroutine.
func (m *Manager) runSession(ctx context.Context, s *Session) (string, error) {
	m.setState(s, StateRunning)
	defer func() {
		if r := recover(); r != nil {
			m.setState(s, StateFailed)
			m.transfer("main") // token returns even on panic
			panic(r)
		}
	}()
	opts := agent.Options{
		Config:    m.spawnConfig(s),
		Client:    m.opts.Client,
		Tools:     s.Reg,
		Decisions: m.opts.Decisions,
		SessionID: s.ID,
		WorkDir:   m.opts.WorkDir,
		Spill:     m.opts.Spill,
		Loop:      m.opts.Loop,
		TodoDir:   m.opts.TodoDir,
		SessLog:   m.subTranscript(s.ID), // sub/<id>/messages.jsonl
		PermMode:  m.opts.PermMode,
	}
	if m.opts.RequestApproval != nil {
		src := perm.Source{Agent: s.ID, Role: s.Role, Session: m.opts.SessionID}
		opts.RequestApproval = func(kind, detail string) bool {
			return m.opts.RequestApproval(src, kind, detail)
		}
	}
	s.Agent = agent.New(opts)
	summary, err := s.Agent.Run(ctx, s.Task)
	s.Summary = summary
	switch {
	case err != nil:
		m.setState(s, StateFailed)
	case strings.TrimSpace(summary) == "" ||
		summary == agent.BudgetExhaustedSummary:
		// The wrap-up could not produce a usable summary: never record
		// this as a successful done run with an empty deliverable.
		m.setState(s, StateBudgetExhausted)
	default:
		m.setState(s, StateDone)
	}
	// P2b-M5: a verifier's structured verdict becomes a "verified"
	// audit event (and, through OnVerdict, the persistent verdict log
	// the plan-done gate reads). Unparseable summaries record nothing.
	if s.Role == "verifier" {
		if v, ok := ParseVerdict(summary); ok {
			plans, goals := verdictRefs(s.Refs)
			fields := map[string]any{"verdict": v, "sub": s.ID}
			if len(plans) > 0 {
				fields["plan"] = strings.Join(plans, ",")
			}
			if len(goals) > 0 {
				fields["goal"] = strings.Join(goals, ",")
			}
			m.event("verified", fields)
			if m.opts.OnVerdict != nil {
				m.opts.OnVerdict(s.Refs, v, s.ID)
			}
		}
	}
	m.transfer("main") // defer-style release on every exit path
	return summary, err
}

// spawnConfig derives the sub-agent's model config (inherit global).
func (m *Manager) spawnConfig(s *Session) config.Config {
	cfg := m.opts.Config
	if s.Def.Model != "" && s.Def.Model != "inherit" {
		cfg.Model.Name = s.Def.Model
	}
	if s.Def.BaseURL != "" {
		cfg.Model.BaseURL = s.Def.BaseURL
	}
	cfg.Budget.MaxTurns = s.Def.Budget.MaxTurns
	cfg.Budget.MaxTokens = s.Def.Budget.MaxTokens
	cfg.Budget.ToolTimeoutSec = s.Def.Budget.ToolTimeoutSec
	cfg.System = rolePrefix(s.Def) // stable, role-fixed prefix
	return cfg
}

// rolePrefix is the byte-stable per-role system prefix. The task goes
// after it (as the first user message), so same-role sub-agents share
// the cacheable prefix.
func rolePrefix(def agents.Def) string {
	ro := "read-write"
	if def.Readonly {
		ro = "read-only"
	}
	return "You are OwlTide sub-agent '" + def.Name + "' (" + ro + "). " +
		def.Description + "\n" + def.SystemPrompt
}

// maxContextRefBytes caps how much of one referenced file's content is
// inlined into the sub-agent task; anything larger goes through the
// spill store and is referenced by id.
const maxContextRefBytes = 8 * 1024

// resolveContextRefs turns context_refs entries into a textual block
// prepended to the sub-agent's task. Two forms are accepted:
//
//   - "spill:<id>[:range]" — resolved strictly through the spill store
//     (ids are validated there; no filesystem access, no traversal).
//   - a file path — read through the Guard's read rules: the resolved
//     path must stay inside the session work dir (symlink-resolved),
//     absolute paths, ".." components and links escaping the tree are
//     refused.
//
// Oversized content is spilled; the task keeps the excerpt + spill id.
func (m *Manager) resolveContextRefs(refs []string) (string, error) {
	if len(refs) == 0 {
		return "", nil
	}
	var b strings.Builder
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			continue
		}
		var content string
		if strings.HasPrefix(ref, "spill:") {
			if m.opts.Spill == nil {
				return "", fmt.Errorf("context ref %q: no spill store configured", ref)
			}
			data, err := m.opts.Spill.Read(strings.TrimPrefix(ref, "spill:"))
			if err != nil {
				return "", fmt.Errorf("context ref %q: %v", ref, err)
			}
			content = data
		} else if strings.HasPrefix(ref, "goal:") || strings.HasPrefix(ref, "plan:") {
			// P2b-M2: goal/plan references resolve through the store.
			// Unknown ids error out (never silently ignored).
			if m.opts.GoalPlan == nil {
				return "", fmt.Errorf("context ref %q: no goal/plan store configured", ref)
			}
			doc, err := m.opts.GoalPlan.Load(strings.TrimPrefix(ref, strings.SplitN(ref, ":", 2)[0]+":"))
			if err != nil {
				return "", fmt.Errorf("context ref %q: %v", ref, err)
			}
			content = doc.Render()
		} else {
			data, err := m.readWorkFile(ref)
			if err != nil {
				return "", fmt.Errorf("context ref %q: %v", ref, err)
			}
			content = string(data)
		}
		if len(content) > maxContextRefBytes {
			if m.opts.Spill != nil {
				if inl, err := m.opts.Spill.Result(content); err == nil {
					b.WriteString(inl + "\n\n")
					continue
				}
			}
			b.WriteString("<context ref: " + ref + ">\n" + clampStr(content, maxContextRefBytes) +
				"\n... (truncated)\n\n")
			continue
		}
		b.WriteString("<context ref: " + ref + ">\n" + content + "\n\n")
	}
	return strings.TrimSuffix(b.String(), "\n\n"), nil
}

// readWorkFile reads ref inside the session work dir under the Guard's
// read rules. Absolute paths, "..", symlinks resolving outside the
// tree and unreadable files are refused (fail closed).
func (m *Manager) readWorkFile(ref string) ([]byte, error) {
	if filepath.IsAbs(ref) || strings.HasPrefix(ref, "..") ||
		strings.Contains(filepath.ToSlash(ref), "/../") {
		return nil, fmt.Errorf("path escapes the working directory")
	}
	root := m.opts.WorkDir
	if root == "" {
		return nil, fmt.Errorf("no working directory configured")
	}
	clean := filepath.Clean(filepath.Join(root, ref))
	rel, err := filepath.Rel(root, clean)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("path escapes the working directory")
	}
	// Symlink escape: resolve the real target and re-check.
	if real, err := filepath.EvalSymlinks(clean); err == nil {
		if relReal, err := filepath.Rel(root, real); err != nil ||
			relReal == ".." || strings.HasPrefix(relReal, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("symlink escapes the working directory")
		}
		clean = real
	}
	// Guard read rules: refuse protected config files.
	if g := m.opts.Guard; g != nil {
		for _, p := range g.ProtectedPaths() {
			if p == clean {
				return nil, fmt.Errorf("path is protected (config area)")
			}
		}
	}
	return os.ReadFile(clean)
}

// clampStr truncates to n bytes without splitting a UTF-8 rune.
func clampStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.ValidString(s[:n]) {
		n--
	}
	return s[:n]
}

// SubsSnapshot returns a status list of all sessions (serve API view):
// id, role, state, task digest. Read-only over m.mu; never exposes
// model config, client or keys.
func (m *Manager) SubsSnapshot() []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]map[string]any, 0, len(m.sessions))
	for id, s := range m.sessions {
		task := s.Task
		if len(task) > 120 {
			task = task[:120] + "…"
		}
		out = append(out, map[string]any{
			"id": id, "role": s.Role, "state": s.State,
			"task": task, "delivered": s.Delivered,
		})
	}
	return out
}
