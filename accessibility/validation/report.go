package validation

import (
	"iter"
	"sort"

	"recursiveai.org/go/onehtml"
)

// Report is the outcome of a check. It is plain data, safe for concurrent reads
// once Check has returned, except that [Report.Locator] builds an index on first
// use and so is for one goroutine at a time. A nil or zero Report is empty:
// its queries answer nothing and its exports return [ErrNoDocument].
type Report struct {
	// Document is the document checked and StyleContext the context its
	// cascade ran under.
	Document     *onehtml.Document
	StyleContext onehtml.StyleContext
	// Profile is the profile the checker selected rules by, or nil.
	Profile *Profile
	// Rules are the rules that ran, in id order.
	Rules []*Info
	// Results are ordered by rule id (bytewise), then the document order of
	// the target, then outcome (failed, passed, cantTell). A rule that found
	// nothing to check contributes one Inapplicable result. The order never
	// depends on how rules were registered.
	Results []*Result
	// LimitReached is set when a rule dropped results at the per-rule limit.
	LimitReached bool

	loc     *onehtml.LocatorIndex
	recheck *RecheckInfo
}

func outcomeRank(o Outcome) int {
	switch o {
	case Failed:
		return 0
	case Passed:
		return 1
	case CantTell:
		return 2
	}
	return 3
}

func (r *Report) finish(p *Page) {
	sort.SliceStable(r.Results, func(i, j int) bool {
		a, b := r.Results[i], r.Results[j]
		if a.RuleID != b.RuleID {
			return a.RuleID < b.RuleID
		}
		if ai, bi := a.Target.Index(), b.Target.Index(); ai != bi {
			return ai < bi
		}
		return outcomeRank(a.Outcome) < outcomeRank(b.Outcome)
	})
	type impact struct {
		blocks bool
		reason string
	}
	memo := map[int]impact{}
	for _, res := range r.Results {
		if !res.Target.Valid() {
			continue
		}
		key := res.Target.Index()
		im, ok := memo[key]
		if !ok {
			im.blocks, im.reason = taskImpact(p, res.Target)
			memo[key] = im
		}
		res.BlocksTask, res.TaskReason = im.blocks, im.reason
	}
}

// taskImpact says whether the target can stand between a person and a task:
// it is focusable, or has a widget role, or sits in a form or dialog.
func taskImpact(p *Page, n onehtml.Node) (bool, string) {
	if !n.IsElement() {
		n = n.Parent()
	}
	if p.Focusable(n) || isWidgetRole(explicitRole(n)) {
		return true, "interactive"
	}
	if reason := enclosingTask(p, n); reason != "" {
		return true, reason
	}
	return false, ""
}

// enclosingTask is "form" or "dialog" for the nearest ancestor of n that is
// one, or "". The answer is kept for every ancestor passed, so that many
// results deep in a page do not each walk to the top.
func enclosingTask(p *Page, n onehtml.Node) string {
	if p.tasks == nil {
		p.tasks = map[onehtml.Node]string{}
	}
	reason := ""
	var passed []onehtml.Node
	for a := n.Parent(); a.Valid(); a = a.Parent() {
		if r, ok := p.tasks[a]; ok {
			reason = r
			break
		}
		passed = append(passed, a)
		if !a.IsElement() {
			continue
		}
		if role := explicitRole(a); a.Is("form") || role == "form" {
			reason = "form"
			break
		} else if a.Is("dialog") || role == "dialog" || role == "alertdialog" {
			reason = "dialog"
			break
		}
	}
	for _, a := range passed {
		p.tasks[a] = reason
	}
	return reason
}

// WithOutcome iterates over the results with the outcome, in report order.
func (r *Report) WithOutcome(o Outcome) iter.Seq[*Result] {
	return func(yield func(*Result) bool) {
		if r == nil {
			return
		}
		for _, res := range r.Results {
			if res.Outcome == o && !yield(res) {
				return
			}
		}
	}
}

// Count returns how many results have the outcome.
func (r *Report) Count(o Outcome) int {
	if r == nil {
		return 0
	}
	n := 0
	for _, res := range r.Results {
		if res.Outcome == o {
			n++
		}
	}
	return n
}

// ForRule iterates over the results of one rule.
func (r *Report) ForRule(id string) iter.Seq[*Result] {
	return func(yield func(*Result) bool) {
		if r == nil {
			return
		}
		for _, res := range r.Results {
			if res.RuleID == id && !yield(res) {
				return
			}
		}
	}
}

// Locator returns a selector that picks out the result's target uniquely in
// the document, and false when none exists.
func (r *Report) Locator(res *Result) (string, bool) {
	if r == nil || res == nil || r.Document == nil || !res.Target.Valid() || !res.Target.IsElement() {
		return "", false
	}
	if r.loc == nil {
		r.loc = onehtml.NewLocatorIndex(r.Document)
	}
	return r.loc.Locator(res.Target)
}

// SuggestedEdits returns every suggested edit of every result, in report
// order. The library never applies them.
func (r *Report) SuggestedEdits() []onehtml.Edit {
	if r == nil {
		return nil
	}
	var out []onehtml.Edit
	for _, res := range r.Results {
		for _, s := range res.Suggested {
			out = append(out, s.Edit)
		}
	}
	return out
}
