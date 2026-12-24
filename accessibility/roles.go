package accessibility

import (
	"recursiveai.org/go/onehtml"
)

// roleInfo is the outcome of the role computation for one element.
type roleInfo struct {
	// role is the Core-AAM computed role: "" when the element has no WAI-ARIA
	// role, "none" when it is presentational.
	role string
	// chrome is the role Chrome gives an element WAI-ARIA has no role for
	// (LabelText, Legend, ...); empty otherwise.
	chrome string
	// explicit is true when a role attribute token chose the role.
	explicit bool
	// implicit is the role the element has from its markup alone.
	implicit string
	// origin says how the role was reached.
	origin RoleOrigin
}

// RoleOrigin says how an element's role was decided.
type RoleOrigin string

// Role origins.
const (
	// RoleImplicit: the role comes from the element's markup alone (an
	// unknown or abstract role token falls back to this).
	RoleImplicit RoleOrigin = "implicit"
	// RoleExplicit: a valid token of the role attribute chose the role.
	RoleExplicit RoleOrigin = "explicit"
	// RoleConflictResolved: the role attribute said none or presentation, but
	// the element is focusable or states a global ARIA attribute, so the
	// native role stays (WAI-ARIA 1.2 section 8.4).
	RoleConflictResolved RoleOrigin = "conflict-resolved"
	// RoleInheritedPresentational: the element is a list item or table part
	// inside a presentational list or table and is presentational with it.
	RoleInheritedPresentational RoleOrigin = "inherited-presentational"
)

var globalAria = setOf(`aria-atomic aria-busy aria-controls aria-current aria-describedby aria-description aria-details aria-disabled aria-dropeffect aria-errormessage aria-flowto aria-grabbed aria-haspopup aria-hidden aria-invalid aria-keyshortcuts aria-label aria-labelledby aria-live aria-owns aria-relevant aria-roledescription aria-braillelabel aria-brailleroledescription`)
var deprecatedGlobal = setOf(`aria-disabled aria-errormessage aria-haspopup aria-invalid aria-hidden aria-dropeffect aria-grabbed`)

func attrOr(n onehtml.Node, name string) string {
	v, _ := n.Get(name)
	return v
}

// hasGlobalAttr reports whether the element states a global WAI-ARIA
// attribute with a non-blank value (presentational conflict resolution,
// WAI-ARIA 1.2 section 8.4).
func hasGlobalAttr(n onehtml.Node, allowDeprecated bool) bool {
	for a := range n.Attrs() {
		name := asciiLower(a.Name())
		if globalAria[name] && trimSpace(a.Value()) != "" {
			if !allowDeprecated && deprecatedGlobal[name] {
				continue
			}
			return true
		}
	}
	return false
}

// focusableByMarkup follows HTML section 6.6.3 without style.
func (t *AXTree) focusableByMarkup(n onehtml.Node) bool {
	if t.hid[n.Index()]&hInert != 0 {
		return false
	}
	if n.Namespace() != onehtml.HTML {
		if v, ok := n.Get("tabindex"); ok {
			_, ok = parseInt(v)
			return ok
		}
		return false
	}
	if t.isDisabledNative(n) {
		return false
	}
	if v, ok := n.Get("tabindex"); ok {
		if _, ok := parseInt(v); ok {
			return true
		}
	}
	switch n.Name() {
	case "a", "area":
		return n.Has("href")
	case "button", "select", "textarea":
		return true
	case "input":
		return asciiLower(attrOr(n, "type")) != "hidden"
	case "iframe":
		return true
	case "summary":
		return t.isFirstSummary(n)
	case "audio", "video":
		return n.Has("controls")
	}
	if v, ok := n.Get("contenteditable"); ok {
		switch asciiLower(trimSpace(v)) {
		case "", "true", "plaintext-only":
			return true
		}
	}
	return false
}

func (t *AXTree) isFirstSummary(n onehtml.Node) bool {
	p := parentOf(n)
	if !p.Is("details") {
		return false
	}
	for c := range flatKids(p) {
		if c.Is("summary") {
			return c.Index() == n.Index()
		}
	}
	return false
}

// isDisabledNative reports the disabled state markup gives: the attribute on
// a form control, or a disabled fieldset ancestor (HTML 4.10.18.5), outside
// the fieldset's first legend.
func (t *AXTree) isDisabledNative(n onehtml.Node) bool {
	if n.Namespace() != onehtml.HTML {
		return false
	}
	switch n.Name() {
	case "button", "input", "select", "textarea", "fieldset", "optgroup", "option":
		if n.Has("disabled") {
			return true
		}
	default:
		return false
	}
	switch n.Name() {
	case "button", "input", "select", "textarea":
	default:
		return false
	}
	child := n
	for p := parentOf(n); p.IsElement(); child, p = p, parentOf(p) {
		if p.Is("fieldset") && p.Has("disabled") {
			// The first legend child exempts its own contents.
			var first onehtml.Node
			for c := range flatKids(p) {
				if c.Is("legend") {
					first = c
					break
				}
			}
			if first.Valid() && first.Index() == child.Index() {
				continue
			}
			return true
		}
	}
	return false
}

// explicitRole chooses the first valid, non-abstract token of the role
// attribute (WAI-ARIA 1.2 section 8.1). hasName answers whether the element
// has an accessible name, for the region and form tokens that need one.
func explicitRole(n onehtml.Node, hasName func() bool) string {
	v, ok := n.Get("role")
	if !ok {
		return ""
	}
	for i, tok := range fields(v) {
		if i >= 1024 {
			break
		}
		tok = asciiLower(tok)
		if tok == "image" {
			tok = "img"
		}
		if !knownRoles[tok] || abstractRoles[tok] {
			continue
		}
		if (tok == "region" || tok == "form") && hasName != nil && !hasName() {
			continue
		}
		return tok
	}
	return ""
}

// ancestorMatching reports whether an HTML ancestor is one of the elements.
func hasAncestor(n onehtml.Node, names ...string) bool {
	for p := parentOf(n); p.IsElement(); p = parentOf(p) {
		if p.Namespace() != onehtml.HTML {
			continue
		}
		pn := p.Name()
		for _, x := range names {
			if pn == x {
				return true
			}
		}
	}
	return false
}

// nearestAncestor returns the closest HTML ancestor among names.
func nearestAncestor(n onehtml.Node, names ...string) string {
	for p := parentOf(n); p.IsElement(); p = parentOf(p) {
		if p.Namespace() != onehtml.HTML {
			continue
		}
		pn := p.Name()
		for _, x := range names {
			if pn == x {
				return x
			}
		}
	}
	return ""
}

// implicitRole is the role HTML-AAM and SVG-AAM give the element from its
// markup, with the choices of the Chrome profile. named says whether the
// element has an accessible name (section, form, aside).
func (t *AXTree) implicitRole(n onehtml.Node, named func() bool) (role, chrome string) {
	switch n.Namespace() {
	case onehtml.SVG:
		switch n.Name() {
		case "svg":
			return "graphics-document", ""
		case "g":
			return "group", ""
		case "a":
			if n.Has("href") || n.Has("xlink:href") {
				return "link", ""
			}
			return "", ""
		case "text", "tspan", "textPath":
			return "generic", ""
		case "foreignObject":
			return "none", ""
		}
		return "", ""
	case onehtml.MathML:
		switch n.Name() {
		case "math":
			return "math", "MathMLMath"
		case "mi":
			return "", "MathMLIdentifier"
		case "mo":
			return "", "MathMLOperator"
		case "mn":
			return "", "MathMLNumber"
		}
		return "", ""
	case onehtml.HTML:
	default:
		return "", ""
	}
	switch name := n.Name(); name {
	case "a", "area":
		if n.Has("href") {
			return "link", ""
		}
		return "generic", ""
	case "article":
		return "article", ""
	case "aside":
		switch nearestAncestor(n, "article", "aside", "nav", "section", "main") {
		case "", "main":
			return "complementary", ""
		}
		if named() {
			return "complementary", ""
		}
		return "generic", ""
	case "blockquote":
		return "blockquote", ""
	case "body", "html":
		return "generic", ""
	case "br":
		return "", "LineBreak"
	case "button":
		return "button", ""
	case "caption":
		return "caption", ""
	case "code":
		return "code", ""
	case "datalist":
		return "listbox", ""
	case "dd":
		return "definition", ""
	case "del", "s":
		return "deletion", ""
	case "abbr":
		return "", "Abbr"
	case "details", "hgroup", "address", "fieldset", "optgroup":
		return "group", ""
	case "dfn", "dt":
		return "term", ""
	case "dialog":
		return "dialog", ""
	case "dl":
		return "list", "DescriptionList"
	case "em":
		return "emphasis", ""
	case "figcaption":
		return "", "Figcaption"
	case "figure":
		return "figure", ""
	case "footer", "header":
		if nearestAncestor(n, "article", "aside", "main", "nav", "section") == "" {
			if name == "footer" {
				return "contentinfo", ""
			}
			return "banner", ""
		}
		if name == "footer" {
			return "generic", "sectionfooter"
		}
		return "generic", "sectionheader"
	case "form":
		return "form", ""
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return "heading", ""
	case "hr":
		return "separator", ""
	case "iframe":
		return "", "Iframe"
	case "img":
		alt, has := n.Get("alt")
		if has && trimSpace(alt) == "" {
			return "none", ""
		}
		return "img", ""
	case "input":
		return t.inputRole(n)
	case "ins":
		return "insertion", ""
	case "label":
		return "", "LabelText"
	case "legend":
		return "", "Legend"
	case "li":
		return "listitem", ""
	case "main":
		return "main", ""
	case "mark":
		return "mark", ""
	case "menu", "ol", "ul", "dir":
		return "list", ""
	case "meter":
		return "meter", ""
	case "nav":
		return "navigation", ""
	case "option":
		for p := parentOf(n); p.IsElement(); p = parentOf(p) {
			if p.Is("select") || p.Is("datalist") {
				return "option", ""
			}
			if !p.Is("optgroup") {
				break
			}
		}
		return "", ""
	case "output":
		return "status", ""
	case "p":
		return "paragraph", ""
	case "progress":
		return "progressbar", ""
	case "search":
		return "search", ""
	case "section":
		if named() {
			return "region", ""
		}
		return "generic", ""
	case "select":
		if n.Has("multiple") {
			return "listbox", ""
		}
		if v, ok := n.Get("size"); ok {
			if k, ok := parseInt(v); ok && k > 1 {
				return "listbox", ""
			}
		}
		return "combobox", ""
	case "strong":
		return "strong", ""
	case "sub":
		return "subscript", ""
	case "sup":
		return "superscript", ""
	case "summary":
		if t.isFirstSummary(n) {
			return "", "DisclosureTriangle"
		}
		return "generic", ""
	case "table":
		return "table", ""
	case "tbody", "thead", "tfoot":
		return "rowgroup", ""
	case "td":
		if t.inGrid(n) {
			return "gridcell", ""
		}
		return "cell", ""
	case "textarea":
		return "textbox", ""
	case "th":
		return t.thRole(n), ""
	case "time":
		return "time", ""
	case "tr":
		return "row", ""
	case "audio", "canvas", "col", "colgroup", "embed", "head", "map", "noscript", "object", "param", "picture", "script", "slot", "source", "style", "template", "title", "track", "video", "wbr", "link", "meta", "base":
		return "", ""
	}
	// An element a style makes a list item is exposed as one (Chrome gives
	// the list-item layout object the list item role).
	if t.styles != nil {
		if cs := t.cstyle(n); cs != nil && cs.Get("display") == "list-item" {
			return "listitem", ""
		}
	}
	return "generic", ""
}

func (t *AXTree) inGrid(n onehtml.Node) bool {
	for p := parentOf(n); p.IsElement(); p = parentOf(p) {
		if p.Is("table") {
			r := t.roles[p.Index()].role
			return r == "grid" || r == "treegrid"
		}
	}
	return false
}

func (t *AXTree) thRole(n onehtml.Node) string {
	switch asciiLower(attrOr(n, "scope")) {
	case "col", "colgroup":
		return "columnheader"
	case "row", "rowgroup":
		return "rowheader"
	}
	tr := parentOf(n)
	if tr.Is("tr") {
		if parentOf(tr).Is("thead") {
			return "columnheader"
		}
		if t.hasDataCell(tr) {
			return "rowheader"
		}
	}
	return "columnheader"
}

// hasDataCell reports whether a row has a td child. The answer of a wide row
// is kept: each of its th elements asks.
func (t *AXTree) hasDataCell(tr onehtml.Node) bool {
	if v, ok := t.dataRows.Load(tr.Index()); ok {
		return v.(bool)
	}
	found, seen := false, 0
	for c := range flatKids(tr) {
		seen++
		if c.Is("td") {
			found = true
			break
		}
	}
	if seen > 32 {
		t.dataRows.Store(tr.Index(), found)
	}
	return found
}

func (t *AXTree) inputRole(n onehtml.Node) (string, string) {
	ty := asciiLower(trimSpace(attrOr(n, "type")))
	switch ty {
	case "button", "image", "reset", "submit":
		return "button", ""
	case "checkbox":
		if n.Has("switch") {
			return "switch", ""
		}
		return "checkbox", ""
	case "radio":
		return "radio", ""
	case "number":
		return "spinbutton", ""
	case "range":
		return "slider", ""
	case "color":
		return "", "ColorWell"
	case "date":
		return "", "Date"
	case "datetime-local", "month", "week":
		return "", "DateTime"
	case "time":
		return "", "InputTime"
	case "file", "hidden":
		if ty == "file" {
			return "button", ""
		}
		return "", ""
	case "password":
		return "textbox", ""
	}
	// text, search, tel, url, email and unknown types.
	suggestion := false
	switch ty {
	case "", "text", "search", "tel", "url", "email":
		if l, ok := n.Get("list"); ok && l != "" {
			if id, ok := t.idOf(l); ok && t.doc.NodeAt(int(id)).Is("datalist") {
				suggestion = true
			}
		}
	}
	if suggestion {
		return "combobox", ""
	}
	if ty == "search" {
		return "searchbox", ""
	}
	return "textbox", ""
}

// computeRole resolves the role of an element: explicit, presentational
// conflict resolution, implicit (WAI-ARIA 1.2 sections 8.1 to 8.4, HTML-AAM
// 3.5, and the Chrome profile).
func (t *AXTree) computeRole(n onehtml.Node, named func() bool) roleInfo {
	impl, chrome := t.implicitRole(n, named)
	ri := roleInfo{implicit: impl, origin: RoleImplicit}
	exp := explicitRole(n, named)
	switch exp {
	case "":
		ri.role, ri.chrome = impl, chrome
		ri = t.adjustContext(n, ri)
		// img with an empty alt but a name stays an image.
		if n.Is("img") && impl == "none" {
			if lb, ok := n.Get("aria-labelledby"); ok && t.refersToElement(lb) {
				ri.role = "img"
			} else if trimSpace(attrOr(n, "aria-label")) != "" {
				ri.role = "img"
			} else if t.focusableByMarkup(n) || hasGlobalAttr(n, false) {
				ri.role = "img"
			}
		}
	case "none", "presentation":
		// An aria-label keeps the native role even when it is empty: the
		// attribute is stated, and ACT and Chrome treat it as a global
		// attribute for conflict resolution (WAI-ARIA 1.2 section 8.4).
		if t.focusableByMarkup(n) || hasGlobalAttr(n, true) || n.Has("aria-label") {
			ri.role, ri.chrome = impl, chrome
			ri.implicit = impl
			ri.origin = RoleConflictResolved
		} else {
			ri.role, ri.explicit = "none", true
			ri.origin = RoleExplicit
		}
	default:
		ri.role, ri.explicit = exp, true
		ri.origin = RoleExplicit
		if (exp == "option") && !t.optionContext(n) {
			// option-needs-listbox: the native role stays.
			ri.role, ri.chrome, ri.explicit = impl, chrome, false
			ri.origin = RoleImplicit
			ri = t.adjustContext(n, ri)
		}
	}
	if ri.role == "image" {
		ri.role = "img"
	}
	return ri
}

func (t *AXTree) refersToElement(list string) bool {
	for _, id := range fields(list) {
		if _, ok := t.idOf(id); ok {
			return true
		}
	}
	return false
}

// optionContext: the first ancestor that is not generic, group or
// presentational is a listbox or combobox (profile: option-needs-listbox).
func (t *AXTree) optionContext(n onehtml.Node) bool {
	if _, ok := t.ownerOf(n.Index()); ok {
		return true
	}
	for p := parentOf(n); p.IsElement(); p = parentOf(p) {
		r := t.roles[p.Index()].role
		switch r {
		case "generic", "group", "none", "", "list", "presentation":
			continue
		case "listbox", "combobox":
			return true
		}
		return false
	}
	return false
}

// adjustContext applies the rules that depend on the element's parent: list
// items of presentational lists and widget menus, and the parts of a
// presentational table (profile: list-item-in-widget, presentational-table).
func (t *AXTree) adjustContext(n onehtml.Node, ri roleInfo) roleInfo {
	if n.Namespace() != onehtml.HTML {
		return ri
	}
	switch n.Name() {
	case "li":
		p := parentOf(n)
		if o, ok := t.ownerOf(n.Index()); ok {
			// Owned by an aria-owns element: that is its parent in the tree.
			p = t.doc.NodeAt(int(o))
		}
		if p.Is("ul") || p.Is("ol") || p.Is("menu") {
			switch t.roles[p.Index()].role {
			case "list", "generic", "":
			default:
				ri.role, ri.chrome = "none", ""
				ri.origin = RoleInheritedPresentational
			}
			break
		}
		// Otherwise a list item is one when the nearest ancestor with a role of
		// its own is a list (profile: li-accessibility-parent).
		ri.role = "generic"
		for a := p; a.IsElement(); a = parentOf(a) {
			switch t.roles[a.Index()].role {
			case "generic", "none", "":
				continue
			case "list":
				ri.role = "listitem"
			}
			break
		}
	case "td", "th", "tr", "tbody", "thead", "tfoot":
		if tab := nearestTable(n); tab.Valid() && t.roles[tab.Index()].role == "none" {
			ri.origin = RoleInheritedPresentational
			switch n.Name() {
			case "td", "th":
				ri.role, ri.chrome = "generic", ""
			default:
				ri.role, ri.chrome = "", ""
			}
		}
	}
	return ri
}

// applySVG gives an svg root Chrome's internal role: SvgRoot when something
// inside it is exposed, image otherwise (profile: svg-root-role).
func (t *AXTree) applySVG() {
	root := t.doc.Root()
	for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
		if !n.IsElement() || n.Namespace() != onehtml.SVG || n.Name() != "svg" {
			continue
		}
		ri := &t.roles[n.Index()]
		if ri.explicit || ri.role != "graphics-document" {
			continue
		}
		ri.chrome = "image"
		if svgIsEmpty(n) {
			// Chrome leaves out an svg root that holds nothing and has no name.
			ri.role, ri.chrome = "", ""
			continue
		}
		for d := range n.Descendants() {
			if !d.IsElement() || d.Namespace() != onehtml.SVG {
				continue
			}
			switch d.Name() {
			case "text", "tspan", "foreignObject":
				ri.chrome = "SvgRoot"
			case "a":
				if d.Has("href") || d.Has("xlink:href") {
					ri.chrome = "SvgRoot"
				}
			}
			if _, ok := d.Get("role"); ok {
				ri.chrome = "SvgRoot"
			}
			if ri.chrome == "SvgRoot" {
				break
			}
		}
	}
}

// svgIsEmpty reports an svg root with no element or text content and nothing
// that could name it or make it focusable.
func svgIsEmpty(n onehtml.Node) bool {
	for c := range flatKids(n) {
		if c.IsElement() {
			return false
		}
		if c.Kind() == onehtml.TextNode && trimSpace(c.Data()) != "" {
			return false
		}
	}
	for _, a := range []string{"aria-label", "aria-labelledby", "title", "tabindex"} {
		if n.Has(a) {
			return false
		}
	}
	return true
}
