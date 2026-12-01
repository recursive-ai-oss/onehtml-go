package accessibility

import (
	"strings"
	"unicode"

	"recursiveai.org/go/onehtml"
)

// The accessible name and description computation (Accessible Name and
// Description Computation 1.2, section 4.3, with HTML-AAM and SVG-AAM native
// sources and the Chrome profile).

const maxNameDepth = 2048

// nameResult is the outcome of a name computation.
type nameResult struct {
	text         string
	fromTitle    bool
	fromContents bool // the name is the element's own contents (step 2F)
}

type nameCtx struct {
	t        *AXTree
	rootBits uint8
	root     int32
	used     map[int32]bool
	active   map[int32]bool
	depth    int
	title    bool
	content  bool
}

type nameFlags struct {
	lb        bool // inside an aria-labelledby traversal: 2B is skipped
	direct    bool // the root or a node an attribute references directly
	traversed bool // reached by recursion into contents or references
	label     bool // contents of a native label: hidden children are skipped by default
}

func (t *AXTree) newNameCtx(root onehtml.Node) *nameCtx {
	return &nameCtx{t: t, rootBits: t.hid[root.Index()], root: int32(root.Index()),
		used: map[int32]bool{}, active: map[int32]bool{}}
}

// computeName gives the accessible name of an element, whether or not it has
// a node in the tree.
func (t *AXTree) computeName(el onehtml.Node) nameResult {
	c := t.newNameCtx(el)
	s := c.node(el, nameFlags{direct: true})
	return nameResult{text: collapse(s), fromTitle: c.title, fromContents: c.content}
}

// computeDescription gives the accessible description (section 4.3.3 of
// AccName, with aria-description and title as the fallbacks).
func (t *AXTree) computeDescription(el onehtml.Node, name nameResult) string {
	if v, ok := el.Get("aria-describedby"); ok {
		c := t.newNameCtx(el)
		var parts []string
		seen := map[int32]bool{}
		for i, id := range fields(v) {
			if i >= t.cfg.maxIDRefs {
				t.limitHit = true
				break
			}
			ref, ok := t.ids[id]
			if !ok || seen[ref] {
				continue
			}
			seen[ref] = true
			c.used[ref] = true
			rc := nameCtx{t: t, rootBits: t.hid[ref], root: c.root, used: c.used, active: map[int32]bool{}}
			s := rc.node(t.doc.NodeAt(int(ref)), nameFlags{direct: true, traversed: true, lb: true})
			parts = append(parts, s)
		}
		if d := collapse(strings.Join(nonEmpty(parts), " ")); d != "" {
			return d
		}
	}
	if d := collapse(attrOr(el, "aria-description")); d != "" {
		return d
	}
	if title, ok := el.Get("title"); ok && !name.fromTitle {
		if d := collapse(title); d != "" && d != name.text {
			return d
		}
	}
	return ""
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

func (c *nameCtx) over() bool {
	c.t.work++
	if c.t.work > c.t.cfg.maxNameWork {
		c.t.limitHit = true
		return true
	}
	return false
}

// text returns a text node's contribution.
func (c *nameCtx) text(n onehtml.Node) string {
	if c.t.hid[n.Index()]&^c.rootBits != 0 {
		return ""
	}
	return c.t.transformed(n)
}

// transformed applies the parent's text-transform to a text node's data.
func (t *AXTree) transformed(n onehtml.Node) string {
	d := n.Data()
	p := n.Parent()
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

// node computes the contribution of one node (steps 2A to 2I).
func (c *nameCtx) node(n onehtml.Node, fl nameFlags) string {
	t := c.t
	switch n.Kind() {
	case onehtml.TextNode:
		return c.text(n)
	case onehtml.ElementNode:
	default:
		return ""
	}
	if c.over() || c.depth > maxNameDepth {
		return ""
	}
	idx := int32(n.Index())
	// 2A: hidden nodes contribute nothing unless hidden only for reasons the
	// root has too (profile: name-hidden-referenced).
	onlyVis := false
	if d := t.hid[idx] &^ c.rootBits; !fl.direct && d != 0 {
		if d != hVis {
			return ""
		}
		onlyVis = true
	}
	if !fl.direct && c.used[idx] {
		return ""
	}
	if c.active[idx] {
		return ""
	}
	c.active[idx] = true
	c.depth++
	defer func() { c.active[idx] = false; c.depth-- }()
	if n.Is("wbr") {
		return ""
	}
	if onlyVis {
		// Hidden by visibility only: its visible descendants still count.
		return c.contents(n, fl)
	}
	role := t.roleOf(n)
	embedded := (fl.traversed || fl.direct) && idx != c.root && t.isEmbeddedControl(n, role)

	// 2B: aria-labelledby.
	if !fl.lb {
		if v, ok := n.Get("aria-labelledby"); ok {
			var parts []string
			seen := map[int32]bool{}
			var refs []int32
			for i, id := range fields(v) {
				if i >= t.cfg.maxIDRefs {
					t.limitHit = true
					break
				}
				if ref, ok := t.ids[id]; ok && !seen[ref] {
					seen[ref] = true
					refs = append(refs, ref)
				}
			}
			if len(refs) > 0 {
				for _, r := range refs {
					c.used[r] = true
				}
				for _, r := range refs {
					rn := t.doc.NodeAt(int(r))
					if r == idx {
						// Naming itself: its own label counts, the rest does not loop.
						if s := trimSpace(attrOr(n, "aria-label")); s != "" {
							parts = append(parts, s)
						} else if s := trimSpace(attrOr(n, "title")); s != "" {
							parts = append(parts, s)
						}
						continue
					}
					sub := nameCtx{t: t, rootBits: t.hid[r], root: c.root, used: c.used, active: c.active, depth: c.depth}
					s := sub.node(rn, nameFlags{lb: true, direct: true, traversed: true})
					if sub.title {
						c.title = c.title || false
					}
					parts = append(parts, s)
				}
				if s := strings.Join(nonEmpty(parts), " "); s != "" {
					return s
				}
			}
		}
	}
	// 2C: aria-label.
	if !embedded {
		if s := trimSpace(attrOr(n, "aria-label")); s != "" {
			return s
		}
	}
	// 2E: an embedded control contributes its value.
	if embedded {
		if s := c.embeddedValue(n, role); s != "" {
			return s
		}
	}
	// 2D: native sources.
	if s, done := c.native(n, role, fl); done {
		return s
	}
	// 2F: contents.
	if c.allowsContents(n, role, fl) {
		if s := c.contents(n, fl); trimSpace(s) != "" || fl.traversed {
			if idx == c.root {
				c.content = true
			}
			return s
		}
	}
	// 2I: tooltip.
	if title := trimSpace(attrOr(n, "title")); title != "" && !(role == "generic" && !fl.traversed) {
		if n.Has("title") {
			c.title = idx == c.root
			return title
		}
	}
	// An img with no alt that fills its figure is named by the figcaption.
	if n.Is("img") && !n.Has("alt") {
		if fc := figureCaption(n); fc.Valid() {
			sub := nameCtx{t: t, rootBits: t.hid[fc.Index()], root: c.root, used: c.used, active: c.active, depth: c.depth}
			if s := sub.sub(fc, fl); trimSpace(s) != "" {
				return s
			}
		}
	}
	// Placeholders and defaults.
	if n.Is("input") || n.Is("textarea") {
		if p := trimSpace(attrOr(n, "placeholder")); p != "" {
			return p
		}
		if p := trimSpace(attrOr(n, "aria-placeholder")); p != "" {
			return p
		}
	}
	if n.Is("input") {
		switch asciiLower(trimSpace(attrOr(n, "type"))) {
		case "submit":
			return "Submit"
		case "reset":
			return "Reset"
		case "image":
			return "Submit"
		}
	}
	return ""
}

func (c *nameCtx) allowsContents(n onehtml.Node, role string, fl nameFlags) bool {
	if n.Is("select") {
		return false
	}
	if fl.traversed {
		return true
	}
	if fl.direct && !fl.traversed {
		// The root: its role decides.
		r := role
		if r == "" {
			switch c.t.chromeRoleOf(n) {
			case "DisclosureTriangle":
				return true
			}
		}
		if r == "row" || n.Namespace() == onehtml.HTML && isEditingHost(n) {
			return false
		}
		return roleNameFrom(r) == nameContents
	}
	return false
}

// contents assembles ::before, the children and ::after (step 2F).
func (c *nameCtx) contents(n onehtml.Node, fl nameFlags) string {
	t := c.t
	var b strings.Builder
	add := func(s string, block bool) {
		if block {
			b.WriteByte(' ')
			b.WriteString(s)
			b.WriteByte(' ')
		} else {
			b.WriteString(s)
		}
	}
	if p := t.pseudo(n, "before"); p.ok {
		add(p.text, p.block || p.alt)
	}
	if n.Is("br") {
		b.WriteByte(' ')
	}
	// Elements with no child nodes in the tree: textarea, option and SVG
	// title, desc and metadata are read through their text.
	for _, ch := range t.childrenForName(n) {
		switch ch.Kind() {
		case onehtml.TextNode:
			b.WriteString(c.text(ch))
		case onehtml.ElementNode:
			s := c.node(ch, nameFlags{traversed: true, lb: fl.lb, label: fl.label})
			if s == "" {
				if ch.Is("br") || t.hid[ch.Index()]&hDisplay == 0 && t.isBlockForName(ch) {
					b.WriteByte(' ')
				}
				continue
			}
			add(s, t.isBlockForName(ch))
		}
	}
	if p := t.pseudo(n, "after"); p.ok {
		add(p.text, p.block || p.alt)
	}
	return b.String()
}

// childrenForName lists the children a name reads: the DOM children that no
// aria-owns adopted, then the owned elements.
func (t *AXTree) childrenForName(n onehtml.Node) []onehtml.Node {
	var out []onehtml.Node
	for ch := range n.Children() {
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
		if p := n.Parent(); p.IsElement() {
			if pc := t.cstyle(p); pc != nil {
				switch pc.Get("display") {
				case "flex", "inline-flex", "grid", "inline-grid":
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

// native applies the host language's text alternatives (step 2D). done says
// the source settled the name, possibly to the empty string.
func (c *nameCtx) native(n onehtml.Node, role string, fl nameFlags) (string, bool) {
	t := c.t
	isRoot := fl.direct
	switch n.Namespace() {
	case onehtml.SVG:
		for ch := range n.Children() {
			if ch.Namespace() == onehtml.SVG && ch.Name() == "title" {
				if s := collapse(ch.TextContent()); s != "" {
					return s, true
				}
				break
			}
		}
		return "", false
	case onehtml.HTML:
	default:
		return "", false
	}
	name := n.Name()
	switch name {
	case "input", "select", "textarea", "meter", "output", "progress", "button":
		if isRoot {
			ty := ""
			if name == "input" {
				ty = asciiLower(trimSpace(attrOr(n, "type")))
				if ty == "hidden" {
					return "", false
				}
			}
			if s := c.labelsText(n); s != "" {
				return s, true
			}
			switch ty {
			case "button", "submit", "reset":
				if v := trimSpace(attrOr(n, "value")); v != "" {
					return v, true
				}
			case "image":
				if v := trimSpace(attrOr(n, "alt")); v != "" {
					return v, true
				}
			}
		}
	case "img", "area":
		if alt, ok := n.Get("alt"); ok {
			if a := trimSpace(alt); a != "" {
				return a, true
			}
			// An empty alt text is the name; neither title nor contents follow.
			return "", true
		}
		_ = role
	case "fieldset":
		for ch := range n.Children() {
			if ch.Is("legend") {
				if t.hid[ch.Index()]&hDisplay != 0 {
					continue
				}
				if s := c.sub(ch, fl); trimSpace(s) != "" {
					return s, true
				}
				break
			}
		}
	case "table":
		for ch := range n.Children() {
			if ch.Is("caption") {
				if t.hid[ch.Index()]&hDisplay != 0 {
					continue
				}
				if s := c.sub(ch, fl); trimSpace(s) != "" {
					return s, true
				}
				break
			}
		}
	case "figure":
		for ch := range n.Children() {
			if ch.Is("figcaption") {
				if t.hid[ch.Index()]&hDisplay != 0 {
					continue
				}
				if s := c.sub(ch, fl); trimSpace(s) != "" {
					return s, true
				}
				break
			}
		}
	case "optgroup", "option", "track":
		if l := trimSpace(attrOr(n, "label")); l != "" {
			return l, true
		}
	}
	return "", false
}

// sub reads the contents of a native label-like element (a label, legend,
// caption) as part of the name of another node.
func (c *nameCtx) sub(el onehtml.Node, fl nameFlags) string {
	if c.t.hid[el.Index()]&^c.rootBits != 0 {
		return ""
	}
	idx := int32(el.Index())
	if c.active[idx] {
		return ""
	}
	c.active[idx] = true
	defer func() { c.active[idx] = false }()
	return c.contents(el, nameFlags{traversed: true, lb: fl.lb, label: true})
}

// labelsText joins the contents of the label elements of a control.
func (c *nameCtx) labelsText(n onehtml.Node) string {
	t := c.t
	labels := t.labelsOf(int32(n.Index()))
	if len(labels) == 0 {
		return ""
	}
	var parts []string
	for _, l := range labels {
		ln := t.doc.NodeAt(int(l))
		if t.hid[l]&hDisplay != 0 {
			continue
		}
		sub := nameCtx{t: t, rootBits: t.hid[l], root: c.root, used: c.used, active: c.active, depth: c.depth}
		s := sub.sub(ln, nameFlags{traversed: true})
		parts = append(parts, s)
	}
	return strings.Join(nonEmpty(parts), " ")
}

// isEmbeddedControl is the set of step 2E: widgets whose value stands for them
// inside another name.
func (t *AXTree) isEmbeddedControl(n onehtml.Node, role string) bool {
	switch role {
	case "textbox", "searchbox", "combobox", "listbox", "slider", "spinbutton", "progressbar", "meter", "scrollbar":
		return true
	}
	return false
}

func (c *nameCtx) embeddedValue(n onehtml.Node, role string) string {
	t := c.t
	switch role {
	case "textbox", "searchbox":
		if n.Is("input") {
			return t.inputValue(n)
		}
		if n.Is("textarea") {
			return collapse(t.textareaValue(n))
		}
		return collapse(c.plainContents(n))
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
				parts = append(parts, collapse(c.plainContents(d)))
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
func (c *nameCtx) plainContents(n onehtml.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Kind() == onehtml.TextNode && c.t.hid[d.Index()]&hDisplay == 0 {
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
				if !o.Has("disabled") && !(o.Parent().Is("optgroup") && o.Parent().Has("disabled")) {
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
				if id, ok := t.ids[f]; ok {
					target = t.doc.NodeAt(int(id))
				}
			} else {
				for d := range n.Descendants() {
					if isLabelable(d) {
						target = d
						break
					}
				}
			}
			if target.Valid() && isLabelable(target) {
				t.labelMap[int32(target.Index())] = append(t.labelMap[int32(target.Index())], int32(n.Index()))
			}
		}
	}
	return t.labelMap[idx]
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
	fig := img.Parent()
	if !fig.Is("figure") {
		return onehtml.Node{}
	}
	var fc onehtml.Node
	for c := range fig.Children() {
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
