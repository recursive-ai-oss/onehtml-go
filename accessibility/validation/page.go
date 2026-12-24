package validation

import (
	"context"
	"iter"
	"net/url"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// Page is the page under check, handed to every rule: the document, its
// cascade, and helpers for what many rules ask (which elements are rendered,
// which are exposed to assistive technology, which can take focus). Helpers
// compute once and cache; a Page is used by one goroutine at a time.
type Page struct {
	// Doc is the parsed document.
	Doc *onehtml.Document
	// Styles is the cascade the check runs under.
	Styles *onehtml.Styles

	ctx           context.Context
	includePasses bool
	cssOnly       bool

	elems     []onehtml.Node
	byID      map[string][]onehtml.Node
	state     []uint8
	haveSt    bool
	tree      *accessibility.AXTree
	haveTree  bool
	facts     *accessibility.FactsMap
	rawFacts  *accessibility.Facts
	ci        []cinfo
	haveCI    bool
	formAssoc map[onehtml.Node]bool // the style context's form-associated elements, nil until asked

	styleOpts []onehtml.StyleOption // the options the cascade was built with, for restyling under another context
	baseURL   *url.URL
	haveBase  bool
	tasks     map[onehtml.Node]string       // see enclosingTask
	owners    map[onehtml.Node]onehtml.Node // see langOwner
	dataRows  map[onehtml.Node]bool         // see hasDataCell
	grids     []*tableGrid                  // see scanGrids
	scanned   bool
}

// Per-node state bits, filled in one pass over the document.
const (
	stNotRendered uint8 = 1 << iota // display: none on the element or an ancestor, or inside template contents
	stVisHidden                     // computed visibility hidden or collapse
	stAriaHidden                    // aria-hidden="true" on the element or an ancestor
	stInert                         // inert on the element or an ancestor
)

// Err returns the error that cancelled the check, if any. Rules with long
// loops may poll it.
func (p *Page) Err() error {
	if p == nil || p.ctx == nil {
		return nil
	}
	return p.ctx.Err()
}

// Elements iterates over every element in document order, an element's
// template contents directly after it. It never recurses on depth.
func (p *Page) Elements() iter.Seq[onehtml.Node] {
	p.collect()
	return func(yield func(onehtml.Node) bool) {
		if p == nil {
			return
		}
		for _, n := range p.elems {
			if !yield(n) {
				return
			}
		}
	}
}

// ElementList returns the slice behind [Page.Elements]. Do not modify it.
func (p *Page) ElementList() []onehtml.Node {
	if p == nil {
		return nil
	}
	p.collect()
	return p.elems
}

func (p *Page) collect() {
	if p == nil || p.elems != nil {
		return
	}
	p.elems = []onehtml.Node{}
	var stack []onehtml.Node
	push := func(n onehtml.Node) {
		if n.Valid() {
			stack = append(stack, n)
		}
	}
	push(p.Doc.Root().FirstChild())
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur.IsElement() {
			p.elems = append(p.elems, cur)
		}
		push(cur.NextSibling())
		push(cur.FirstChild())
		if cur.IsElement() {
			if tc := cur.TemplateContent(); tc.Valid() {
				push(tc.FirstChild())
			}
		}
	}
}

// ByID returns the elements whose id attribute is exactly id, in document
// order.
func (p *Page) ByID(id string) []onehtml.Node {
	if p == nil {
		return nil
	}
	if p.byID == nil {
		p.byID = map[string][]onehtml.Node{}
		for _, n := range p.ElementList() {
			if v, ok := n.Get("id"); ok && v != "" {
				p.byID[v] = append(p.byID[v], n)
			}
		}
	}
	return p.byID[id]
}

// Style returns the computed style of an element.
func (p *Page) Style(n onehtml.Node) *onehtml.ComputedStyle {
	if p == nil {
		return nil
	}
	return p.Styles.ComputedStyle(n)
}

// CSS returns one computed property of an element, serialized as the CSSOM
// does.
func (p *Page) CSS(n onehtml.Node, prop string) string {
	if p == nil {
		return ""
	}
	if cs := p.Styles.ComputedStyle(n); cs != nil {
		return cs.Get(prop)
	}
	return ""
}

func (p *Page) states() []uint8 {
	if p.haveSt {
		return p.state
	}
	p.haveSt = true
	p.state = make([]uint8, p.Doc.Len()+1)
	for _, n := range p.ElementList() {
		idx := n.Index()
		if idx < 0 || idx >= len(p.state) {
			continue
		}
		var st uint8
		if par := n.Parent(); par.Valid() {
			if par.IsElement() {
				st = p.state[par.Index()] &^ stVisHidden
			} else if par.Kind() == onehtml.FragmentNode {
				st = stNotRendered
			}
		}
		if n.Namespace() == onehtml.HTML || n.Namespace() == onehtml.SVG || n.Namespace() == onehtml.MathML {
			if p.CSS(n, "display") == "none" {
				st |= stNotRendered
			}
			if v := p.CSS(n, "visibility"); v == "hidden" || v == "collapse" {
				st |= stVisHidden
			}
		}
		if v, ok := n.Get("aria-hidden"); ok && eqFold(trim(v), "true") {
			st |= stAriaHidden
		}
		if n.Has("inert") {
			st |= stInert
		}
		p.state[idx] = st
	}
	return p.state
}

func (p *Page) st(n onehtml.Node) uint8 {
	if p == nil {
		return 0
	}
	s := p.states()
	if i := n.Index(); i >= 0 && i < len(s) {
		return s[i]
	}
	return 0
}

// Rendered reports whether the element generates a box: neither it nor an
// ancestor is display: none, and it is not inside template contents.
func (p *Page) Rendered(n onehtml.Node) bool { return p.st(n)&stNotRendered == 0 }

// VisibilityHidden reports a computed visibility of hidden or collapse.
func (p *Page) VisibilityHidden(n onehtml.Node) bool { return p.st(n)&stVisHidden != 0 }

// AriaHidden reports aria-hidden="true" on the element or an ancestor.
func (p *Page) AriaHidden(n onehtml.Node) bool { return p.st(n)&stAriaHidden != 0 }

// Inert reports the inert attribute on the element or an ancestor.
func (p *Page) Inert(n onehtml.Node) bool { return p.st(n)&stInert != 0 }

// Exposed approximates "included in the accessibility tree": rendered, not
// visibility-hidden, not aria-hidden and not inert.
func (p *Page) Exposed(n onehtml.Node) bool {
	return p.st(n)&(stNotRendered|stVisHidden|stAriaHidden|stInert) == 0
}

// Focusable reports whether the element can receive focus by script or click,
// from markup alone: a rendered, enabled, non-inert control or link, an
// element with a valid tabindex or contenteditable, a summary, an iframe.
func (p *Page) Focusable(n onehtml.Node) bool {
	if !n.IsElement() || !p.Rendered(n) || p.VisibilityHidden(n) || p.Inert(n) {
		return false
	}
	if _, ok := tabIndex(n); ok {
		return !disabled(n)
	}
	return natively(n)
}

// TabStop reports whether the element is in the sequential focus order:
// focusable and with no negative tabindex.
func (p *Page) TabStop(n onehtml.Node) bool {
	if !p.Focusable(n) {
		return false
	}
	if t, ok := tabIndex(n); ok && t < 0 {
		return false
	}
	return true
}

// tabIndex parses the tabindex attribute as a valid integer (HTML "rules for
// parsing integers"): optional white space and sign, then digits, junk after
// the digits ignored.
func tabIndex(n onehtml.Node) (int, bool) {
	v, ok := n.Get("tabindex")
	if !ok {
		return 0, false
	}
	return parseInt(v)
}

func parseInt(s string) (int, bool) {
	i := 0
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	neg := false
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		neg = s[i] == '-'
		i++
	}
	if i >= len(s) || !isDigit(s[i]) {
		return 0, false
	}
	v := 0
	for i < len(s) && isDigit(s[i]) {
		if v < 1<<30 {
			v = v*10 + int(s[i]-'0')
		}
		i++
	}
	if neg {
		v = -v
	}
	return v, true
}

func disabled(n onehtml.Node) bool {
	switch n.Name() {
	case "button", "input", "select", "textarea", "fieldset", "optgroup", "option":
		if n.Has("disabled") {
			return true
		}
		for a := range n.Ancestors() {
			if a.Is("fieldset") && a.Has("disabled") {
				// Controls inside the first legend of a disabled fieldset stay enabled.
				return !inFirstLegend(n, a)
			}
		}
	}
	return false
}

func inFirstLegend(n, fieldset onehtml.Node) bool {
	for c := range fieldset.Children() {
		if c.Is("legend") {
			for a := range n.Ancestors() {
				if a == c {
					return true
				}
			}
			return false
		}
	}
	return false
}

// natively reports whether the element is focusable without a tabindex.
func natively(n onehtml.Node) bool {
	if n.Namespace() != onehtml.HTML {
		return false
	}
	switch n.Name() {
	case "a", "area":
		return n.Has("href")
	case "button", "select", "textarea":
		return !disabled(n)
	case "input":
		if t, _ := n.Get("type"); eqFold(trim(t), "hidden") {
			return false
		}
		return !disabled(n)
	case "iframe":
		return true
	case "summary":
		par := n.Parent()
		if !par.Is("details") {
			return false
		}
		for c := range par.Children() {
			if c.Is("summary") {
				return c == n
			}
		}
	case "audio", "video":
		return n.Has("controls")
	}
	if v, ok := n.Get("contenteditable"); ok {
		v = lower(trim(v))
		return v == "" || v == "true" || v == "plaintext-only"
	}
	return false
}

// Facts returns the rendered facts of the page paired with its document, or
// nil when the checker was given none. A rule that reads them reports it in
// [Result.FactsUsed] through [Result.UsedFacts].
func (p *Page) Facts() *accessibility.FactsMap {
	if p == nil {
		return nil
	}
	return p.facts
}

// formAssociated reports whether the style context declares n a
// form-associated custom element. The list is read once, since every call of
// Styles.Context copies the context's lists.
func (p *Page) formAssociated(n onehtml.Node) bool {
	if p.formAssoc == nil {
		p.formAssoc = map[onehtml.Node]bool{}
		if l := p.Styles.Context().Lists; l != nil {
			for _, e := range l.FormAssociated {
				p.formAssoc[e] = true
			}
		}
	}
	return p.formAssoc[n]
}
