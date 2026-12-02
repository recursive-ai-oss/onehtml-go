package validation

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// DefaultMaxResultsPerRule is how many results one rule may keep before the
// checker drops the rest, so a hostile page cannot fill memory.
const DefaultMaxResultsPerRule = 100000

// Checker holds a set of rules and runs them over documents. It is safe for
// concurrent use once built.
type Checker struct {
	rules   []Rule
	extra   []Rule
	only    []Rule
	hasOnly bool
	profile *Profile
	tags    []string
	crit    []string
	ids     []string
	passes  bool
	max     int
	sctx    onehtml.StyleContext
	sopts   []onehtml.StyleOption
	styles  *onehtml.Styles
	tree    *accessibility.AXTree
	facts   *accessibility.Facts
	factOpt []accessibility.MapOption
}

// Option configures a [Checker].
type Option func(*Checker)

// WithProfile runs only the rules that check a criterion of the profile. A
// best practice belongs to [ProfileAll] only. The zero Profile includes no
// criterion, so it selects no rules.
func WithProfile(p Profile) Option { return func(c *Checker) { c.profile = &p } }

// WithTags runs only rules carrying at least one of the tags ("cat.aria",
// "best-practice", "wcag2a", "wcag143", "ACT", ...), see [Info.AllTags].
func WithTags(tags ...string) Option { return func(c *Checker) { c.tags = append(c.tags, tags...) } }

// WithCriteria runs only rules that check at least one of the criteria, by
// number ("4.1.2").
func WithCriteria(numbers ...string) Option {
	return func(c *Checker) { c.crit = append(c.crit, numbers...) }
}

// WithRuleIDs runs exactly these rules. [New] fails for an id it does not know.
func WithRuleIDs(ids ...string) Option { return func(c *Checker) { c.ids = append(c.ids, ids...) } }

// WithExtraRules adds private rules to the built-in ones. Their ids must
// differ from each other and from the built-in ids.
func WithExtraRules(rules ...Rule) Option {
	return func(c *Checker) { c.extra = append(c.extra, rules...) }
}

// WithOnlyRules replaces the built-in rules with exactly these.
func WithOnlyRules(rules ...Rule) Option {
	return func(c *Checker) { c.only, c.hasOnly = append([]Rule(nil), rules...), true }
}

// WithPasses says whether passed results are kept in reports (default true).
// WithPasses(false) drops them; a rule that judged only passing targets is
// still not inapplicable.
func WithPasses(on bool) Option { return func(c *Checker) { c.passes = on } }

// WithMaxResultsPerRule bounds the results one rule keeps (default
// [DefaultMaxResultsPerRule]); [Report.LimitReached] says a rule hit it.
func WithMaxResultsPerRule(n int) Option { return func(c *Checker) { c.max = n } }

// WithStyleContext sets the media features and interaction state the cascade
// runs under. A context with focus, hover, active or target set labels every
// result "CSS only".
func WithStyleContext(ctx onehtml.StyleContext) Option { return func(c *Checker) { c.sctx = ctx } }

// WithStyleOptions passes options to the cascade: linked stylesheets the
// caller supplies, a base URL, a user stylesheet. The checker never fetches.
func WithStyleOptions(opts ...onehtml.StyleOption) Option {
	return func(c *Checker) { c.sopts = append(c.sopts, opts...) }
}

// WithStyles checks under a cascade the caller built (for example after
// [onehtml.Styles.Restyle]). It must belong to the document given to Check.
func WithStyles(s *onehtml.Styles) Option { return func(c *Checker) { c.styles = s } }

// WithTree checks with an accessibility tree the caller built (for example
// with [accessibility.WithFacts]) instead of building one. It must be a tree
// of the document given to Check, built under the same cascade; rules that
// read names and roles then use it as it is.
func WithTree(t *accessibility.AXTree) Option { return func(c *Checker) { c.tree = t } }

// WithFacts gives the checker the rendered facts of a browser capture of the
// document (see [accessibility.ParseFacts]). Rules that need layout then
// decide from the boxes, rectangles, computed styles and drawn text instead of
// reporting [NeedsRender], and name what they used in [Result.FactsUsed]; the
// accessibility tree the checker builds also uses them. Without WithFacts such
// rules never guess. Check fails with the facts error ([accessibility.ErrFacts])
// when the capture is not of the document checked. The map options choose the
// snapshot document and viewport.
func WithFacts(f *accessibility.Facts, options ...accessibility.MapOption) Option {
	return func(c *Checker) { c.facts, c.factOpt = f, options }
}

// New builds a checker. With no options it runs every built-in rule with
// passed results kept.
func New(opts ...Option) (*Checker, error) {
	c := &Checker{passes: true, max: DefaultMaxResultsPerRule}
	for _, o := range opts {
		if o != nil {
			o(c)
		}
	}
	all := c.only
	if !c.hasOnly {
		all = append(builtinRules(), c.extra...)
	}
	seen := map[string]bool{}
	for _, r := range all {
		if r == nil || r.Info() == nil {
			return nil, ErrNilRule
		}
		id := r.Info().ID
		if id == "" || seen[id] {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateRule, id)
		}
		seen[id] = true
	}
	for _, id := range c.ids {
		if !seen[id] {
			return nil, fmt.Errorf("%w: %q", ErrUnknownRule, id)
		}
	}
	for _, n := range c.crit {
		if _, ok := LookupCriterion(n); !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownCriterion, n)
		}
	}
	var sel []Rule
	for _, r := range all {
		if c.selects(r.Info()) {
			sel = append(sel, r)
		}
	}
	sort.SliceStable(sel, func(i, j int) bool { return sel[i].Info().ID < sel[j].Info().ID })
	c.rules = sel
	return c, nil
}

func (c *Checker) selects(i *Info) bool {
	if len(c.ids) > 0 {
		ok := false
		for _, id := range c.ids {
			ok = ok || id == i.ID
		}
		if !ok {
			return false
		}
	}
	if c.profile != nil && !c.profile.Selects(i) {
		return false
	}
	if len(c.tags) > 0 {
		ok := false
		for _, t := range c.tags {
			ok = ok || i.HasTag(t)
		}
		if !ok {
			return false
		}
	}
	if len(c.crit) > 0 {
		ok := false
		for _, n := range c.crit {
			for _, m := range i.Criteria {
				ok = ok || n == m
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// RuleError reports a rule that panicked: a bug in the rule, never in the
// input. Check returns it instead of a report.
type RuleError struct {
	RuleID string
	Panic  any
}

// Error implements error.
func (e *RuleError) Error() string {
	return fmt.Sprintf("validation: rule %s panicked: %v", e.RuleID, e.Panic)
}

// Rules returns the descriptions of the rules this checker runs, in id order.
func (c *Checker) Rules() []*Info {
	if c == nil {
		return nil
	}
	out := make([]*Info, len(c.rules))
	for i, r := range c.rules {
		out[i] = r.Info()
	}
	return out
}

// Errors of the checker, matched with [errors.Is]. The error text after the
// sentinel's own words names the rule or criterion.
var (
	// ErrNoDocument is returned by Check for a nil document.
	ErrNoDocument = errors.New("validation: nil document")
	// ErrNilRule is returned by New for a nil rule, or one whose Info is nil.
	ErrNilRule = errors.New("validation: nil rule")
	// ErrUnknownRule is returned by New for a rule id that no rule has
	// ([WithRuleIDs]).
	ErrUnknownRule = errors.New("validation: unknown rule")
	// ErrDuplicateRule is returned by New for two rules with the same id, or
	// a rule with an empty id ([WithExtraRules], [WithOnlyRules]).
	ErrDuplicateRule = errors.New("validation: duplicate or empty rule id")
	// ErrUnknownCriterion is returned by New for a success criterion number
	// that WCAG does not have ([WithCriteria]).
	ErrUnknownCriterion = errors.New("validation: unknown criterion")
)

// Check runs every selected rule over the document and returns the labelled
// results. The cascade is built under the checker's style context unless
// [WithStyles] supplied one. Cancelling ctx stops the check between rules and
// returns ctx's error. Nothing is fetched and no script runs.
func (c *Checker) Check(ctx context.Context, doc *onehtml.Document) (*Report, error) {
	if doc == nil || doc.Len() == 0 {
		return nil, ErrNoDocument
	}
	if c == nil {
		c = &Checker{}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	styles := c.styles
	if styles == nil {
		styles = doc.Style(append([]onehtml.StyleOption{onehtml.WithStyleContext(c.sctx)}, c.sopts...)...)
	}
	sc := styles.Context()
	p := &Page{Doc: doc, Styles: styles, ctx: ctx, includePasses: c.passes, styleOpts: c.sopts,
		cssOnly: sc.Focus.Valid() || sc.Hover.Valid() || sc.Active.Valid() || sc.TargetFragment != ""}
	if c.tree != nil {
		p.tree, p.haveTree = c.tree, true
	}
	if c.facts != nil {
		fm, err := c.facts.Map(doc, c.factOpt...)
		if err != nil {
			return nil, err
		}
		p.facts, p.rawFacts = fm, c.facts
	}
	rep := &Report{Document: doc, StyleContext: sc, Profile: c.profile}
	for _, r := range c.rules {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		info := r.Info()
		rep.Rules = append(rep.Rules, info)
		rp := &Reporter{p: p, info: info, max: c.max}
		if err := runRule(r, p, rp); err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if rp.limited {
			rep.LimitReached = true
		}
		if rp.count == 0 {
			rep.Results = append(rep.Results, &Result{RuleID: info.ID, Rule: info, Outcome: Inapplicable, Message: "nothing to check"})
			continue
		}
		rep.Results = append(rep.Results, rp.results...)
	}
	rep.finish(p)
	return rep, nil
}

func runRule(r Rule, p *Page, rp *Reporter) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = &RuleError{RuleID: r.Info().ID, Panic: v}
		}
	}()
	r.Check(p, rp)
	return nil
}

// Check is the happy path: a checker with every built-in rule over the
// document, under the default style context. It returns [ErrNoDocument] for a
// nil or zero document.
//
// Check takes no context.Context: it is CPU-bound and limited (the document's
// size limits and [WithMaxResultsPerRule]). Use [Checker.Check] with a context
// to cancel a long check between rules.
func Check(doc *onehtml.Document, opts ...Option) (*Report, error) {
	c, err := New(opts...)
	if err != nil {
		return nil, err
	}
	return c.Check(context.Background(), doc)
}
