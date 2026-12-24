package accessibility

import (
	"strconv"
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
	if t.nodes == nil {
		t.nodes = make([]axNode, 0, t.doc.Len()/2+16)
	}
	t.kidPool = make([]int32, 0, t.doc.Len()/2+16)
	t.nodes = append(t.nodes, axNode{dom: int32(root.Index()), kind: kDocument, role: "RootWebArea", parent: -1})
	t.byDOM[root.Index()] = 0
	t.grow([]nodeFrame{{0, t.kidsOf(root), 0}})
	// Depth in tree order.
	for i := range t.nodes {
		if p := t.nodes[i].parent; p >= 0 {
			t.nodes[i].depth = t.nodes[p].depth + 1
		}
	}
}

// A nodeKid is one child still to be made into a node: a DOM node, or the
// box a browser generates from layout (gen is 'm' for a marker, 'b' for
// before, 'a' for after).
type nodeKid struct {
	n   onehtml.Node
	gen byte
	box genBox
}

// A nodeFrame is the children of a tree node that are still to be made.
type nodeFrame struct {
	ax   int32
	kids []nodeKid
	i    int
}

// kidsOf lists what becomes of n's children: the generated boxes and the DOM
// children the names read.
func (t *AXTree) kidsOf(n onehtml.Node) []nodeKid {
	if n.Kind() == onehtml.DocumentNode {
		var out []nodeKid
		for c := range flatKids(n) {
			if c.IsElement() {
				out = append(out, nodeKid{n: c})
			}
		}
		return out
	}
	var out []nodeKid
	var after []nodeKid
	if t.facts != nil {
		for _, g := range t.facts.gen[int32(n.Index())] {
			if g.layout < 0 {
				continue
			}
			switch g.typ {
			case "marker":
				out = append([]nodeKid{{n: n, gen: 'm', box: g}}, out...)
			case "before":
				out = append(out, nodeKid{n: n, gen: 'b', box: g})
			case "after":
				after = append(after, nodeKid{n: n, gen: 'a', box: g})
			}
		}
	}
	for _, c := range t.childrenForName(n) {
		out = append(out, nodeKid{n: c})
	}
	return append(out, after...)
}

// grow makes the nodes of the frames' children and of everything below them,
// in tree order, without recursion.
func (t *AXTree) grow(stack []nodeFrame) {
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
			if noChildren(c) || t.cvRoot[int32(c.Index())] || t.svgLeaf(c) {
				continue
			}
			if !keep {
				// Left out: its children belong to the nearest ancestor with a node.
				stack = append(stack, nodeFrame{parent, t.kidsOf(c), 0})
				continue
			}
			if t.facts != nil && t.roles[c.Index()].role == "combobox" && c.Is("select") && t.facts.has(c.Index()) {
				id = t.link(id, axNode{dom: -1, kind: kGenerated, role: "MenuListPopup"})
			}
			kids := t.kidsOf(c)
			t.reserveKids(id, len(kids))
			stack = append(stack, nodeFrame{id, kids, 0})
		}
	}
}

// reserveKids gives node id room for n children out of a shared block, so a
// page of many small lists does not grow each child list one append at a
// time. A node that gets more children than reserved grows as usual.
func (t *AXTree) reserveKids(id int32, n int) {
	ax := &t.nodes[id]
	if n == 0 || cap(ax.kids) > 0 || cap(t.kidPool)-len(t.kidPool) < n {
		return
	}
	lo := len(t.kidPool)
	t.kidPool = t.kidPool[:lo+n]
	ax.kids = t.kidPool[lo : lo : lo+n]
}

func (t *AXTree) link(parent int32, n axNode) int32 {
	n.parent = parent
	id := int32(len(t.nodes))
	t.nodes = append(t.nodes, n)
	t.nodes[parent].kids = append(t.nodes[parent].kids, id)
	return id
}

func (t *AXTree) addElement(parent int32, n onehtml.Node) (int32, bool) {
	t.poll()
	ri := t.roles[n.Index()]
	ax := t.baseElement(n, ri)
	if t.facts != nil && (len(ax.reasons) == 0 || ax.reasons[0] == "uninteresting" && ri.role == "generic") {
		if ig, none := t.pruneGeneric(n, ri); none {
			return parent, false
		} else if ig {
			ax.reasons = []string{"uninteresting"}
		} else {
			ax.reasons = nil
		}
	}
	t.finishElement(&ax)
	id := t.link(parent, ax)
	t.byDOM[n.Index()] = id
	return id, true
}

// baseElement is the node of an element before the reasons are final: its
// role and why it might be ignored.
func (t *AXTree) baseElement(n onehtml.Node, ri roleInfo) axNode {
	ax := axNode{dom: int32(n.Index()), kind: kElement, role: computedRoleName(ri.role), chrome: ri.chrome}
	ax.reasons = t.ignoredReasons(n, ri)
	return ax
}

// finishElement settles whether the node is ignored from its reasons.
func (t *AXTree) finishElement(ax *axNode) {
	ax.ignored = len(ax.reasons) > 0
	if ax.ignored && ax.role == "" {
		ax.role = "none"
	}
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
	for c := range flatKids(n) {
		if c.IsElement() {
			// A wrapped control is the only element child allowed.
			if !t.labelable(c) {
				return false
			}
		}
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
	if ax, ok := t.textNode(parent, n); ok {
		id := t.link(parent, ax)
		t.byDOM[n.Index()] = id
	}
}

// textNode makes the node of a text, and reports false when Chrome keeps no
// node for it. parent is the tree node of the text's parent.
func (t *AXTree) textNode(parent int32, n onehtml.Node) (axNode, bool) {
	if t.hid[n.Index()]&hDisplay != 0 {
		return axNode{}, false
	}
	pn := t.doc.NodeAt(int(t.nodes[parent].dom))
	txt := t.transformed(n)
	ws := trimSpace(txt) == ""
	if ws && t.facts != nil {
		// Drawn white space between two inline elements keeps a static text.
		v := t.facts
		prev, next := prevOf(n), nextOf(n)
		if !(v.textBoxed(v.lay[n.Index()]) && prev.IsElement() && next.IsElement() &&
			v.style(prev.Index(), "display") == "inline" && v.style(next.Index(), "display") == "inline") {
			return axNode{}, false
		}
	} else if ws {
		// White space alone is kept, ignored, only between inline neighbours.
		if !pn.IsElement() || t.displayOf(pn) != "inline" {
			return axNode{}, false
		}
	}
	txt = collapseKeepEdges(txt)
	if !ws {
		txt = t.trimBlockEdges(n, txt)
		if txt == "" {
			return axNode{}, false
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
	return ax, true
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
				sib = prevOf(cur)
			} else {
				sib = nextOf(cur)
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
		p := parentOf(cur)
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
		if t.roles[host.Index()].role != "listitem" && host.Is("li") {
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
			// One text node per box of generated text: a counter and the
			// string after it are separate boxes.
			for _, li := range v.extra[g.snap] {
				if part := v.layoutText(li); part != "" {
					t.link(id, axNode{dom: -1, kind: kGenerated, role: "StaticText", name: part})
				}
			}
		}
	}
}

// addControlNodes adds what a browser draws inside a form control: the inner
// editor of a text field, its placeholder, and the label of a button input
// (profile: control-text-node, placeholder-leaf).
func (t *AXTree) addControlNodes(id int32, n onehtml.Node) {
	if n.Is("meter") && n.Namespace() == onehtml.HTML && t.nodes[id].role == "meter" {
		// The meter's bar and its value, drawn inside its shadow tree.
		outer := t.link(id, axNode{dom: -1, kind: kGenerated, role: "generic"})
		t.link(outer, axNode{dom: -1, kind: kGenerated, role: "generic"})
		return
	}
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
	if n.Is("input") && (typ == "date" || typ == "time" || typ == "month" || typ == "datetime-local" || typ == "week") && !t.roles[n.Index()].explicit {
		t.addDateFields(id, n, typ)
		return
	}
	if n.Is("input") && typ == "image" && role == "button" {
		// An image button draws its picture and the alternative text.
		alt := attrOr(n, "alt")
		t.link(id, axNode{dom: -1, kind: kGenerated, role: "image", name: alt})
		if alt != "" {
			static(id, alt, false)
		}
		return
	}
	if n.Is("input") && (role == "button" || typ == "submit" || typ == "button" || typ == "reset") {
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
		if typ == "number" {
			// Value sanitization: not a valid floating-point number gives "".
			if _, ok := parseFloat(value); !ok || value != trimSpace(value) {
				value = ""
			}
		}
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
	} else if value != "" {
		// A multi-line value is text runs with a line break node between.
		for i, line := range strings.Split(value, "\n") {
			if i > 0 {
				ax := axNode{dom: -1, kind: kGenerated, role: "LineBreak", name: "\n"}
				if editable {
					ax.props = []Property{pStr("editable", "plaintext")}
				}
				t.link(edID, ax)
			}
			if line != "" {
				static(edID, line, editable)
			}
		}
	}
}

// addDateFields adds the fields a browser draws inside a date, time or month
// input (en-US layout): an ignored container holding two generic boxes and the
// field spinbuttons separated by literal text, then the picker button.
// Chrome 156 shows exactly this shape for a captured page.
func (t *AXTree) addDateFields(id int32, n onehtml.Node, typ string) {
	value := attrOr(n, "value")
	num := func(s string) (int, bool) {
		if s == "" {
			return 0, false
		}
		v := 0
		for i := 0; i < len(s); i++ {
			if s[i] < '0' || s[i] > '9' || i > 6 {
				return 0, false
			}
			v = v*10 + int(s[i]-'0')
		}
		return v, true
	}
	yearBound := func(attr string, def int) int {
		if i := strings.IndexByte(attr, '-'); i > 0 {
			if y, ok := num(attr[:i]); ok {
				return y
			}
		}
		return def
	}
	two := func(v int) string {
		return string([]byte{byte('0' + v/10%10), byte('0' + v%10)})
	}
	months := [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	yMin := yearBound(attrOr(n, "min"), 1)
	yMax := yearBound(attrOr(n, "max"), 275760)
	parts := strings.Split(value, "-")
	var fields []field
	seps := []string{}
	button, lead := "", ""
	switch typ {
	case "date", "month":
		var y, m, d int
		ok := false
		if (typ == "date" && len(parts) == 3) || (typ == "month" && len(parts) == 2) {
			var o1, o2, o3 bool
			y, o1 = num(parts[0])
			m, o2 = num(parts[1])
			o3 = true
			if typ == "date" {
				d, o3 = num(parts[2])
			}
			ok = o1 && o2 && o3 && len(parts[1]) == 2 && m >= 1 && m <= 12
		}
		year := field{name: "Year", text: "yyyy", lo: yMin, hi: yMax}
		mon := field{name: "Month", text: "mm", lo: 1, hi: 12}
		if typ == "month" {
			mon.text = "--"
		}
		if ok {
			year.val, year.set, year.text = y, true, strconv.Itoa(y)
			mon.val, mon.set = m, true
			if typ == "month" {
				mon.text = months[m-1]
			} else {
				mon.text = two(m)
			}
		}
		if typ == "month" {
			fields = []field{mon, year}
			seps = []string{" "}
			button = "Show month picker"
			break
		}
		day := field{name: "Day", text: "dd", lo: 1, hi: 31}
		if ok {
			day.val, day.set, day.text = d, true, two(d)
		}
		fields = []field{mon, day, year}
		seps = []string{"/", "/"}
		button = "Show date picker"
	case "time":
		fields, seps = timeFields(value, two, num)
		button = "Show time picker"
	case "datetime-local":
		datePart, timePart := value, ""
		if i := strings.IndexAny(value, "T "); i >= 0 {
			datePart, timePart = value[:i], value[i+1:]
		}
		dp := strings.Split(datePart, "-")
		mon := field{name: "Month", text: "mm", lo: 1, hi: 12}
		day := field{name: "Day", text: "dd", lo: 1, hi: 31}
		year := field{name: "Year", text: "yyyy", lo: yMin, hi: yMax}
		if len(dp) == 3 && len(dp[1]) == 2 && len(dp[2]) == 2 {
			y, o1 := num(dp[0])
			m, o2 := num(dp[1])
			d, o3 := num(dp[2])
			if o1 && o2 && o3 && m >= 1 && m <= 12 && d >= 1 && d <= 31 {
				year.val, year.set, year.text = y, true, strconv.Itoa(y)
				mon.val, mon.set, mon.text = m, true, two(m)
				day.val, day.set, day.text = d, true, two(d)
			}
		}
		tf, _ := timeFields(timePart, two, num)
		fields = []field{mon, day, year}
		fields = append(fields, tf...)
		seps = []string{"/", "/", ", ", ":", "\u202f"}
		button = "Show date and time picker"
	case "week":
		wk := field{name: "Week", text: "--", lo: 1, hi: 53}
		year := field{name: "Year", text: "----", lo: yMin, hi: yMax}
		if len(parts) == 2 && len(parts[1]) == 3 && parts[1][0] == 'W' {
			y, o1 := num(parts[0])
			w, o2 := num(parts[1][1:])
			if o1 && o2 && w >= 1 && w <= 53 {
				year.val, year.set, year.text = y, true, strconv.Itoa(y)
				wk.val, wk.set, wk.text = w, true, two(w)
			}
		}
		fields = []field{wk, year}
		seps = []string{", "}
		lead = "Week "
		button = "Show week picker"
	}
	cont := t.link(id, axNode{dom: -1, kind: kGenerated, role: "none", ignored: true, reasons: []string{"uninteresting"}})
	outer := t.link(cont, axNode{dom: -1, kind: kGenerated, role: "generic"})
	inner := t.link(outer, axNode{dom: -1, kind: kGenerated, role: "generic"})
	if lead != "" {
		t.link(inner, axNode{dom: -1, kind: kGenerated, role: "StaticText", name: lead})
	}
	for i, f := range fields {
		ax := axNode{dom: -1, kind: kGenerated, role: "spinbutton", name: f.name}
		ax.props = []Property{pInt("valuemin", f.lo), pInt("valuemax", f.hi)}
		if f.set {
			ax.value, ax.hasVal = strconv.Itoa(f.val), true
		}
		sb := t.link(inner, ax)
		t.link(sb, axNode{dom: -1, kind: kGenerated, role: "StaticText", name: f.text})
		if i < len(seps) {
			t.link(inner, axNode{dom: -1, kind: kGenerated, role: "StaticText", name: seps[i]})
		}
	}
	if !n.Has("readonly") {
		t.link(id, axNode{dom: -1, kind: kGenerated, role: "button", name: button})
	}
}

// svgLeaf reports an svg root exposed as an image: its content is drawing,
// never separate nodes.
func (t *AXTree) svgLeaf(n onehtml.Node) bool {
	return n.Namespace() == onehtml.SVG && n.Name() == "svg" && t.roles[n.Index()].chrome == "image"
}

// field is one editable part of a date or time input.
type field struct {
	name, text  string
	val, lo, hi int
	set         bool
}

// timeFields gives the hours, minutes and AM/PM fields for a time value
// ("HH:MM", seconds ignored) and their separators.
func timeFields(value string, two func(int) string, num func(string) (int, bool)) ([]field, []string) {
	hh := field{name: "Hours", text: "--", lo: 1, hi: 12}
	mm := field{name: "Minutes", text: "--", lo: 0, hi: 59}
	ap := field{name: "AM/PM", text: "--", lo: 1, hi: 2}
	if len(value) >= 5 && value[2] == ':' {
		h, o1 := num(value[:2])
		m, o2 := num(value[3:5])
		if o1 && o2 && h < 24 && m < 60 {
			h12 := h % 12
			if h12 == 0 {
				h12 = 12
			}
			hh.val, hh.set, hh.text = h12, true, two(h12)
			mm.val, mm.set, mm.text = m, true, two(m)
			ap.val, ap.set, ap.text = 1, true, "AM"
			if h >= 12 {
				ap.val, ap.text = 2, "PM"
			}
		}
	}
	return []field{hh, mm, ap}, []string{":", "\u202f"}
}
