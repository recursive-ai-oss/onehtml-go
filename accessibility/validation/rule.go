package validation

import (
	"strings"

	"recursiveai.org/go/onehtml"
)

// Outcome is what a rule concluded about one target. The values are the
// outcomes of the W3C ACT Rules Format and of EARL.
type Outcome uint8

const (
	// Inapplicable means the rule had nothing to check. A result with this
	// outcome has no target.
	Inapplicable Outcome = iota
	// Failed means the target does not satisfy the rule.
	Failed
	// Passed means the target satisfies the rule.
	Passed
	// CantTell means a program cannot decide: a person has to judge, or
	// rendered facts (layout, painted pixels, a running script) are missing.
	CantTell
)

// String returns the EARL spelling: "failed", "passed", "cantTell" or
// "inapplicable".
func (o Outcome) String() string {
	switch o {
	case Failed:
		return "failed"
	case Passed:
		return "passed"
	case CantTell:
		return "cantTell"
	}
	return "inapplicable"
}

// Impact is how much a failure of a rule matters, in axe-core's four steps.
type Impact uint8

const (
	// Minor is a nuisance.
	Minor Impact = iota
	// Moderate makes a task harder.
	Moderate
	// Serious blocks some people from a task.
	Serious
	// Critical blocks people from the page.
	Critical
)

// String returns "minor", "moderate", "serious" or "critical".
func (i Impact) String() string {
	switch i {
	case Moderate:
		return "moderate"
	case Serious:
		return "serious"
	case Critical:
		return "critical"
	}
	return "minor"
}

// SourceKind says where a rule's definition comes from.
type SourceKind uint8

const (
	// SourceACT is a W3C ACT rule; the ID is its six-character identifier.
	SourceACT SourceKind = iota
	// SourceAxe is a rule with an axe-core counterpart; the ID is axe's rule id.
	SourceAxe
	// SourceTechnique is a WCAG failure technique such as "F77".
	SourceTechnique
	// SourceOwn is a check of this library's own.
	SourceOwn
)

// String returns "act", "axe", "failure-technique" or "own".
func (k SourceKind) String() string {
	switch k {
	case SourceACT:
		return "act"
	case SourceAxe:
		return "axe"
	case SourceTechnique:
		return "failure-technique"
	}
	return "own"
}

// Source is one origin of a rule.
type Source struct {
	Kind SourceKind
	ID   string
	// Aspect names the part of the rule this source covers when one rule
	// implements several ACT rules (the CSS property, for the text spacing
	// rules). Results carry the same name in [Result.Aspect].
	Aspect string
}

// Needs says what a rule must know beyond the markup.
type Needs uint8

const (
	// NeedsStatic rules read the DOM, the cascade and computed values only.
	NeedsStatic Needs = iota
	// NeedsFacts rules decide fully only with rendered facts (layout, paint);
	// without them they report CantTell, naming what is missing.
	NeedsFacts
	// NeedsPerson rules always ask a person to judge.
	NeedsPerson
)

// String returns "static", "rendered-facts" or "person".
func (n Needs) String() string {
	switch n {
	case NeedsFacts:
		return "rendered-facts"
	case NeedsPerson:
		return "person"
	}
	return "static"
}

// Info describes a rule: its identity, the standards it checks and the text a
// report shows. Descriptions are this library's own wording.
type Info struct {
	// ID is the rule's stable identifier: axe-core's id where an axe rule is
	// the counterpart, otherwise ours. Identifiers are unique in a checker.
	ID string
	// Description says what the rule checks; Help says how to fix a failure.
	Description, Help string
	// Impact is the severity of a failure.
	Impact Impact
	// Sources lists every origin of the rule.
	Sources []Source
	// Criteria are the WCAG success criteria it checks, by number ("1.4.3").
	// A rule with none is a best practice.
	Criteria []string
	// Tags are further labels ("cat.aria"); the checker adds the WCAG tags
	// derived from Criteria and "best-practice" and "ACT" where they apply.
	Tags []string
	// Needs says whether the rule is static.
	Needs Needs
	// Fix names the one judgement-free edit the rule suggests, or NoFixReason
	// says why there is none.
	Fix, NoFixReason string
}

// BestPractice reports whether the rule checks no success criterion.
func (i *Info) BestPractice() bool { return i != nil && len(i.Criteria) == 0 }

// AllTags returns Tags plus the derived WCAG labels, in a stable order:
// axe-style version and level tags ("wcag2a", "wcag21aa"), criterion tags
// ("wcag143"), "best-practice" and "ACT".
func (i *Info) AllTags() []string {
	if i == nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	add := func(t string) {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	for _, t := range i.Tags {
		add(t)
	}
	for _, n := range i.Criteria {
		c, ok := LookupCriterion(n)
		if !ok {
			continue
		}
		add(c.LevelTag())
	}
	for _, n := range i.Criteria {
		add("wcag" + strings.ReplaceAll(n, ".", ""))
	}
	if i.BestPractice() {
		add("best-practice")
	}
	for _, s := range i.Sources {
		if s.Kind == SourceACT {
			add("ACT")
			break
		}
	}
	return out
}

// HasTag reports whether AllTags contains tag.
func (i *Info) HasTag(tag string) bool {
	for _, t := range i.AllTags() {
		if t == tag {
			return true
		}
	}
	return false
}

// Rule is one accessibility check. Implementations must be deterministic,
// keep no state between calls, never recurse on the depth of the document and
// report through the [Reporter] they are given. To add a private rule, build
// one with [NewRule] and pass it to [New] with [WithExtraRules].
type Rule interface {
	// Info describes the rule. The result must not change between calls.
	Info() *Info
	// Check judges the page and reports every target.
	Check(p *Page, r *Reporter)
}

type funcRule struct {
	info Info
	fn   func(*Page, *Reporter)
}

func (f *funcRule) Info() *Info                { return &f.info }
func (f *funcRule) Check(p *Page, r *Reporter) { f.fn(p, r) }

// NewRule makes a [Rule] from a description and a function.
func NewRule(info Info, check func(p *Page, r *Reporter)) Rule {
	if check == nil {
		check = func(*Page, *Reporter) {}
	}
	return &funcRule{info: info, fn: check}
}

// Finding is one detail of a failure: the attribute at fault, its value and a
// sentence.
type Finding struct {
	Attribute string
	Value     string
	Message   string
}

// Suggestion is a judgement-free fix a rule proposes. The library never
// applies it; pass Edit to [onehtml.Document.Apply] to do so.
type Suggestion struct {
	Description string
	Edit        onehtml.Edit

	// saved says what the edit does in the edit format's terms, when the
	// library built it (attribute edits); exports write it into the envelope.
	saved *savedEdit
}

// savedEdit is an attribute edit in the form the edit format saves it.
type savedEdit struct {
	target      onehtml.Node
	name, value string
	remove      bool
}

// Result is one outcome of one rule on one target.
type Result struct {
	// RuleID is the rule's id; Rule is its description.
	RuleID string
	Rule   *Info
	// Outcome is the verdict. A rule that found nothing to check has one
	// Inapplicable result with no Target.
	Outcome Outcome
	// Message is a sentence about this result.
	Message string
	// Target is the element (or text node) judged; the zero Node for
	// Inapplicable.
	Target onehtml.Node
	// Aspect says which of a rule's ACT sources the result belongs to; see
	// [Source.Aspect]. Empty for rules with one source per kind.
	Aspect string
	// Findings detail a failure.
	Findings []Finding
	// Suggested are fixes the rule names; empty where it has none.
	Suggested []Suggestion
	// NeedsRender marks a CantTell that rendered facts could settle, and
	// FactsMissing names them.
	NeedsRender  bool
	FactsMissing []string
	// FactsUsed names the rendered facts the verdict rests on; empty for a
	// verdict from markup and styles alone.
	FactsUsed []string
	// BlocksTask is set when the target is focusable, has a widget role or
	// sits inside a form or dialog: the problem can stand between a person and
	// a task. TaskReason is "interactive", "form" or "dialog".
	BlocksTask bool
	TaskReason string
	// CSSOnly is set when the style context has interaction state, so the
	// result reflects the stylesheet alone: script-driven states are invisible.
	CSSOnly bool
}

// Reporter collects the results of one rule. The checker makes one for each
// rule it runs and it is for that rule's goroutine only; a nil or zero Reporter
// returns results that nothing collects.
type Reporter struct {
	p       *Page
	info    *Info
	results []*Result
	count   int
	max     int
	limited bool
}

func (r *Reporter) add(o Outcome, n onehtml.Node, msg string) *Result {
	if r == nil || r.p == nil || r.info == nil {
		return &Result{Outcome: o, Message: msg, Target: n} // not collected: no rule is running
	}
	r.count++
	res := &Result{RuleID: r.info.ID, Rule: r.info, Outcome: o, Message: msg, Target: n, CSSOnly: r.p.cssOnly}
	if o == Passed && !r.p.includePasses {
		return res // counted, so the rule is not inapplicable, but not kept
	}
	if len(r.results) >= r.max {
		r.limited = true
		return res
	}
	r.results = append(r.results, res)
	return res
}

// Passed reports that n satisfies the rule.
func (r *Reporter) Passed(n onehtml.Node, msg string) *Result { return r.add(Passed, n, msg) }

// Failed reports that n violates the rule. The returned result can take
// suggestions with [Result.Suggest].
func (r *Reporter) Failed(n onehtml.Node, msg string, findings ...Finding) *Result {
	res := r.add(Failed, n, msg)
	res.Findings = findings
	return res
}

// CantTell reports that a person has to judge n.
func (r *Reporter) CantTell(n onehtml.Node, msg string) *Result { return r.add(CantTell, n, msg) }

// NeedsRender reports that n cannot be judged without rendered facts and
// names the facts missing.
func (r *Reporter) NeedsRender(n onehtml.Node, msg string, missing ...string) *Result {
	res := r.add(CantTell, n, msg)
	res.NeedsRender = true
	res.FactsMissing = missing
	return res
}

// Suggest attaches a suggested fix to a failed result and returns the result.
func (res *Result) Suggest(description string, e onehtml.Edit) *Result {
	if res == nil {
		return nil
	}
	res.Suggested = append(res.Suggested, Suggestion{Description: description, Edit: e})
	return res
}

// InAspect labels the result with the aspect of the rule it judges and
// returns it.
func (res *Result) InAspect(a string) *Result {
	if res == nil {
		return nil
	}
	res.Aspect = a
	return res
}

// suggestSetAttribute attaches the edit that sets an attribute, in a form the
// exports can also save.
func (res *Result) suggestSetAttribute(description string, el onehtml.Node, name, value string) *Result {
	if res == nil {
		return nil
	}
	res.Suggested = append(res.Suggested, Suggestion{description, onehtml.SetAttribute(el, name, value), &savedEdit{el, name, value, false}})
	return res
}

// suggestRemoveAttribute attaches the edit that removes an attribute.
func (res *Result) suggestRemoveAttribute(description string, el onehtml.Node, name string) *Result {
	if res == nil {
		return nil
	}
	res.Suggested = append(res.Suggested, Suggestion{description, onehtml.RemoveAttribute(el, name), &savedEdit{el, name, "", true}})
	return res
}
