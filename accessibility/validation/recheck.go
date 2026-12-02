package validation

import (
	"context"

	"recursiveai.org/go/onehtml"
)

// RecheckInfo says how a report from [Checker.Recheck] was made.
type RecheckInfo struct {
	// Incremental is true when only the rules and targets an edit could
	// affect ran again, and the rest of the previous report was carried over.
	Incremental bool
	// FullRunReason says why every rule ran again when Incremental is false.
	FullRunReason string
}

// Recheck returns the report for the document the change set produced, as
// [Checker.Check] would give for it: the result is always what a fresh check
// of cs.New returns. prev must be a report of cs.Old made by a checker with
// the same options; Recheck returns [onehtml.ErrStaleChanges] otherwise.
//
// This version runs every selected rule again and says so in
// [Report.Recheck]: Incremental is false and FullRunReason names the reason.
// Callers can rely on that field to learn whether work was saved, and nothing
// else about the report depends on it.
//
// A cascade supplied with [WithStyles] is carried to the new document with
// [onehtml.Styles.Restyle]; style-context nodes (focus, hover, active) are
// mapped to the same nodes of the new document, and dropped if the edit
// removed them.
func (c *Checker) Recheck(ctx context.Context, prev *Report, cs *onehtml.ChangeSet) (*Report, error) {
	if prev == nil || cs == nil || cs.Old == nil || cs.New == nil || prev.Document != cs.Old {
		return nil, onehtml.ErrStaleChanges
	}
	if c == nil {
		c = &Checker{}
	}
	next := *c
	next.tree = nil // the old tree describes the old document
	if c.styles != nil {
		s, err := c.styles.Restyle(cs)
		if err != nil {
			return nil, err
		}
		next.styles = s
	}
	next.sctx.Focus = carry(cs.New, c.sctx.Focus)
	next.sctx.Hover = carry(cs.New, c.sctx.Hover)
	next.sctx.Active = carry(cs.New, c.sctx.Active)
	rep, err := next.Check(ctx, cs.New)
	if err != nil {
		return nil, err
	}
	rep.recheck = &RecheckInfo{FullRunReason: "every rule runs again; no rule scopes are tracked"}
	if prev.LimitReached {
		rep.recheck.FullRunReason = "the previous report hit a result limit"
	}
	return rep, nil
}

// carry finds a node of an earlier snapshot in a later one: node indexes are
// never reused, so the same index names the same node unless it was removed.
func carry(d *onehtml.Document, n onehtml.Node) onehtml.Node {
	if !n.Valid() {
		return onehtml.Node{}
	}
	m := d.NodeAt(n.Index())
	if !m.Valid() || m.Name() != n.Name() {
		return onehtml.Node{}
	}
	return m
}

// Recheck says how the report was made when it came from
// [Checker.Recheck], and is nil for a report from Check.
func (r *Report) Recheck() *RecheckInfo {
	if r == nil {
		return nil
	}
	return r.recheck
}
