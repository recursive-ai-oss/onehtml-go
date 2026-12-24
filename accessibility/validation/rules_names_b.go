package validation

import (
	"math"
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// Rules for roles that need names, labels, redundant text, tables and the
// roles ARIA in HTML allows.

func init() {
	const nameHelp = "Give the element an accessible name: text content, aria-label or aria-labelledby."
	for _, r := range []struct{ id, role string }{
		{"aria-meter-name", "meter"}, {"aria-progressbar-name", "progressbar"}, {"aria-tab-name", "tab"},
		{"aria-tooltip-name", "tooltip"}, {"aria-treeitem-name", "treeitem"},
	} {
		role := r.role
		registerNamed(spec{id: r.id, axe: true, desc: "An element with the " + role + " role has an accessible name.", help: nameHelp, noFix: "a name is content"},
			func(n onehtml.Node, got string) bool { return explicitRole(n) == role && got == role })
	}
	register(spec{id: "aria-roledescription", axe: true, desc: "aria-roledescription is used only on elements that have a role.",
		help: "Give the element a role, or remove aria-roledescription.", noFix: "the right role depends on what the element is"}, ruleRoleDescription)
	register(spec{id: "target-size", axe: true, needs: NeedsFacts, desc: "Pointer targets are at least 24 by 24 CSS pixels, or have space around them.",
		help: "Make the target larger, or add space around it.", noFix: "the size is a design choice"}, ruleTargetSize)
	register(spec{id: "aria-text", axe: true, desc: "An element with the text role has no focusable descendants.",
		help: "Remove the focusable content, or the text role.", noFix: "the right change depends on what the author meant"}, ruleAriaText)
	register(spec{id: "aria-braille-equivalent", axe: true, needs: NeedsPerson, desc: "Braille attributes have the label or description they stand in for.",
		help: "Give the element a name for aria-braillelabel and an aria-roledescription for aria-brailleroledescription.", noFix: "the text is content"}, ruleBraille)
	register(spec{id: "aria-allowed-role", axe: true, desc: "The role attribute holds a role ARIA in HTML allows on the element.",
		help: "Use a role the element allows, or a different element.", noFix: "a different role changes what the element means"}, ruleAllowedRole)
	register(spec{id: "label-title-only", axe: true, desc: "A form field is not named by its title or description alone.",
		help: "Give the field a visible label.", noFix: "a label is content"}, ruleLabelTitleOnly)
	register(spec{id: "form-field-multiple-labels", axe: true, needs: NeedsPerson, desc: "A form field has at most one label element.",
		help: "Use one label element for the field.", noFix: "which text to keep is content"}, ruleMultipleLabels)
	register(spec{id: "image-redundant-alt", axe: true, desc: "Alternative text does not repeat the text next to the image.",
		help: "Give the image an empty alt, or reword it.", noFix: "which wording to keep depends on what the image shows"}, ruleRedundantAlt)
	register(spec{id: "scope-attr-valid", axe: true, desc: "The scope attribute is used on th elements with a valid value.",
		help: "Use scope only on th, with row, col, rowgroup or colgroup.", fixText: "remove an invalid scope value from a th"}, ruleScopeValid)
	register(spec{id: "table-duplicate-name", axe: true, desc: "A table's summary does not repeat its caption.",
		help: "Remove the summary or reword it.", noFix: "either could be the one to reword"}, ruleTableDuplicateName)
	register(spec{id: "table-fake-caption", axe: true, desc: "A table uses a caption element for its caption.",
		help: "Move the text of the first cell into a caption element.", noFix: "whether the cell is a title is a judgement"}, ruleTableFakeCaption)
	register(spec{id: "td-has-header", axe: true, desc: "Data cells of a large table have headers.",
		help: "Mark the headers of the table with th elements.", noFix: "which cells head the data is content"}, ruleTDHasHeader)
	register(spec{id: "empty-table-header", axe: true, desc: "Table headers have text.",
		help: "Give the header text, or use a data cell.", noFix: "header text is content"}, ruleEmptyTableHeader)
}

func ruleAriaText(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if firstRoleToken(n) != "text" || !p.Exposed(n) {
			continue
		}
		bad := false
		for d := range n.Descendants() {
			if d.IsElement() && p.Focusable(d) {
				bad = true
				break
			}
		}
		if bad {
			r.Failed(n, "The element with the text role has a focusable descendant.")
		} else {
			r.Passed(n, "The element with the text role has no focusable descendants.")
		}
	}
}

func ruleBraille(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		bl, hasBL := n.Get("aria-braillelabel")
		_, hasBR := n.Get("aria-brailleroledescription")
		if (!hasBL && !hasBR) || !p.Exposed(n) {
			continue
		}
		problem := ""
		if hasBL && nonBlank(bl) && trim(p.Tree().Name(n)) == "" {
			problem = "aria-braillelabel"
		}
		if hasBR && !nonBlank(attrOr(n, "aria-roledescription")) {
			problem = "aria-brailleroledescription"
		}
		if problem != "" {
			r.CantTell(n, "The braille attribute has nothing to stand in for.")
		} else {
			r.Passed(n, "The braille attributes have the text they stand in for.")
		}
	}
}

// ---- aria-allowed-role -----------------------------------------------------

func inputRowKey(n onehtml.Node) string {
	t := inputType(n)
	_, list := n.Get("list")
	switch t {
	case "text":
		if list {
			return "input type=text, search, tel, url, email, or with a missing or invalid type, with a list attribute"
		}
		return "input type=text or with a missing or invalid type, with no list attribute"
	case "search", "tel", "url", "email":
		if list {
			return "input type=text, search, tel, url, email, or with a missing or invalid type, with a list attribute"
		}
		if t == "search" || t == "tel" {
			return "input type=" + t + ", with no list attribute"
		}
		return "input type=" + t + " with no list attribute"
	}
	return "input type=" + t
}

func rowKey(p *Page, n onehtml.Node) string {
	switch name := n.Name(); name {
	case "a", "area":
		if n.Has("href") {
			return name + " with href"
		}
		return name + " without href"
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return "h1 to h6"
	case "input":
		return inputRowKey(n)
	case "img":
		if alt, ok := n.Get("alt"); ok && alt == "" || trim(p.Tree().Name(n)) == "" {
			return "img with empty alt and no accessible name"
		}
		return "img"
	default:
		if strings.Contains(name, "-") {
			return ""
		}
		return name
	}
}

// allowedRolesOf returns the roles ARIA in HTML allows on the element, any
// being every role. ok is false for an element with no row in the table.
func allowedRolesOf(p *Page, n onehtml.Node) (roles []string, any, ok bool) {
	key := rowKey(p, n)
	a, found := allowedRoles[key]
	if !found || key == "" {
		return nil, false, false
	}
	roles = fields(a.roles)
	if !a.context {
		return roles, a.any, true
	}
	par := n.Parent()
	switch n.Name() {
	case "li":
		switch {
		case par.Is("ul") || par.Is("ol") || par.Is("menu"):
			if pr := explicitRole(par); pr == "" || pr == "list" {
				return []string{"listitem"}, false, true
			}
			return nil, true, true
		}
		// Outside a list an li may take the roles of list contents.
		return fields("listitem menuitem menuitemcheckbox menuitemradio option none presentation radio separator tab treeitem"), false, true
	case "div":
		if par.Is("dl") {
			return []string{"none", "presentation"}, false, true
		}
		return nil, true, true
	case "figure":
		for c := range n.Children() {
			if c.Is("figcaption") {
				return []string{"figure", "doc-example"}, false, true
			}
		}
		return nil, true, true
	case "td", "th", "tr":
		for a := range n.Ancestors() {
			if a.Is("table") {
				switch roleOf(a) {
				case "table", "grid", "treegrid":
					switch n.Name() {
					case "td":
						return []string{"cell", "gridcell"}, false, true
					case "th":
						return []string{"columnheader", "rowheader", "cell", "gridcell"}, false, true
					}
					return []string{"row"}, false, true
				}
				break
			}
		}
		return nil, true, true
	case "label":
		if c := labelControl(p, n); c.Valid() {
			return nil, false, true
		}
		return nil, true, true
	case "summary":
		if par.Is("details") {
			for c := range par.Children() {
				if c.Is("summary") {
					if c == n {
						return nil, false, true
					}
					break
				}
			}
		}
		return nil, true, true
	}
	return nil, false, false
}

func ruleAllowedRole(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		role := explicitRole(n)
		if role == "" || n.Namespace() != onehtml.HTML || !p.Exposed(n) {
			continue
		}
		roles, any, ok := allowedRolesOf(p, n)
		if !ok {
			continue
		}
		allowed := any || role == nativeRole(n) || inList(roles, role)
		if n.Is("header") && role == "banner" && !inSectioning(n) {
			allowed = true
		}
		if n.Is("footer") && role == "contentinfo" && !inSectioning(n) {
			allowed = true
		}
		if allowed {
			r.Passed(n, "The role is allowed on the element.")
		} else {
			r.Failed(n, "The role is not allowed on the element.", Finding{Attribute: "role", Value: role})
		}
	}
}

// ---- labels ------------------------------------------------------------------

// labelCounts maps each labelable element to the number of label elements
// that label it (HTML "labeled controls").
func labelCounts(p *Page) map[onehtml.Node]int {
	m := map[onehtml.Node]int{}
	for _, n := range p.ElementList() {
		if n.Is("label") && n.Namespace() == onehtml.HTML {
			if c := labelControl(p, n); c.Valid() {
				m[c]++
			}
		}
	}
	return m
}

func formField(n onehtml.Node) bool {
	switch n.Name() {
	case "select", "textarea":
		return n.Namespace() == onehtml.HTML
	case "input":
		switch inputType(n) {
		case "hidden", "button", "submit", "reset", "image":
			return false
		}
		return n.Namespace() == onehtml.HTML
	}
	return false
}

func ruleLabelTitleOnly(p *Page, r *Reporter) {
	counts := labelCounts(p)
	for _, n := range p.ElementList() {
		if !formField(n) || !p.Exposed(n) {
			continue
		}
		named := counts[n] > 0 || nonBlank(attrOr(n, "aria-label")) || nonBlank(attrOr(n, "aria-labelledby"))
		switch {
		case named:
			r.Passed(n, "The field has a label.")
		case nonBlank(attrOr(n, "title")) || nonBlank(attrOr(n, "aria-describedby")):
			r.Failed(n, "The field is named only by its title or description.")
		}
	}
}

func ruleMultipleLabels(p *Page, r *Reporter) {
	counts := labelCounts(p)
	for _, n := range p.ElementList() {
		if !formField(n) || !p.Exposed(n) || counts[n] == 0 {
			continue
		}
		if counts[n] > 1 {
			r.CantTell(n, "The field has more than one label.")
		} else {
			r.Passed(n, "The field has one label.")
		}
	}
}

func ruleRedundantAlt(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("img") || !p.Exposed(n) {
			continue
		}
		alt := attrOr(n, "alt")
		if !nonBlank(alt) {
			continue
		}
		var box onehtml.Node
		for a := range n.Ancestors() {
			if a.Is("a") && a.Has("href") || a.Is("button") || a.Is("p") || a.Is("li") || a.Is("td") || a.Is("th") ||
				explicitRole(a) == "link" || explicitRole(a) == "button" {
				box = a
				break
			}
		}
		if !box.Valid() {
			r.Passed(n, "The image is not inside a link, button or text block.")
			continue
		}
		if foldName(visibleText(p, box)) == foldName(alt) {
			r.Failed(n, "The alternative text repeats the text next to the image.", Finding{Attribute: "alt", Value: alt})
		} else {
			r.Passed(n, "The alternative text adds to the text next to the image.")
		}
	}
}

// ---- tables ------------------------------------------------------------------

func ruleScopeValid(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		v, ok := n.Get("scope")
		if !ok || n.Namespace() != onehtml.HTML {
			continue
		}
		val := lower(trim(v))
		valid := val == "row" || val == "col" || val == "rowgroup" || val == "colgroup"
		if n.Is("th") && valid {
			r.Passed(n, "The scope attribute is valid.")
			continue
		}
		res := r.Failed(n, "The scope attribute is not valid here.", Finding{Attribute: "scope", Value: v})
		// An invalid value on a th is read as no scope (HTML th element), so
		// removing it changes nothing; a scope on another element needs a decision.
		if n.Is("th") {
			res.Suggest("Remove the invalid scope value.", onehtml.RemoveAttribute(n, "scope"))
		}
	}
}

func ruleTableDuplicateName(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("table") || !p.Exposed(n) {
			continue
		}
		sum := foldName(attrOr(n, "summary"))
		capt := ""
		for c := range n.Children() {
			if c.Is("caption") {
				capt = foldName(c.TextContent())
				break
			}
		}
		if sum != "" && capt != "" && sum == capt {
			r.Failed(n, "The table's summary repeats its caption.")
		} else {
			r.Passed(n, "The table's summary does not repeat its caption.")
		}
	}
}

func (g *tableGrid) columns() int {
	c := 0
	for _, cell := range g.cells {
		c = max(c, cell.c1)
	}
	return c
}

func ruleTableFakeCaption(p *Page, r *Reporter) {
	for _, g := range scanGrids(p) {
		if !g.root.Is("table") || !p.Exposed(g.root) {
			continue
		}
		cols := g.columns()
		fake := false
		if g.rows >= 2 && cols >= 2 {
			var first []*gridCell
			for _, c := range g.cells {
				if c.r0 == 0 {
					first = append(first, c)
				}
			}
			fake = len(first) == 1 && first[0].c1-first[0].c0 >= cols && nonBlank(first[0].el.TextContent())
		}
		if fake {
			r.Failed(g.root, "The first cell of the table acts as its caption.")
		} else {
			r.Passed(g.root, "The table has no cell acting as its caption.")
		}
	}
}

func cellHasContent(n onehtml.Node) bool {
	if nonBlank(n.TextContent()) {
		return true
	}
	for d := range n.Descendants() {
		if d.IsElement() && (regionContentElement(d) || d.Is("svg") || d.Is("button")) {
			return true
		}
	}
	return false
}

func ruleTDHasHeader(p *Page, r *Reporter) {
	for _, g := range scanGrids(p) {
		if !g.root.Is("table") || roleOf(g.root) != "table" || !p.Exposed(g.root) || len(g.cells) == 0 {
			continue
		}
		cols := g.columns()
		if g.rows < 3 || cols < 3 {
			continue
		}
		ids := map[string]*gridCell{}
		for _, c := range g.cells {
			if id, ok := c.el.Get("id"); ok && id != "" && ids[id] == nil {
				ids[id] = c
			}
		}
		// What the headers without a headers attribute to name them offer: the
		// highest end of a column header in each column, and the leftmost end of
		// a row header in each row. A header with no text names nothing.
		colTop := map[int]int{}
		rowLeft := newRowBest(g.rows, func(a, b int) bool { return a < b })
		for _, h := range g.cells {
			if h.role != "columnheader" && h.role != "rowheader" || !nonBlank(h.el.TextContent()) {
				continue
			}
			if h.role == "rowheader" {
				rowLeft.cover(h.r0, h.r1, h.c1)
				continue
			}
			for col := h.c0; col < h.c1; col++ {
				if end, ok := colTop[col]; !ok || h.r1 < end {
					colTop[col] = h.r1
				}
			}
		}
		rowLeft.done()
		bad := false
		for _, c := range g.cells {
			if c.role != "cell" && c.role != "gridcell" || !c.el.Is("td") || !cellHasContent(c.el) {
				continue
			}
			has := false
			if len(c.headerIDs) > 0 {
				for _, id := range c.headerIDs {
					if t := ids[id]; t != nil && t != c {
						has = true
					}
				}
			} else {
				for col := c.c0; col < c.c1 && !has; col++ {
					end, ok := colTop[col]
					has = ok && end <= c.r0
				}
				if v, ok := rowLeft.best(c.r0, c.r1); ok && v <= c.c0 {
					has = true
				}
			}
			if !has {
				bad = true
				break
			}
		}
		if bad {
			r.Failed(g.root, "A data cell of the table has no header.")
		} else {
			r.Passed(g.root, "Every data cell of the table has a header.")
		}
	}
}

func ruleEmptyTableHeader(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !p.Exposed(n) {
			continue
		}
		role := roleOf(n)
		if role != "columnheader" && role != "rowheader" {
			continue
		}
		if !nonBlank(n.TextContent()) {
			r.Failed(n, "The table header has no text.")
		} else {
			r.Passed(n, "The table header has text.")
		}
	}
}

// firstRoleToken returns the first token of the role attribute, lower case.
func firstRoleToken(n onehtml.Node) string {
	v, _ := n.Get("role")
	if f := fields(v); len(f) > 0 {
		return lower(f[0])
	}
	return ""
}

func ruleRoleDescription(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		v, ok := n.Get("aria-roledescription")
		if !ok || !p.Exposed(n) {
			continue
		}
		ax, found := p.AX(n)
		role := ""
		if found {
			role = ax.Role()
		}
		if !nonBlank(v) {
			continue
		}
		switch role {
		case "", "generic", "none", "presentation", "paragraph", "StaticText":
			r.Failed(n, "The element has no role that aria-roledescription could describe.", Finding{Attribute: "aria-roledescription", Value: v})
		default:
			r.Passed(n, "The element has a role.")
		}
	}
}

// targetBox is a target and its clipped border box (x, y, width, height).
type targetBox struct {
	n      onehtml.Node
	x, y   float64
	w, h   float64
	hidden bool // takes up space but gets no verdict (aria-hidden, inert)
}

// ruleTargetSize judges pointer targets from the browser's boxes: at least
// 24 by 24 CSS pixels, an inline link in a sentence, or a 24 pixel circle
// centred on the box that touches no other target (WCAG 2.5.8). Without
// facts every target is a render check, naming the facts that would settle it.
func ruleTargetSize(p *Page, r *Reporter) {
	fm := p.Facts()
	var all []targetBox
	for _, n := range p.ElementList() {
		if !p.Focusable(n) && !(fm != nil && p.Rendered(n) && natively(n)) {
			continue
		}
		hidden := !p.Exposed(n)
		ax, ok := p.AX(n)
		if !hidden && (!ok || ax.Ignored() || !(natively(n) || isWidgetRole(ax.Role()))) {
			continue
		}
		if hidden && !natively(n) {
			continue
		}
		if fm == nil {
			if !hidden {
				r.NeedsRender(n, "The size of the target depends on layout.", "border box of the target", "border boxes of the targets near it")
			}
			continue
		}
		nf, ok := fm.Node(n)
		if !ok || !nf.HasLayout {
			continue
		}
		b := targetBox{n: n, x: nf.BorderBox[0], y: nf.BorderBox[1], w: nf.BorderBox[2], h: nf.BorderBox[3], hidden: hidden}
		// An ancestor that clips cuts the area a pointer can reach.
		for a := range n.Ancestors() {
			if !a.IsElement() || a.Is("html") || a.Is("body") {
				continue
			}
			ox, oy := fm.Style(a, "overflow-x"), fm.Style(a, "overflow-y")
			if ox != "hidden" && ox != "clip" && oy != "hidden" && oy != "clip" {
				continue
			}
			if af, ok := fm.Node(a); ok && af.HasLayout {
				x0, y0 := math.Max(b.x, af.BorderBox[0]), math.Max(b.y, af.BorderBox[1])
				x1, y1 := math.Min(b.x+b.w, af.BorderBox[0]+af.BorderBox[2]), math.Min(b.y+b.h, af.BorderBox[1]+af.BorderBox[3])
				b.x, b.y, b.w, b.h = x0, y0, math.Max(0, x1-x0), math.Max(0, y1-y0)
			}
		}
		all = append(all, b)
	}
	const min = 24.0
	for i, t := range all {
		if t.hidden {
			continue
		}
		used := []string{"border box"}
		if t.w >= min-0.01 && t.h >= min-0.01 {
			r.Passed(t.n, "The target is at least 24 by 24 CSS pixels.").UsedFacts(used...)
			continue
		}
		if inlineInSentence(p, fm, t.n) {
			r.Passed(t.n, "An inline link in a sentence is exempt.").UsedFacts(used...)
			continue
		}
		// A circle of 24 pixels centred on the box must touch no other target
		// and no circle of another undersized target.
		cx, cy := t.x+t.w/2, t.y+t.h/2
		clear := true
		for j, o := range all {
			if i == j || sameDestination(t.n, o.n) {
				continue
			}
			if circleTouchesBox(cx, cy, min/2, o) {
				clear = false
				break
			}
			if o.w < min-0.01 || o.h < min-0.01 {
				ox, oy := o.x+o.w/2, o.y+o.h/2
				if math.Hypot(cx-ox, cy-oy) < min {
					clear = false
					break
				}
			}
		}
		used = append(used, "border boxes of the targets near it")
		switch {
		case clear:
			r.Passed(t.n, "The target has enough space around it.").UsedFacts(used...)
		case negativeTab(t.n) || hasNegativeTabNeighbour(t, all, i):
			r.CantTell(t.n, "The target is small and next to a target that is out of the tab order; a person has to judge it.").UsedFacts(used...)
		default:
			r.Failed(t.n, "The target is smaller than 24 by 24 CSS pixels and too close to another target.",
				Finding{Message: "size: " + strconv.FormatFloat(t.w, 'f', -1, 64) + " by " + strconv.FormatFloat(t.h, 'f', -1, 64)}).UsedFacts(used...)
		}
	}
}

func negativeTab(n onehtml.Node) bool {
	t, ok := tabIndex(n)
	return ok && t < 0
}

func hasNegativeTabNeighbour(t targetBox, all []targetBox, self int) bool {
	cx, cy := t.x+t.w/2, t.y+t.h/2
	for j, o := range all {
		if j != self && negativeTab(o.n) && circleTouchesBox(cx, cy, 12, o) {
			return true
		}
	}
	return false
}

// circleTouchesBox reports a circle that meets or overlaps a box.
func circleTouchesBox(cx, cy, r float64, b targetBox) bool {
	nx := math.Max(b.x, math.Min(cx, b.x+b.w))
	ny := math.Max(b.y, math.Min(cy, b.y+b.h))
	return math.Hypot(cx-nx, cy-ny) < r
}

// sameDestination: two links to the same address count as one target.
func sameDestination(a, b onehtml.Node) bool {
	if !a.Is("a") || !b.Is("a") {
		return false
	}
	x, _ := a.Get("href")
	y, _ := b.Get("href")
	return x != "" && x == y && x != "#" && !hasPrefixFold(x, "javascript:")
}

// inlineInSentence reports an inline link whose parent has text of its own
// around it (the "Inline" exemption of WCAG 2.5.8).
func inlineInSentence(p *Page, fm *accessibility.FactsMap, n onehtml.Node) bool {
	if !n.Is("a") || fm.Style(n, "display") != "inline" {
		return false
	}
	par := n.Parent()
	if !par.IsElement() {
		return false
	}
	for c := range par.Children() {
		if c.Kind() == onehtml.TextNode && trim(c.TextContent()) != "" {
			return true
		}
	}
	return false
}
