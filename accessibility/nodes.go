package accessibility

import (
	"strings"

	"recursiveai.org/go/onehtml"
)

// noChildren lists the elements whose content is not a child of their node:
// the text is the control's value or a label (profile: text-control-leaves).
func noChildren(n onehtml.Node) bool {
	switch n.Namespace() {
	case onehtml.HTML:
		switch n.Name() {
		case "textarea", "option", "input", "img", "br", "hr", "iframe", "script", "style", "audio", "video", "canvas", "object", "embed", "meter", "progress":
			return true
		}
	case onehtml.SVG:
		switch n.Name() {
		case "title", "desc", "metadata", "style", "script":
			return true
		}
	}
	return false
}

// passNodes creates the nodes: the document, every rendered element, and the
// text nodes Chrome keeps, linked in tree order with aria-owns applied.
func (t *AXTree) passNodes() {
	t.byDOM = make([]int32, t.doc.Len())
	for i := range t.byDOM {
		t.byDOM[i] = -1
	}
	root := t.doc.Root()
	t.nodes = append(t.nodes, axNode{dom: int32(root.Index()), kind: kDocument, role: "RootWebArea", parent: -1})
	t.byDOM[root.Index()] = 0

	type kid struct {
		n   onehtml.Node
		gen byte // 0 for a DOM node; 'm' marker, 'b' before, 'a' after
		box genBox
	}
	type frame struct {
		ax   int32
		kids []kid
		i    int
	}
	kidsOf := func(n onehtml.Node) []kid {
		if n.Kind() == onehtml.DocumentNode {
			var out []kid
			for c := range n.Children() {
				if c.IsElement() {
					out = append(out, kid{n: c})
				}
			}
			return out
		}
		var out []kid
		var after []kid
		if t.facts != nil {
			for _, g := range t.facts.gen[int32(n.Index())] {
				if g.layout < 0 {
					continue
				}
				switch g.typ {
				case "marker":
					out = append([]kid{{n: n, gen: 'm', box: g}}, out...)
				case "before":
					out = append(out, kid{n: n, gen: 'b', box: g})
				case "after":
					after = append(after, kid{n: n, gen: 'a', box: g})
				}
			}
		}
		for _, c := range t.childrenForName(n) {
			out = append(out, kid{n: c})
		}
		return append(out, after...)
	}
	stack := []frame{{0, kidsOf(root), 0}}
	for len(stack) > 0 {
		f := &stack[len(stack)-1]
		if f.i >= len(f.kids) {
			stack = stack[:len(stack)-1]
			continue
		}
		k := f.kids[f.i]
		f.i++
		parent := f.ax
		if k.gen != 0 {
			t.addGenerated(parent, k.n, k.gen, k.box)
			continue
		}
		c := k.n
		switch c.Kind() {
		case onehtml.TextNode:
			t.addText(parent, c)
		case onehtml.ElementNode:
			if t.hid[c.Index()]&hDisplay != 0 {
				continue
			}
			id, keep := t.addElement(parent, c)
			if keep && t.facts != nil && !t.nodes[id].ignored {
				t.addControlNodes(id, c)
			}
			if noChildren(c) || t.cvRoot[int32(c.Index())] {
				continue
			}
			if !keep {
				// Left out: its children belong to the nearest ancestor with a node.
				stack = append(stack, frame{parent, kidsOf(c), 0})
				continue
			}
			if t.facts != nil && t.roles[c.Index()].role == "combobox" && c.Is("select") && t.facts.has(c.Index()) {
				id = t.link(id, axNode{dom: -1, kind: kGenerated, role: "MenuListPopup"})
			}
			stack = append(stack, frame{id, kidsOf(c), 0})
		}
	}
	// Depth in tree order.
	for i := range t.nodes {
		if p := t.nodes[i].parent; p >= 0 {
			t.nodes[i].depth = t.nodes[p].depth + 1
		}
	}
}

func (t *AXTree) link(parent int32, n axNode) int32 {
	n.parent = parent
	id := int32(len(t.nodes))
	t.nodes = append(t.nodes, n)
	t.nodes[parent].kids = append(t.nodes[parent].kids, id)
	return id
}

func (t *AXTree) addElement(parent int32, n onehtml.Node) (int32, bool) {
	ri := t.roles[n.Index()]
	ax := axNode{dom: int32(n.Index()), kind: kElement, role: computedRoleName(ri.role), chrome: ri.chrome}
	ax.reasons = t.ignoredReasons(n, ri)
	if t.facts != nil && (len(ax.reasons) == 0 || ax.reasons[0] == "uninteresting" && ri.role == "generic") {
		if ig, none := t.pruneGeneric(n, ri); none {
			return parent, false
		} else if ig {
			ax.reasons = []string{"uninteresting"}
		} else {
			ax.reasons = nil
		}
	}
	ax.ignored = len(ax.reasons) > 0
	if ax.ignored && ax.role == "" {
		ax.role = "none"
	}
	id := t.link(parent, ax)
	t.byDOM[n.Index()] = id
	return id, true
}

// ignoredReasons gives why an element's node is ignored, in Chrome's order of
// precedence; empty means exposed.
func (t *AXTree) ignoredReasons(n onehtml.Node, ri roleInfo) []string {
	var r []string
	b := t.hid[n.Index()]
	if n.Is("wbr") {
		r = append(r, "notRendered")
	}
	if b&hAria != 0 {
		if v, ok := n.Get("aria-hidden"); ok && asciiLower(trimSpace(v)) == "true" {
			r = append(r, "ariaHiddenElement")
		} else {
			r = append(r, "ariaHiddenSubtree")
		}
	}
	if b&hInert != 0 {
		if n.Has("inert") {
			r = append(r, "inertElement")
		} else {
			r = append(r, "inertSubtree")
		}
	}
	if b&hVis != 0 {
		r = append(r, "notVisible")
	}
	if n.Is("img") && ri.role == "none" {
		if _, ok := n.Get("alt"); ok {
			r = append(r, "emptyAlt")
		}
	}
	if t.isLabelForCheck(n) {
		r = append(r, "labelFor")
	}
	if ri.role == "none" && len(r) == 0 {
		r = append(r, "presentationalRole")
	}
	if len(r) == 0 && t.uninteresting(n, ri) {
		r = append(r, "uninteresting")
	}
	return r
}

func (t *AXTree) uninteresting(n onehtml.Node, ri roleInfo) bool {
	if n.Namespace() == onehtml.HTML {
		switch n.Name() {
		case "html", "body", "b", "i", "tbody":
			if !ri.explicit && ri.role != "none" {
				return true
			}
		}
	}
	if ri.role == "" && ri.chrome == "" {
		return true
	}
	if ri.role == "svgskip" {
		return true
	}
	// Without layout facts, a generic box that display:contents removes
	// leaves only its children.
	if ri.role == "generic" && t.facts == nil && t.styles != nil {
		if cs := t.cstyle(n); cs != nil && cs.Get("display") == "contents" {
			return true
		}
	}
	return false
}

// isLabelForCheck: a label that holds only text and labels a checkbox or radio
// button is ignored with the reason labelFor (profile: label-for).
func (t *AXTree) isLabelForCheck(n onehtml.Node) bool {
	if !n.Is("label") {
		return false
	}
	for c := range n.Children() {
		if c.IsElement() {
			// A wrapped control is the only element child allowed.
			if !isLabelable(c) {
				return false
			}
		}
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
	if !target.Valid() || !target.Is("input") {
		return false
	}
	switch asciiLower(trimSpace(attrOr(target, "type"))) {
	case "checkbox", "radio":
		return true
	}
	return false
}

func (t *AXTree) addText(parent int32, n onehtml.Node) {
	if t.hid[n.Index()]&hDisplay != 0 {
		return
	}
	pn := t.doc.NodeAt(int(t.nodes[parent].dom))
	txt := t.transformed(n)
	ws := trimSpace(txt) == ""
	if ws && t.facts != nil {
		// Drawn white space between two inline elements keeps a static text.
		v := t.facts
		prev, next := n.PrevSibling(), n.NextSibling()
		if !(v.textBoxed(v.lay[n.Index()]) && prev.IsElement() && next.IsElement() &&
			v.style(prev.Index(), "display") == "inline" && v.style(next.Index(), "display") == "inline") {
			return
		}
	} else if ws {
		// White space alone is kept, ignored, only between inline neighbours.
		if !pn.IsElement() || t.displayOf(pn) != "inline" {
			return
		}
	}
	txt = collapseKeepEdges(txt)
	if !ws {
		txt = t.trimBlockEdges(n, txt)
		if txt == "" {
			return
		}
	} else {
		txt = " "
	}
	ax := axNode{dom: int32(n.Index()), kind: kText, role: "StaticText", name: txt}
	b := t.hid[n.Index()]
	switch {
	case b&hAria != 0:
		ax.reasons = []string{"ariaHiddenSubtree"}
	case b&hInert != 0:
		ax.reasons = []string{"inertSubtree"}
	case b&hVis != 0:
		ax.reasons = []string{"notVisible"}
	case pn.IsElement() && t.isLabelForCheck(pn):
		ax.reasons = []string{"presentationalRole"}
	case ws && t.facts == nil:
		ax.reasons = []string{"uninteresting"}
	}
	ax.ignored = len(ax.reasons) > 0
	id := t.link(parent, ax)
	t.byDOM[n.Index()] = id
}

// collapseKeepEdges collapses runs of white space to one space but keeps a
// leading or trailing space.
func collapseKeepEdges(s string) string {
	c := collapse(s)
	if c == "" {
		return ""
	}
	if len(s) > 0 && isSpace(s[0]) {
		c = " " + c
	}
	if len(s) > 0 && isSpace(s[len(s)-1]) {
		c += " "
	}
	return c
}

// trimBlockEdges removes the leading white space of a text at the start of a
// line or block and the trailing white space at the end of one.
func (t *AXTree) trimBlockEdges(n onehtml.Node, s string) string {
	if len(s) > 0 && s[0] == ' ' && t.atBlockEdge(n, true) {
		s = s[1:]
	}
	if len(s) > 0 && s[len(s)-1] == ' ' && t.atBlockEdge(n, false) {
		s = s[:len(s)-1]
	}
	return s
}

// atBlockEdge reports whether no inline content precedes (or follows) the
// text within its block.
func (t *AXTree) atBlockEdge(n onehtml.Node, start bool) bool {
	cur := n
	for {
		var sib onehtml.Node
		for {
			if start {
				sib = cur.PrevSibling()
			} else {
				sib = cur.NextSibling()
			}
			if !sib.Valid() {
				break
			}
			switch sib.Kind() {
			case onehtml.TextNode:
				if trimSpace(sib.Data()) != "" {
					return false
				}
			case onehtml.ElementNode:
				if t.hid[sib.Index()]&hDisplay != 0 {
					break
				}
				if sib.Is("br") || t.isBlockForName(sib) {
					return true
				}
				return false
			}
			cur = sib
		}
		p := cur.Parent()
		if !p.IsElement() || t.displayOf(p) != "inline" {
			return true
		}
		cur = p
	}
}

func formatNum(f float64) string {
	return fmtFloat(f)
}

// addGenerated adds the nodes a browser makes from layout: list markers and
// the boxes of ::before and ::after.
func (t *AXTree) addGenerated(parent int32, host onehtml.Node, kind byte, g genBox) {
	v := t.facts
	switch kind {
	case 'm':
		if host.Is("summary") || t.hid[host.Index()]&hVis != 0 {
			return
		}
		txt := v.pseudoText(g.snap)
		if txt == "" {
			return
		}
		if t.roles[host.Index()].role != "listitem" {
			t.link(parent, axNode{dom: -1, kind: kGenerated, role: "StaticText", name: txt})
			return
		}
		id := t.link(parent, axNode{dom: -1, kind: kGenerated, role: "ListMarker", name: txt})
		t.link(id, axNode{dom: -1, kind: kGenerated, role: "none", ignored: true, reasons: []string{"presentationalRole"}})
	case 'b', 'a':
		disp := v.layStyle(g.layout, "display")
		txt := v.pseudoText(g.snap)
		if txt == "" {
			hostInline := isInlineLevel(v.style(host.Index(), "display"))
			switch {
			case disp == "inline-block":
			case !isInlineLevel(disp) && disp != "contents" && disp != "none" && hostInline:
			default:
				return
			}
		}
		ax := axNode{dom: -1, kind: kGenerated, role: "generic"}
		if disp == "inline" || disp == "contents" {
			ax.ignored, ax.reasons = true, []string{"uninteresting"}
		}
		id := t.link(parent, ax)
		if txt != "" {
			t.link(id, axNode{dom: -1, kind: kGenerated, role: "StaticText", name: txt})
		}
	}
}

// addControlNodes adds what a browser draws inside a form control: the inner
// editor of a text field, its placeholder, and the label of a button input
// (profile: control-text-node, placeholder-leaf).
func (t *AXTree) addControlNodes(id int32, n onehtml.Node) {
	if !n.Is("input") && !n.Is("textarea") {
		return
	}
	role := t.nodes[id].role
	typ := ""
	if n.Is("input") {
		typ = asciiLower(trimSpace(attrOr(n, "type")))
	}
	static := func(parent int32, s string, editable bool) {
		ax := axNode{dom: -1, kind: kGenerated, role: "StaticText", name: s}
		if editable {
			ax.props = []Property{pStr("editable", "plaintext")}
		}
		t.link(parent, ax)
	}
	if role == "button" && n.Is("input") {
		switch typ {
		case "submit", "button", "reset":
			s := attrOr(n, "value")
			if s == "" {
				switch typ {
				case "submit":
					s = "Submit"
				case "reset":
					s = "Reset"
				}
			}
			if s != "" {
				static(id, s, false)
			}
		}
		return
	}
	switch role {
	case "textbox", "searchbox", "spinbutton", "combobox":
	default:
		return
	}
	if n.Is("input") && !t.isNativeTextField(n, typ) && role != "combobox" {
		return
	}
	value := ""
	if n.Is("textarea") {
		value = strings.ReplaceAll(t.textareaValue(n), "\r", "")
	} else {
		value = t.inputValue(n)
	}
	editable := !t.isDisabledNative(n) && !n.Has("readonly")
	if trimSpace(attrOr(n, "placeholder")) != "" {
		t.link(id, axNode{dom: -1, kind: kGenerated, role: "none", ignored: true})
	}
	parent := id
	if typ == "search" || typ == "number" || role == "combobox" {
		parent = t.link(id, axNode{dom: -1, kind: kGenerated, role: "none", ignored: true})
	}
	ed := axNode{dom: -1, kind: kGenerated, role: "generic"}
	if editable {
		ed.props = []Property{pStr("editable", "plaintext")}
	}
	edID := t.link(parent, ed)
	if value != "" && !strings.Contains(value, "\n") {
		static(edID, value, editable)
	}
}
