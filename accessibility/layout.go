package accessibility

import (
	"strings"

	"recursiveai.org/go/onehtml"
)

// Choices that depend on layout (profile: layout-*), applied only when the
// caller supplies rendered facts.

// layoutExempt lists the elements that have no box of their own although
// their style renders them.
func layoutExempt(n onehtml.Node) bool {
	if n.Namespace() != onehtml.HTML {
		return true
	}
	switch n.Name() {
	case "option", "optgroup", "area", "map", "slot", "html", "body":
		return true
	}
	return false
}

// noBox reports whether an element that the cascade renders has no box.
func (t *AXTree) noBox(n onehtml.Node) bool {
	if t.facts == nil || layoutExempt(n) {
		return false
	}
	if cs := t.cstyle(n); cs != nil && cs.Get("display") == "contents" {
		return false
	}
	return !t.facts.has(n.Index())
}

func isInlineLevel(d string) bool { return strings.HasPrefix(d, "inline") }

// boxKinds classifies the boxes inside an element: inline content (text,
// inline boxes, floats and out-of-flow boxes) and in-flow block-level boxes.
func (t *AXTree) boxKinds(n onehtml.Node) (inline, block bool) {
	v := t.facts
	s := v.snap[n.Index()]
	if s < 0 {
		return false, false
	}
	nt := v.f.doc.Nodes.NodeType
	for _, c := range v.kids[s] {
		li := v.layOf[c]
		if p := v.pseud[c]; p != "" {
			if p == "marker" || li < 0 {
				continue
			}
			d := v.layStyle(li, "display")
			if isInlineLevel(d) {
				if v.pseudoHasText(c) {
					inline = true
				}
			} else if d != "none" {
				block = true
			}
			continue
		}
		switch nt[c] {
		case 3:
			if v.textBoxed(li) {
				inline = true
			}
		case 1:
			if li < 0 {
				continue
			}
			if pos := v.layStyle(li, "position"); pos == "absolute" || pos == "fixed" {
				inline = true
				continue
			}
			if f := v.layStyle(li, "float"); f != "" && f != "none" {
				inline = true
				continue
			}
			if d := v.layStyle(li, "display"); isInlineLevel(d) {
				inline = true
			} else if d != "none" && d != "contents" {
				block = true
			}
		}
	}
	return
}

// pseudoHasText reports whether a generated box drew text.
func (v *factsView) pseudoHasText(s int32) bool {
	for _, li := range v.extra[s] {
		if v.textBoxed(li) {
			return true
		}
	}
	return false
}

func (v *factsView) pseudoText(s int32) string {
	var b strings.Builder
	for _, li := range v.extra[s] {
		b.WriteString(v.layoutText(li))
	}
	return b.String()
}

// scrolls: overflow auto or scroll with more content than room.
func (t *AXTree) scrolls(n onehtml.Node) bool {
	v := t.facts
	li := v.lay[n.Index()]
	if li < 0 {
		return false
	}
	scrollable := func(s string) bool { return s == "auto" || s == "scroll" }
	if !scrollable(v.layStyle(li, "overflow-x")) && !scrollable(v.layStyle(li, "overflow-y")) && !scrollable(v.layStyle(li, "overflow")) {
		return false
	}
	l := &v.f.doc.Layout
	if int(li) >= len(l.ScrollRects) || int(li) >= len(l.ClientRects) {
		return false
	}
	sr, cr := l.ScrollRects[li], l.ClientRects[li]
	if len(sr) < 4 || len(cr) < 4 {
		return false
	}
	return sr[2] > cr[2] || sr[3] > cr[3]
}

func keepsByAttribute(n onehtml.Node) bool {
	for a := range n.Attrs() {
		name := asciiLower(a.Name())
		switch {
		case name == "id", name == "title", name == "tabindex", name == "role", name == "contenteditable", strings.HasPrefix(name, "aria-"):
			return true
		}
	}
	return false
}

// pruneGeneric decides what a browser does with a generic container once
// layout is known: keep it, ignore it (still a node), or leave it out
// entirely (profile: layout-generic-pruning).
func (t *AXTree) pruneGeneric(n onehtml.Node, ri roleInfo) (ignore, noNode bool) {
	v := t.facts
	if v == nil || n.Namespace() != onehtml.HTML {
		return false, false
	}
	isP := ri.role == "paragraph" && !ri.explicit
	if !isP && !(ri.role == "generic" && !ri.explicit && ri.chrome == "") {
		return false, false
	}
	idx := n.Index()
	name := n.Name()
	disp := v.style(idx, "display")
	if name == "html" || name == "body" {
		return true, false
	}
	inline, block := t.boxKinds(n)
	hasGen := len(v.gen[int32(idx)]) > 0
	if hasGen {
		hasGen = false
		for _, g := range v.gen[int32(idx)] {
			if g.typ != "marker" && g.layout >= 0 {
				hasGen = true
			}
		}
	}
	keep := false
	switch {
	case isP:
		keep = inline || keepsByAttribute(n)
	case name == "section" || name == "header" || name == "footer" || name == "aside":
		keep = true
	case keepsByAttribute(n):
		keep = true
	case name != "span" && v.style(idx, "position") != "" && v.style(idx, "position") != "static":
		keep = true
	case t.scrolls(n):
		keep = true
	case disp == "table-cell" && ri.origin == RoleInheritedPresentational:
		// A cell of a presentational table keeps a generic node.
		keep = true
	case disp == "inline-block" || disp == "inline-flex" || disp == "inline-grid" || disp == "inline-grid-lanes" || disp == "inline-table":
		keep = true
	case name != "span" && (disp == "block" || disp == "flow-root" || disp == "list-item") && inline && !block:
		keep = true
	}
	if keep {
		return false, false
	}
	// A display:contents element has no box (so no captured style) but stays
	// in the tree, ignored.
	if cs := t.cstyle(n); cs != nil && cs.Get("display") == "contents" {
		return true, false
	}
	if (disp == "inline" || disp == "") && !hasGen {
		return true, true
	}
	return true, false
}

// --- layout tables ---

// applyLayoutTables gives layout tables, their rows and cells the internal
// roles Chrome uses (profile: layout-table).
func (t *AXTree) applyLayoutTables() {
	v := t.facts
	if v == nil {
		return
	}
	root := t.doc.Root()
	for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
		if !n.IsElement() {
			continue
		}
		idx := n.Index()
		ri := &t.roles[idx]
		switch {
		case n.Is("table") && !ri.explicit && ri.role == "table":
			if !t.isDataTable(n) {
				ri.chrome = "LayoutTable"
			}
		case n.Namespace() == onehtml.HTML && ri.role == "generic" && !ri.explicit && ri.origin != RoleInheritedPresentational:
			switch v.style(idx, "display") {
			case "table", "inline-table":
				ri.chrome = "LayoutTable"
			case "table-row":
				ri.chrome = "LayoutTableRow"
			case "table-cell":
				ri.chrome = "LayoutTableCell"
			}
		}
	}
	// Rows and cells of layout tables.
	for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
		if !n.IsElement() || n.Namespace() != onehtml.HTML {
			continue
		}
		ri := &t.roles[n.Index()]
		if ri.explicit {
			continue
		}
		switch n.Name() {
		case "tr", "td", "th":
			tab := nearestTable(n)
			if tab.Valid() && t.roles[tab.Index()].chrome == "LayoutTable" {
				if n.Is("tr") {
					ri.chrome = "LayoutTableRow"
				} else {
					ri.chrome = "LayoutTableCell"
				}
			}
		}
	}
}

func nearestTable(n onehtml.Node) onehtml.Node {
	for p := parentOf(n); p.IsElement(); p = parentOf(p) {
		if p.Is("table") {
			return p
		}
	}
	return onehtml.Node{}
}

// isDataTable follows the evidence Chrome weighs: structure attributes, header
// cells, borders and the number of rows.
func (t *AXTree) isDataTable(tab onehtml.Node) bool {
	if tab.Has("summary") {
		return true
	}
	for a := range tab.Attrs() {
		if strings.HasPrefix(asciiLower(a.Name()), "aria-") {
			return true
		}
	}
	cells, rows := 0, 0
	hasTH, hasThead, hasCaption, hasScope := false, false, false, false
	var firstCell onehtml.Node
	visited := 0
	for n := nextNode(tab, tab, false); n.Valid(); {
		visited++
		if visited > 20000 {
			break
		}
		skip := false
		if n.IsElement() && n.Namespace() == onehtml.HTML {
			switch n.Name() {
			case "table":
				skip = true // a nested table's parts belong to it
			case "caption":
				hasCaption = true
			case "thead":
				hasThead = true
			case "tr":
				rows++
			case "td", "th":
				cells++
				if !firstCell.Valid() {
					firstCell = n
				}
				if n.Is("th") {
					hasTH = true
				}
				if n.Has("scope") {
					hasScope = true
				}
			}
		}
		n = nextNode(n, tab, skip)
	}
	if hasCaption || hasScope {
		return true
	}
	if cells > 1 {
		if hasTH || hasThead {
			return true
		}
		if t.visibleBorder(tab) || (firstCell.Valid() && t.visibleBorder(firstCell)) {
			return true
		}
	}
	return rows >= 20
}

func (t *AXTree) visibleBorder(n onehtml.Node) bool {
	v := t.facts
	for _, side := range []string{"top", "right", "bottom", "left"} {
		st := v.style(n.Index(), "border-"+side+"-style")
		w := v.style(n.Index(), "border-"+side+"-width")
		if st != "" && st != "none" && st != "hidden" && w != "" && w != "0px" {
			return true
		}
	}
	return false
}
