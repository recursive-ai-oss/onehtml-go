package onehtml

import (
	"fmt"

	"recursiveai.org/go/onehtml/internal/selector"
)

// ReplayResult is what [Replay] did with a saved transaction.
type ReplayResult struct {
	// Outcomes and Reasons have one entry per saved edit. A transaction with
	// any outcome other than [OutcomeApplied] applied nothing.
	Outcomes []Outcome
	Reasons  []string
	// Document holds the document's bytes after the edits, when a document was
	// given and every edit applied; the input bytes if no edit changed them.
	Document []byte
	// Sheets holds, when every edit applied, the bytes of every stylesheet
	// that was given, by name, edited or not.
	Sheets map[string][]byte
	// Ranges lists the rewritten regions of the document.
	Ranges []EditedRange
}

// Applied reports whether every edit applied.
func (r *ReplayResult) Applied() bool {
	for _, o := range r.Outcomes {
		if o != OutcomeApplied {
			return false
		}
	}
	return true
}

type resolver struct {
	d      *Document
	sheets map[string]*Stylesheet
	spans  map[[2]int][]Node
	sel    map[string]*Selector
}

// Replay resolves each saved edit against d and the stylesheets, which are
// named by [WithSheetName] or, for the <style> elements of d, "inline:<n>",
// and, when every edit resolved and fits its target, makes them with [Rewrite].
// Resolution follows the edit format: an anchor that still holds identifies
// the target (unless the locator selects exactly one different element,
// which is stale), otherwise the locator must select exactly one element
// (none is stale, several are ambiguous) whose fingerprint must agree. Nothing
// is guessed. d may be nil for an envelope that edits only stylesheets.
func Replay(d *Document, f *EditFile, sheets ...*Stylesheet) *ReplayResult {
	n := len(f.Edits)
	res := &ReplayResult{Outcomes: make([]Outcome, n), Reasons: make([]string, n)}
	rs := &resolver{d: d, sheets: map[string]*Stylesheet{}, sel: map[string]*Selector{}}
	if d != nil {
		for _, s := range d.Stylesheets() {
			rs.sheets[s.name] = s
		}
	}
	for _, s := range sheets {
		if s.name != "" {
			rs.sheets[s.name] = s
		}
	}
	edits := make([]Edit, n)
	bad := false
	for i := range f.Edits {
		e, o, why := rs.edit(&f.Edits[i])
		edits[i] = e
		res.Outcomes[i], res.Reasons[i] = o, why
		if o != OutcomeApplied {
			bad = true
		}
	}
	if bad {
		for i, o := range res.Outcomes {
			if o == OutcomeApplied {
				res.Outcomes[i] = OutcomeNotAttempted
			}
		}
		return res
	}
	rw := Rewrite(d, edits)
	copy(res.Outcomes, rw.Outcomes)
	copy(res.Reasons, rw.Reasons)
	if !rw.Applied() {
		return res
	}
	res.Document, res.Ranges = rw.Document, rw.Ranges
	res.Sheets = map[string][]byte{}
	for _, s := range sheets {
		if b, ok := rw.Sheets[s]; ok {
			res.Sheets[s.name] = b
		} else {
			res.Sheets[s.name] = append([]byte(nil), s.src...)
		}
	}
	return res
}

func (rs *resolver) edit(e *SavedEdit) (Edit, Outcome, string) {
	missing := func(m uint16, what string) (Edit, Outcome, string, bool) {
		if !e.Has(m) {
			return Edit{}, OutcomeInvalid, e.Op + " needs " + what, true
		}
		return Edit{}, "", "", false
	}
	if e.Op == "" {
		return Edit{}, OutcomeInvalid, "the edit has no op"
	}
	var need uint16
	var what string
	switch e.Op {
	case "setAttribute":
		need, what = HasName|HasValue, "name and value"
	case "removeAttribute":
		need, what = HasName, "name"
	case "replaceText":
		need, what = HasText, "text"
	case "insertBefore", "insertAfter", "prepend", "append", "wrap", "replace":
		need, what = HasHTML, "html"
	case "unwrap", "remove", "removeRule":
	case "setStyle", "setDeclaration":
		need, what = HasProperty|HasValue, "property and value"
	case "removeStyle", "removeDeclaration":
		need, what = HasProperty, "property"
	case "insertRule", "replaceRule":
		need, what = HasCSS, "css"
	default:
		return Edit{}, OutcomeInvalid, "unknown op " + fmt.Sprintf("%q", e.Op)
	}
	if r, o, w, bad := missing(need, what); bad {
		return r, o, w
	}
	var x Edit
	switch e.Op {
	case "setDeclaration", "removeDeclaration", "removeRule", "replaceRule":
		r, o, why := rs.rule(e.Target)
		if o != OutcomeApplied {
			return Edit{}, o, why
		}
		switch e.Op {
		case "setDeclaration":
			x = SetDeclaration(r, e.Property, e.Value, e.Important)
		case "removeDeclaration":
			x = RemoveDeclaration(r, e.Property)
		case "removeRule":
			x = RemoveRule(r)
		default:
			x = ReplaceRule(r, e.CSS)
		}
		return x, OutcomeApplied, ""
	case "insertRule":
		n := 0
		for _, t := range []*Target{e.Before, e.After, e.End} {
			if t != nil {
				n++
			}
		}
		if e.EndOfSheet {
			n++
		}
		if n != 1 {
			return Edit{}, OutcomeInvalid, "insertRule needs exactly one of before, after and end"
		}
		if e.EndOfSheet {
			if !e.Has(HasSheet) {
				return Edit{}, OutcomeInvalid, "insertRule at the end of a sheet needs sheet"
			}
			s := rs.sheets[e.Sheet]
			if s == nil {
				return Edit{}, OutcomeStale, "the stylesheet " + e.Sheet + " is not known"
			}
			return AppendRule(s, e.CSS), OutcomeApplied, ""
		}
		t := e.Before
		if t == nil {
			t = e.After
		}
		if t == nil {
			t = e.End
		}
		r, o, why := rs.rule(t)
		if o != OutcomeApplied {
			return Edit{}, o, why
		}
		switch {
		case e.Before != nil:
			return InsertRuleBefore(r, e.CSS), OutcomeApplied, ""
		case e.After != nil:
			return InsertRuleAfter(r, e.CSS), OutcomeApplied, ""
		}
		return InsertRuleAtEndOf(r, e.CSS), OutcomeApplied, ""
	}
	if e.Target == nil {
		return Edit{}, OutcomeInvalid, "the edit has no target"
	}
	n, o, why := rs.node(e.Target)
	if o != OutcomeApplied {
		return Edit{}, o, why
	}
	switch e.Op {
	case "setAttribute":
		x = SetAttribute(n, e.Name, e.Value)
	case "removeAttribute":
		x = RemoveAttribute(n, e.Name)
	case "replaceText":
		x = ReplaceText(n, e.Text)
	case "insertBefore":
		x = InsertHTMLBefore(n, e.HTML)
	case "insertAfter":
		x = InsertHTMLAfter(n, e.HTML)
	case "prepend":
		x = PrependHTML(n, e.HTML)
	case "append":
		x = AppendHTML(n, e.HTML)
	case "wrap":
		c := 1
		if e.Has(HasCount) {
			c = e.Count
		}
		x = WrapHTML(n, c, e.HTML)
	case "unwrap":
		x = Unwrap(n)
	case "replace":
		x = ReplaceWithHTML(n, e.HTML)
	case "remove":
		x = RemoveNode(n)
	case "setStyle":
		x = SetStyle(n, e.Property, e.Value, e.Important)
	case "removeStyle":
		x = RemoveStyle(n, e.Property)
	}
	return x, OutcomeApplied, ""
}

// --- targets ---

func (rs *resolver) rule(t *Target) (Rule, Outcome, string) {
	if t == nil || t.Kind != "rule" {
		return Rule{}, OutcomeInvalid, "the edit needs a rule target"
	}
	s := rs.sheets[t.Sheet]
	if s == nil {
		return Rule{}, OutcomeStale, "the stylesheet " + t.Sheet + " is not known"
	}
	if t.Fingerprint == nil || t.Fingerprint.has&fpDecl == 0 {
		return Rule{}, OutcomeInvalid, "the rule target has no declarations fingerprint"
	}
	var cands []int
	for i := range s.rules {
		r := &s.rules[i]
		if r.selText == t.Selector && equalStrings(r.atRules, t.AtRules) {
			cands = append(cands, i)
		}
	}
	var pick int
	if t.HasIndex {
		pick = -1
		for _, i := range cands {
			if s.rules[i].index == t.Index {
				pick = i
			}
		}
		if pick < 0 {
			return Rule{}, OutcomeStale, "no rule at that index"
		}
	} else {
		switch len(cands) {
		case 0:
			return Rule{}, OutcomeStale, "no such rule"
		case 1:
			pick = cands[0]
		default:
			return Rule{}, OutcomeAmbiguous, "several rules match"
		}
	}
	if s.declsHash(pick) != t.Fingerprint.Declarations {
		return Rule{}, OutcomeStale, "the rule's declarations differ"
	}
	return Rule{s, pick}, OutcomeApplied, ""
}

func (rs *resolver) node(t *Target) (Node, Outcome, string) {
	if rs.d == nil {
		return Node{}, OutcomeInvalid, "there is no document"
	}
	switch t.Kind {
	case "text", "comment":
		return rs.textTarget(t)
	case "", "element":
		return rs.element(t)
	}
	return Node{}, OutcomeInvalid, "unknown target kind " + t.Kind
}

func (rs *resolver) spanIndex() map[[2]int][]Node {
	if rs.spans == nil {
		rs.spans = map[[2]int][]Node{}
		for n := range rs.d.Nodes() {
			if n.Kind() != ElementNode {
				continue
			}
			if sp := n.Span(); sp.Valid() {
				k := [2]int{sp.Start, sp.End}
				rs.spans[k] = append(rs.spans[k], n)
			}
		}
	}
	return rs.spans
}

func (rs *resolver) locate(loc string) ([]Node, string) {
	s := rs.sel[loc]
	if s == nil {
		var err error
		if s, err = CompileSelector(loc); err != nil {
			return nil, err.Error()
		}
		rs.sel[loc] = s
	}
	var out []Node
	for n := range s.All(rs.d.Root()) {
		out = append(out, n)
	}
	return out, ""
}

func standalone(loc string) bool {
	l, err := selector.Parse(loc, nil)
	return err == nil && len(l.Items) == 1 && len(l.Items[0].Compounds) == 1
}

func (rs *resolver) element(t *Target) (Node, Outcome, string) {
	d := rs.d
	var cand Node
	byAnchor := false
	if a := t.Anchor; a != nil && a.Start >= 0 && a.End >= a.Start && a.End <= len(d.source) {
		if ns := rs.spanIndex()[[2]int{a.Start, a.End}]; len(ns) == 1 && sha256Tag(d.source[a.Start:a.End]) == a.Bytes {
			if fp := t.Fingerprint; fp == nil || fp.has&fpTag == 0 || ns[0].Name() == fp.Tag {
				cand, byAnchor = ns[0], true
			}
		}
	}
	var matches []Node
	if t.Locator != "" {
		var why string
		if matches, why = rs.locate(t.Locator); why != "" && !byAnchor {
			return Node{}, OutcomeInvalid, "the locator is not a selector: " + why
		}
	}
	if byAnchor {
		if len(matches) == 1 && matches[0] != cand {
			return Node{}, OutcomeStale, "the locator selects another element than the anchor"
		}
		return cand, OutcomeApplied, ""
	}
	if t.Locator == "" {
		return Node{}, OutcomeInvalid, "the target has neither an anchor that holds nor a locator"
	}
	switch len(matches) {
	case 0:
		return Node{}, OutcomeStale, "the locator selects nothing"
	case 1:
	default:
		return Node{}, OutcomeAmbiguous, "the locator selects several elements"
	}
	n := matches[0]
	fp := t.Fingerprint
	if fp == nil {
		return Node{}, OutcomeInvalid, "the target has neither an anchor that holds nor a fingerprint"
	}
	if fp.has&fpTag != 0 && n.Name() != fp.Tag {
		return Node{}, OutcomeStale, "the tag differs"
	}
	got := keyAttrs(n)
	want := fp.Attrs
	if len(got) != len(want) {
		return Node{}, OutcomeStale, "the attributes differ"
	}
	for k, v := range got {
		if w, ok := want[k]; !ok || w != v {
			return Node{}, OutcomeStale, "the attributes differ"
		}
	}
	if fp.has&fpText != 0 && textHash(n.TextContent()) != fp.Text {
		return Node{}, OutcomeStale, "the text differs"
	}
	if fp.has&fpPath != 0 && pathHash(n) != fp.Path && !standalone(t.Locator) {
		return Node{}, OutcomeStale, "the position differs"
	}
	return n, OutcomeApplied, ""
}

func (rs *resolver) textTarget(t *Target) (Node, Outcome, string) {
	if t.Parent == nil || !t.HasIndex {
		return Node{}, OutcomeInvalid, "a text or comment target needs a parent and an index"
	}
	p, o, why := rs.element(t.Parent)
	if o != OutcomeApplied {
		return Node{}, o, why
	}
	if t.Fingerprint == nil || t.Fingerprint.has&fpText == 0 {
		return Node{}, OutcomeInvalid, "the target has no text fingerprint"
	}
	i := 0
	var n Node
	for c := range p.Children() {
		if i == t.Index {
			n = c
			break
		}
		i++
	}
	if !n.Valid() {
		return Node{}, OutcomeStale, "the parent has no child at that index"
	}
	want := TextNode
	if t.Kind == "comment" {
		want = CommentNode
	}
	if n.Kind() != want {
		return Node{}, OutcomeStale, "the child at that index is another kind of node"
	}
	if textHash(n.Data()) != t.Fingerprint.Text {
		return Node{}, OutcomeStale, "the text differs"
	}
	return n, OutcomeApplied, ""
}
