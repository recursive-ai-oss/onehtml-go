package validation

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"sort"
	"strings"
	"unicode/utf8"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/internal/savehook"
)

// ToolVersion is the version of the validation package reported in exports.
// It must match the release.
const ToolVersion = "1.0.0"

// ExportOption configures one of the Report.Write exports. An option an export
// has no use for is ignored; each option's doc says which exports it affects.
type ExportOption func(*exportConfig)

// exportConfig holds what the export options set. The zero value gives
// compact output with failed and needs-review results only.
type exportConfig struct {
	url           string
	indented      bool
	maxHTMLLength int
	passed        bool
	inapplicable  bool
}

func newExportConfig(opts []ExportOption) exportConfig {
	var c exportConfig
	for _, f := range opts {
		if f != nil {
			f(&c)
		}
	}
	return c
}

// WithExportURL gives the address of the checked document, written where an
// export names the artifact. Without one the exports use a urn made from the
// SHA-256 of the bytes.
func WithExportURL(u string) ExportOption { return func(c *exportConfig) { c.url = u } }

// WithIndent says whether the JSON is indented (default false: compact). It
// affects every export.
func WithIndent(on bool) ExportOption { return func(c *exportConfig) { c.indented = on } }

// WithMaxHTMLLength sets the longest snippet of source an export quotes, in
// bytes (default 300; n <= 0 selects the default). It affects the axe-style
// JSON and SARIF.
func WithMaxHTMLLength(n int) ExportOption { return func(c *exportConfig) { c.maxHTMLLength = n } }

// WithPassedResults says whether SARIF also writes passed results (kind pass;
// default false). It is ignored by the other exports.
func WithPassedResults(on bool) ExportOption { return func(c *exportConfig) { c.passed = on } }

// WithInapplicableResults says whether SARIF also writes one notApplicable
// result for each rule that found nothing to check (default false). It is
// ignored by the other exports.
func WithInapplicableResults(on bool) ExportOption {
	return func(c *exportConfig) { c.inapplicable = on }
}

func (o exportConfig) maxHTML() int {
	if o.maxHTMLLength <= 0 {
		return 300
	}
	return o.maxHTMLLength
}

func (o exportConfig) uri(r *Report) string {
	if o.url != "" {
		return uriReference(o.url)
	}
	return "urn:onehtml:document:sha256:" + r.sha()
}

func (r *Report) sha() string {
	h := sha256.Sum256(r.Document.Source())
	return hex.EncodeToString(h[:])
}

func writeJSON(w io.Writer, v any, indent bool) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if indent {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// startTag returns the source text of the target's start tag, cut to max
// bytes at a character boundary, and its byte range.
func (r *Report) startTag(res *Result, max int) (text string, start, end int, ok bool) {
	n := res.Target
	if !n.Valid() {
		return "", 0, 0, false
	}
	if !n.IsElement() {
		n = n.Parent()
	}
	sp := n.StartTagSpan()
	src := r.Document.Source()
	if !sp.Valid() || sp.End > len(src) || sp.Start > sp.End {
		return "", 0, 0, false
	}
	b := src[sp.Start:sp.End]
	if len(b) > max {
		b = b[:max]
		for len(b) > 0 && !utf8.Valid(b) {
			b = b[:len(b)-1]
		}
	}
	return string(b), sp.Start, sp.End, true
}

func (r *Report) locatorOf(res *Result) string {
	n := res.Target
	if !n.Valid() {
		return ""
	}
	if !n.IsElement() {
		n = n.Parent()
	}
	l, _ := r.Locator(&Result{Target: n})
	return l
}

// replacement is one byte range of the document an edit changes.
type replacement struct {
	Start, End int
	Text       []byte
}

// replacementFor runs an edit alone and reads what it changed as one range:
// the bytes between the common prefix and suffix of the old and new text.
func (r *Report) replacementFor(e onehtml.Edit) (replacement, bool) {
	res := onehtml.Rewrite(r.Document, []onehtml.Edit{e})
	if !res.Applied() || res.Document == nil {
		return replacement{}, false
	}
	a, b := r.Document.Source(), res.Document
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	j := 0
	for j < len(a)-i && j < len(b)-i && a[len(a)-1-j] == b[len(b)-1-j] {
		j++
	}
	return replacement{i, len(a) - j, b[i : len(b)-j]}, true
}

// --- native JSON ---

type jsonCriterion struct {
	Number  string `json:"number"`
	Handle  string `json:"handle"`
	Level   string `json:"level"`
	Version string `json:"version"`
}

type jsonSource struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Aspect string `json:"aspect,omitempty"`
}

type jsonRule struct {
	ID           string          `json:"id"`
	Description  string          `json:"description"`
	Help         string          `json:"help"`
	Impact       string          `json:"impact"`
	BestPractice bool            `json:"bestPractice"`
	Needs        string          `json:"needs"`
	Sources      []jsonSource    `json:"sources"`
	Criteria     []jsonCriterion `json:"criteria"`
	Tags         []string        `json:"tags"`
	Fix          *string         `json:"fix"`
	NoFixReason  *string         `json:"noFixReason"`
}

func newJSONRule(i *Info) jsonRule {
	jr := jsonRule{ID: i.ID, Description: i.Description, Help: i.Help, Impact: i.Impact.String(), BestPractice: i.BestPractice(),
		Needs: i.Needs.String(), Tags: i.AllTags(), Fix: nilIfEmpty(i.Fix), NoFixReason: nilIfEmpty(i.NoFixReason), Sources: []jsonSource{}, Criteria: []jsonCriterion{}}
	for _, s := range i.Sources {
		jr.Sources = append(jr.Sources, jsonSource{s.Kind.String(), s.ID, s.Aspect})
	}
	for _, n := range i.Criteria {
		if c, ok := LookupCriterion(n); ok {
			jr.Criteria = append(jr.Criteria, jsonCriterion{c.Number, c.Name, c.Level.String(), c.Introduced.String()})
		}
	}
	return jr
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type jsonSourceRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

type jsonTarget struct {
	Tag     string           `json:"tag"`
	Locator string           `json:"locator,omitempty"`
	Source  *jsonSourceRange `json:"source,omitempty"`
}

type jsonFinding struct {
	Attribute string `json:"attribute,omitempty"`
	Value     string `json:"value,omitempty"`
	Message   string `json:"message,omitempty"`
}

type jsonSuggested struct {
	Description string `json:"description"`
	// Edit is the index of the edit in the report's suggestedEdits envelope;
	// a suggestion with no saved form has none.
	Edit *int `json:"edit,omitempty"`
}

type jsonResult struct {
	Rule         string          `json:"rule"`
	Outcome      string          `json:"outcome"`
	Message      string          `json:"message"`
	Target       *jsonTarget     `json:"target"`
	Findings     []jsonFinding   `json:"findings"`
	TaskImpact   map[string]any  `json:"taskImpact"`
	CSSOnly      bool            `json:"cssOnly"`
	FactsUsed    []string        `json:"factsUsed"`
	FactsMissing []string        `json:"factsMissing"`
	Suggested    []jsonSuggested `json:"suggested"`
}

// outcomeName is the native export's spelling of an outcome: failed, passed,
// needs-review, needs-render or inapplicable.
func outcomeName(res *Result) string {
	switch {
	case res.Outcome == CantTell && res.NeedsRender:
		return "needs-render"
	case res.Outcome == CantTell:
		return "needs-review"
	}
	return lower(res.Outcome.String())
}

// WriteJSON writes the report as the native results document: format
// "onehtml-results", version 1. Strings are UTF-8 with <, >, & and ' left
// unescaped (the output is not meant to be embedded in HTML). Suggested edits
// are written as the byte range of the original document each one replaces.
func (r *Report) WriteJSON(w io.Writer, options ...ExportOption) error {
	if r == nil || r.Document == nil {
		return ErrNoDocument
	}
	opts := newExportConfig(options)
	sc := r.StyleContext
	media := "screen"
	if sc.Print {
		media = "print"
	}
	scheme := "light"
	if sc.DarkScheme {
		scheme = "dark"
	}
	vw, vh := sc.ViewportWidth, sc.ViewportHeight
	if vw == 0 {
		vw = 1280
	}
	if vh == 0 {
		vh = 720
	}
	doc := map[string]any{"sha256": r.sha()}
	if opts.url != "" {
		doc["url"] = opts.url
	}
	var profile any
	if r.Profile != nil {
		profile = r.Profile.Name
	}
	rules := make([]jsonRule, 0, len(r.Rules))
	for _, i := range r.Rules {
		rules = append(rules, newJSONRule(i))
	}
	envelope, idx := r.suggestedEnvelope()
	results := make([]jsonResult, 0, len(r.Results))
	for _, res := range r.Results {
		jr := jsonResult{Rule: res.RuleID, Outcome: outcomeName(res), Message: res.Message, Findings: []jsonFinding{},
			TaskImpact: map[string]any{"blocksTask": res.BlocksTask, "reason": nil}, CSSOnly: res.CSSOnly,
			FactsUsed: nonNil(res.FactsUsed), FactsMissing: nonNil(res.FactsMissing), Suggested: []jsonSuggested{}}
		if res.BlocksTask {
			jr.TaskImpact["reason"] = res.TaskReason
		}
		if res.Target.Valid() {
			n := res.Target
			if !n.IsElement() {
				n = n.Parent()
			}
			t := &jsonTarget{Tag: n.Name(), Locator: r.locatorOf(res)}
			if _, s, e, ok := r.startTag(res, 1<<30); ok {
				t.Source = &jsonSourceRange{s, e}
			}
			jr.Target = t
		}
		for _, f := range res.Findings {
			jr.Findings = append(jr.Findings, jsonFinding(f))
		}
		for j, s := range res.Suggested {
			js := jsonSuggested{Description: s.Description}
			if k := idx[res][j]; k >= 0 {
				js.Edit = &k
			}
			jr.Suggested = append(jr.Suggested, js)
		}
		results = append(results, jr)
	}
	// Field order is fixed by marshalling an ordered struct.
	type styleCtx struct {
		ViewportWidth  float64 `json:"viewportWidth"`
		ViewportHeight float64 `json:"viewportHeight"`
		Media          string  `json:"media"`
		ColorScheme    string  `json:"colorScheme"`
		ReducedMotion  string  `json:"reducedMotion"`
		Contrast       string  `json:"contrast"`
		ForcedColors   bool    `json:"forcedColors"`
		CSSOnly        bool    `json:"cssOnly"`
		Focus          string  `json:"focus,omitempty"`
		Hover          string  `json:"hover,omitempty"`
		Active         string  `json:"active,omitempty"`
		Target         string  `json:"target,omitempty"`
	}
	motion, contrast := "no-preference", "no-preference"
	if sc.ReducedMotion {
		motion = "reduce"
	}
	if sc.Contrast != "" {
		contrast = string(sc.Contrast)
	}
	locate := func(n onehtml.Node) string {
		l, _ := r.Locator(&Result{Target: n})
		return l
	}
	target := ""
	if sc.TargetFragment != "" {
		for n := range r.Document.Root().Descendants() {
			if v, ok := n.Get("id"); ok && v == sc.TargetFragment {
				target = locate(n)
				break
			}
		}
	}
	cssOnly := sc.Focus.Valid() || sc.Hover.Valid() || sc.Active.Valid() || sc.TargetFragment != ""
	return writeJSON(w, struct {
		Format       string          `json:"format"`
		Version      int             `json:"version"`
		Document     map[string]any  `json:"document"`
		StyleContext styleCtx        `json:"styleContext"`
		Profile      any             `json:"profile"`
		LimitReached bool            `json:"limitReached"`
		Rules        []jsonRule      `json:"rules"`
		Results      []jsonResult    `json:"results"`
		Suggested    json.RawMessage `json:"suggestedEdits"`
	}{"onehtml-results", 1, doc, styleCtx{vw, vh, media, scheme, motion, contrast, sc.ForcedColors, cssOnly,
		locate(sc.Focus), locate(sc.Hover), locate(sc.Active), target},
		profile, r.LimitReached, rules, results, envelope}, opts.indented)
}

// --- axe-compatible JSON ---

type axeCheck struct {
	ID      string        `json:"id"`
	Data    []jsonFinding `json:"data"`
	Message string        `json:"message"`
}

type axeNode struct {
	HTML           string         `json:"html"`
	Impact         *string        `json:"impact"`
	Target         []string       `json:"target"`
	Any            []axeCheck     `json:"any"`
	All            []axeCheck     `json:"all"`
	None           []axeCheck     `json:"none"`
	FailureSummary string         `json:"failureSummary,omitempty"`
	OneHTML        map[string]any `json:"onehtml"`
}

type axeRule struct {
	ID          string    `json:"id"`
	Impact      *string   `json:"impact"`
	Tags        []string  `json:"tags"`
	Description string    `json:"description"`
	Help        string    `json:"help"`
	HelpURL     string    `json:"helpUrl"`
	Nodes       []axeNode `json:"nodes"`
}

func axeHelpURL(i *Info) string {
	for _, s := range i.Sources {
		if s.Kind == SourceAxe {
			return "https://dequeuniversity.com/rules/axe/4.14/" + s.ID
		}
	}
	return ""
}

// WriteAxeJSON writes the report in the shape axe-core's results object has:
// violations, passes, incomplete and inapplicable, each a list of rules with
// nodes. The mapping is lossy: needs-review and needs-render are both
// incomplete (the node's onehtml.outcome says which), a node's target is its
// locator, html is the start tag as written, and the one check in any carries
// the rule's own message since these rules are not built from axe's checks.
func (r *Report) WriteAxeJSON(w io.Writer, options ...ExportOption) error {
	if r == nil || r.Document == nil {
		return ErrNoDocument
	}
	opts := newExportConfig(options)
	groups := map[string]map[string]*axeRule{"violations": {}, "passes": {}, "incomplete": {}, "inapplicable": {}}
	for _, res := range r.Results {
		g := "inapplicable"
		switch res.Outcome {
		case Failed:
			g = "violations"
		case Passed:
			g = "passes"
		case CantTell:
			g = "incomplete"
		}
		ar := groups[g][res.RuleID]
		if ar == nil {
			ar = &axeRule{ID: res.RuleID, Tags: res.Rule.AllTags(), Description: res.Rule.Description, Help: res.Rule.Help,
				HelpURL: axeHelpURL(res.Rule), Nodes: []axeNode{}}
			if g == "violations" || g == "incomplete" {
				imp := res.Rule.Impact.String()
				ar.Impact = &imp
			}
			groups[g][res.RuleID] = ar
		}
		if g == "inapplicable" {
			continue
		}
		html, _, _, _ := r.startTag(res, opts.maxHTML())
		node := axeNode{HTML: html, Target: []string{r.locatorOf(res)}, Any: []axeCheck{}, All: []axeCheck{}, None: []axeCheck{},
			OneHTML: map[string]any{"outcome": outcomeName(res), "blocksTask": res.BlocksTask, "cssOnly": res.CSSOnly,
				"factsMissing": nonNil(res.FactsMissing), "suggestedEdits": len(res.Suggested)}}
		if ar.Impact != nil {
			node.Impact = ar.Impact
			fs := make([]jsonFinding, 0, len(res.Findings))
			lines := []string{res.Message}
			for _, f := range res.Findings {
				fs = append(fs, jsonFinding(f))
				if f.Message != "" {
					lines = append(lines, f.Message)
				}
			}
			node.Any = []axeCheck{{ID: res.RuleID, Data: fs, Message: res.Message}}
			if g == "violations" {
				node.FailureSummary = strings.Join(lines, "\n")
			}
		}
		ar.Nodes = append(ar.Nodes, node)
	}
	list := func(g string) []*axeRule {
		var ids []string
		for id := range groups[g] {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		out := make([]*axeRule, 0, len(ids))
		for _, id := range ids {
			out = append(out, groups[g][id])
		}
		return out
	}
	doc := struct {
		TestEngine      map[string]string `json:"testEngine"`
		TestRunner      map[string]string `json:"testRunner"`
		TestEnvironment map[string]any    `json:"testEnvironment"`
		ToolOptions     map[string]any    `json:"toolOptions"`
		URL             string            `json:"url,omitempty"`
		Violations      []*axeRule        `json:"violations"`
		Passes          []*axeRule        `json:"passes"`
		Incomplete      []*axeRule        `json:"incomplete"`
		Inapplicable    []*axeRule        `json:"inapplicable"`
	}{map[string]string{"name": "onehtml-validation", "version": ToolVersion}, map[string]string{"name": "onehtml-validation"},
		map[string]any{}, map[string]any{}, opts.url, list("violations"), list("passes"), list("incomplete"), list("inapplicable")}
	return writeJSON(w, doc, opts.indented)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// SuggestedEditFile returns every suggested edit of the report as one
// edit-format envelope, in report order, so one replay applies them all. Each
// edit's meta names the rule, its criteria and "suggested": true. A suggestion
// that cannot be saved (for example an edit of another document) is left out;
// [Report.SuggestedEdits] lists it. The same holds for suggestions past what
// one export reads for them (16 MiB of target paths and text).
func (r *Report) SuggestedEditFile() *onehtml.EditFile {
	f, _ := r.suggestedFile()
	return f
}

// suggestedFile builds the envelope and, for each result, the index in it of
// each of the result's suggestions (-1 where there is none).
func (r *Report) suggestedFile() (*onehtml.EditFile, map[*Result][]int) {
	idx := map[*Result][]int{}
	empty := &onehtml.EditFile{Edits: []onehtml.SavedEdit{}}
	if r == nil || r.Document == nil {
		return empty, idx
	}
	var edits []onehtml.Edit
	for _, res := range r.Results {
		crit, _ := json.Marshal(nonNil(res.Rule.Criteria))
		rule, _ := json.Marshal(res.RuleID)
		meta := json.RawMessage(`{"rule":` + string(rule) + `,"criteria":` + string(crit) + `,"suggested":true}`)
		for _, s := range res.Suggested {
			edits = append(edits, s.Edit.WithMeta(meta))
		}
	}
	if len(edits) == 0 {
		return empty, idx
	}
	f, at := savehook.Edits(r.Document, edits, maxSavedEditBytes)
	file := f.(*onehtml.EditFile)
	if len(file.Edits) == 0 {
		file = empty
	}
	for _, res := range r.Results {
		if n := len(res.Suggested); n > 0 {
			idx[res], at = at[:n:n], at[n:]
		}
	}
	return file, idx
}

// maxSavedEditBytes bounds what one export reads to save suggested edits:
// every saved edit states its target's path and a hash of its text, so many
// suggestions for deeply nested elements would read the page many times over.
const maxSavedEditBytes = 16 << 20

func (r *Report) suggestedEnvelope() (json.RawMessage, map[*Result][]int) {
	f, idx := r.suggestedFile()
	return json.RawMessage(onehtml.MarshalEditFile(f)), idx
}
