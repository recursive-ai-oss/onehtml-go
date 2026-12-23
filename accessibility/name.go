package accessibility

import (
	"strings"
	"unicode"

	"recursiveai.org/go/onehtml"
)

// The accessible name and description computation (Accessible Name and
// Description Computation 1.2, section 4.3, with HTML-AAM and SVG-AAM native
// sources and the Chrome profile).

// maxNameStack bounds the frames of one name computation: the name
// machine keeps its own stack, so input depth never reaches the Go stack.
const maxNameStack = 1 << 19

// nameResult is the outcome of a name computation.
type nameResult struct {
	text         string
	fromTitle    bool
	fromContents bool // the name is the element's own contents (step 2F)
	src          nameSource
}

// nameSourceKind says which step of the name computation supplied the name.
type nameSourceKind uint8

const (
	srcNone        nameSourceKind = iota
	srcContents                   // the element's own contents
	srcAttribute                  // an attribute of the element
	srcRelated                    // another element: aria-labelledby, a label, a caption
	srcPlaceholder                // a placeholder
)

type nameSource struct {
	kind nameSourceKind
	attr string
}

type nameFlags struct {
	lb        bool // inside an aria-labelledby traversal: 2B is skipped
	direct    bool // the root or a node an attribute references directly
	traversed bool // reached by recursion into contents or references
	label     bool // contents of a native label: hidden children are skipped by default
}

func nonEmpty(in []string) []string {
	out := in[:0:0]
	for _, s := range in {
		if trimSpace(s) != "" {
			out = append(out, trimSpace(s))
		}
	}
	return out
}

// transformed applies the parent's text-transform to a text node's data.
func (t *AXTree) transformed(n onehtml.Node) string {
	d := n.Data()
	p := parentOf(n)
	if p.Is("option") {
		return d // an option's label is not styled by its select
	}
	if !p.IsElement() || t.styles == nil {
		return d
	}
	cs := t.cstyle(p)
	if cs == nil {
		return d
	}
	return applyTransform(d, cs.Get("text-transform"))
}

// applyTransform applies text-transform (CSS Text 3) to rendered text.
func applyTransform(d, tt string) string {
	switch tt {
	case "uppercase":
		return strings.ToUpper(d)
	case "lowercase":
		return strings.ToLower(d)
	case "capitalize":
		var b strings.Builder
		start := true
		for _, r := range d {
			if start && unicode.IsLetter(r) {
				b.WriteRune(unicode.ToTitle(r))
				start = false
				continue
			}
			if unicode.IsSpace(r) {
				start = true
			} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
				start = false
			}
			b.WriteRune(r)
		}
		return b.String()
	}
	return d
}

// childrenForName lists the children a name reads: the DOM children that no
// aria-owns adopted, then the owned elements.
func (t *AXTree) childrenForName(n onehtml.Node) []onehtml.Node {
	var out []onehtml.Node
	for ch := range flatKids(n) {
		if ch.IsElement() {
			if _, ok := t.ownerOf(ch.Index()); ok {
				continue
			}
		}
		if ch.Kind() == onehtml.TextNode || ch.IsElement() {
			out = append(out, ch)
		}
	}
	for _, o := range t.owned[int32(n.Index())] {
		out = append(out, t.doc.NodeAt(int(o)))
	}
	return out
}

// isBlockForName decides whether a child is set off by spaces: its display is
// not inline after blockification (profile: positioned-blockification).
func (t *AXTree) isBlockForName(n onehtml.Node) bool {
	if n.Is("br") {
		return false
	}
	d := t.displayOf(n)
	return d != "inline"
}

// displayOf is the display value used for name spacing: blockified for
// positioned and floated elements and for flex and grid items.
func (t *AXTree) displayOf(n onehtml.Node) string {
	if t.styles == nil {
		return t.defaultDisplay(n)
	}
	cs := t.cstyle(n)
	if cs == nil {
		return "inline"
	}
	d := cs.Get("display")
	if d == "inline" {
		switch cs.Get("position") {
		case "absolute", "fixed":
			return "block"
		}
		if f := cs.Get("float"); f != "none" && f != "" {
			return "block"
		}
		if p := parentOf(n); p.IsElement() {
			if pc := t.cstyle(p); pc != nil {
				switch pc.Get("display") {
				case "flex", "inline-flex", "grid", "inline-grid", "grid-lanes", "inline-grid-lanes":
					return "block"
				}
			}
		}
	}
	return d
}

func (t *AXTree) defaultDisplay(n onehtml.Node) string {
	switch n.Name() {
	case "div", "p", "ul", "ol", "li", "table", "tr", "td", "th", "h1", "h2", "h3", "h4", "h5", "h6", "section", "article", "nav", "header", "footer", "main", "aside", "form", "fieldset", "blockquote", "pre", "dl", "dt", "dd", "figure", "figcaption", "details", "summary", "address", "hr":
		return "block"
	}
	return "inline"
}

// --- native sources ---

// isEmbeddedControl is the set of step 2E: widgets whose value stands for them
// inside another name.
func (t *AXTree) isEmbeddedControl(n onehtml.Node, role string) bool {
	switch role {
	case "textbox", "searchbox", "combobox", "listbox", "slider", "spinbutton", "progressbar", "meter", "scrollbar":
		return true
	}
	return false
}

func (t *AXTree) embeddedValue(n onehtml.Node, role string) string {
	switch role {
	case "textbox", "searchbox":
		if n.Is("input") {
			return t.inputValue(n)
		}
		if n.Is("textarea") {
			return collapse(t.textareaValue(n))
		}
		return collapse(t.plainContents(n))
	case "combobox", "listbox":
		if n.Is("select") {
			var parts []string
			for _, o := range t.selectedOptions(n) {
				parts = append(parts, t.optionText(o))
			}
			return strings.Join(parts, " ")
		}
		if n.Is("input") {
			return t.inputValue(n)
		}
		var parts []string
		for d := range n.Descendants() {
			if d.IsElement() && t.roleOf(d) == "option" && asciiLower(attrOr(d, "aria-selected")) == "true" {
				parts = append(parts, collapse(t.plainContents(d)))
			}
		}
		return strings.Join(parts, " ")
	default:
		if v := trimSpace(attrOr(n, "aria-valuetext")); v != "" {
			return v
		}
		if v := trimSpace(attrOr(n, "aria-valuenow")); v != "" {
			return v
		}
		if n.Is("input") {
			return trimSpace(attrOr(n, "value"))
		}
		if n.Is("meter") || n.Is("progress") {
			return trimSpace(attrOr(n, "value"))
		}
	}
	return ""
}

// plainContents reads descendants' text without further name sources.
func (t *AXTree) plainContents(n onehtml.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Kind() == onehtml.TextNode && t.hid[d.Index()]&hDisplay == 0 {
			b.WriteString(d.Data())
		}
	}
	return b.String()
}

func (t *AXTree) textareaValue(n onehtml.Node) string { return n.TextContent() }

func (t *AXTree) inputValue(n onehtml.Node) string {
	v := attrOr(n, "value")
	ty := asciiLower(trimSpace(attrOr(n, "type")))
	if ty == "password" {
		return strings.Repeat("\u2022", utf16Len(v))
	}
	return strings.NewReplacer("\n", "", "\r", "").Replace(v)
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n++
		if r > 0xffff {
			n++
		}
	}
	return n
}

// selectedOptions follows HTML 4.10.7: options with selectedness, and for a
// single-choice select the first non-disabled option when none is selected.
//
// The result is cached per select: every option asks for it, and walking the
// select each time would be quadratic in its options.
func (t *AXTree) selectedOptions(sel onehtml.Node) []onehtml.Node {
	if r, ok := t.selOpts[sel.Index()]; ok {
		return r
	}
	r := t.computeSelectedOptions(sel)
	if t.selOpts == nil {
		t.selOpts = map[int][]onehtml.Node{}
	}
	t.selOpts[sel.Index()] = r
	return r
}

func (t *AXTree) computeSelectedOptions(sel onehtml.Node) []onehtml.Node {
	var opts, out []onehtml.Node
	for d := range sel.Descendants() {
		if d.Is("option") {
			opts = append(opts, d)
			if d.Has("selected") {
				out = append(out, d)
			}
		}
	}
	multiple := sel.Has("multiple")
	if len(out) > 1 && !multiple {
		out = out[len(out)-1:]
	}
	if len(out) == 0 && !multiple {
		size := 1
		if v, ok := sel.Get("size"); ok {
			if k, ok := parseInt(v); ok && k > 0 {
				size = k
			}
		}
		if size <= 1 {
			for _, o := range opts {
				if !o.Has("disabled") && !(parentOf(o).Is("optgroup") && parentOf(o).Has("disabled")) {
					return []onehtml.Node{o}
				}
			}
		}
	}
	return out
}

func (t *AXTree) optionText(o onehtml.Node) string {
	if l := trimSpace(attrOr(o, "label")); l != "" {
		return l
	}
	return collapse(o.TextContent())
}

// labelsOf returns the label elements of a labelable element in document order.
func (t *AXTree) labelsOf(idx int32) []int32 {
	if t.labelMap == nil {
		t.labelMap = map[int32][]int32{}
		for n := range t.doc.Nodes() {
			if !n.Is("label") {
				continue
			}
			var target onehtml.Node
			if f, ok := n.Get("for"); ok {
				if id, ok := t.idOf(f); ok {
					target = t.doc.NodeAt(int(id))
				}
			} else {
				for d := range n.Descendants() {
					if t.labelable(d) {
						target = d
						break
					}
				}
			}
			if target.Valid() && t.labelable(target) {
				t.labelMap[int32(target.Index())] = append(t.labelMap[int32(target.Index())], int32(n.Index()))
			}
		}
	}
	return t.labelMap[idx]
}

// labelable is isLabelable plus the custom elements the host defined as
// form-associated through the style context.
func (t *AXTree) labelable(n onehtml.Node) bool {
	if isLabelable(n) {
		return true
	}
	if t.styles == nil || !n.IsElement() || n.Namespace() != onehtml.HTML || !strings.Contains(n.Name(), "-") {
		return false
	}
	// Read once: every call of Context copies the lists.
	t.formOnce.Do(func() { t.formAssoc = formAssociated(t.styles) })
	return t.formAssoc[n]
}

// formAssociated is the set of the form-associated elements the styles'
// context lists.
func formAssociated(s *onehtml.Styles) map[onehtml.Node]bool {
	m := map[onehtml.Node]bool{}
	if l := s.Context().Lists; l != nil {
		for _, n := range l.FormAssociated {
			m[n] = true
		}
	}
	return m
}

func isLabelable(n onehtml.Node) bool {
	if !n.IsElement() || n.Namespace() != onehtml.HTML {
		return false
	}
	switch n.Name() {
	case "button", "meter", "output", "progress", "select", "textarea":
		return true
	case "input":
		return asciiLower(trimSpace(attrOr(n, "type"))) != "hidden"
	}
	return false
}

// isEditingHost reports whether the element is a contenteditable host.
func isEditingHost(n onehtml.Node) bool {
	v, ok := n.Get("contenteditable")
	if !ok {
		return false
	}
	switch asciiLower(trimSpace(v)) {
	case "", "true", "plaintext-only":
		return true
	}
	return false
}

// figureCaption returns the figcaption of a figure whose only other content is
// the image (and white space), the case HTML-AAM gives to the image.
func figureCaption(img onehtml.Node) onehtml.Node {
	fig := parentOf(img)
	if !fig.Is("figure") {
		return onehtml.Node{}
	}
	var fc onehtml.Node
	for c := range flatKids(fig) {
		switch {
		case c.Kind() == onehtml.TextNode && trimSpace(c.Data()) == "":
		case c.Index() == img.Index():
		case c.Is("figcaption") && !fc.Valid():
			fc = c
		default:
			return onehtml.Node{}
		}
	}
	return fc
}
