package agent

import (
	"fmt"

	"github.com/FuYue-WanJie/owltide/core/compaction"
	"github.com/FuYue-WanJie/owltide/core/model"
)

// CompactOptions configures a turn-boundary pass. Persist commits the
// entire pass atomically before its view is installed in memory.
type CompactOptions struct {
	ContextTokens int
	Ratio         float64
	Persist       func([]compaction.Record) error
	OnFold        func(compaction.Result)
}

// refreshHistory reconciles asynchronous deliveries with the canonical
// sessionlog ordering. The manager may have appended a pair between
// two main-agent writes; a positional prefix offset is safe only after
// the full log and committed records have been reconciled.
func (a *Agent) refreshHistory() error {
	if a.opts.SessLog == nil {
		return nil
	}
	full, err := a.opts.SessLog.Snapshot()
	if err != nil {
		return err
	}
	next, warning := compaction.ApplyRecords(full, a.compactRecords)
	if warning != "" {
		return fmt.Errorf("%s", warning)
	}
	system := a.messages[0]
	a.messages = append([]model.Message{system}, next...)
	a.compactOffset = len(full) - len(next)
	return nil
}

// maybeCompact runs only at a Run boundary. Failed session writes
// disable compaction, and a failed compaction commit leaves both the
// live history and the committed-record set unchanged.
func (a *Agent) maybeCompact() bool {
	if a.opts.Compact == nil || a.opts.Compact.ContextTokens <= 0 || a.historyErr != nil {
		return false
	}
	a.compactErr = nil
	if err := a.refreshHistory(); err != nil {
		a.compactErr = fmt.Errorf("compaction: history snapshot: %w", err)
		return false
	}
	res := compaction.Compact(a.messages, compaction.Options{
		ContextTokens: a.opts.Compact.ContextTokens, Ratio: a.opts.Compact.Ratio,
		SourceOffset: a.compactOffset - 1, // generated system message is not in sessionlog
	})
	if !res.Changed {
		return false
	}
	if a.opts.Compact.Persist != nil {
		if err := a.opts.Compact.Persist(res.NewRecords); err != nil {
			a.compactErr = fmt.Errorf("compaction: persist pass: %w", err)
			return false
		}
	}
	a.compactOffset += len(a.messages) - len(res.Messages)
	a.messages = res.Messages
	a.compactRecords = append(a.compactRecords, res.NewRecords...)
	if a.opts.Compact.OnFold != nil {
		for _, r := range res.NewRecords {
			a.opts.Compact.OnFold(compaction.Result{Changed: true, Level: r.Level, Span: r.Span,
				Kept: r.Kept, Before: r.Before, After: r.After})
		}
	}
	// prefixHash describes only the unchanged system prompt and schemas.
	return true
}

// ApplyCompaction is called after RestoreHistoryRepaired on --resume.
// Records use raw sessionlog coordinates, without the generated system
// message. Older summary blocks are reinstalled verbatim.
func (a *Agent) ApplyCompaction(records []compaction.Record) string {
	if len(records) == 0 {
		return ""
	}
	full := a.messages[1:]
	next, warning := compaction.ApplyRecords(full, records)
	if warning != "" {
		// Never append new folds behind an unusable persisted prefix.
		// The complete original log remains available to the session.
		a.opts.Compact = nil
		return warning
	}
	a.messages = append([]model.Message{a.messages[0]}, next...)
	a.compactOffset = len(full) - len(next)
	a.compactRecords = append([]compaction.Record(nil), records...)
	return ""
}
