package validation

import "recursiveai.org/go/onehtml"

// explicitRole returns the first token of the role attribute that names a
// valid role, "" if there is none (WAI-ARIA 1.2 role fallback: the first
// token the user agent supports).
func explicitRole(n onehtml.Node) string {
	v, ok := n.Get("role")
	if !ok {
		return ""
	}
	for _, tok := range fields(v) {
		if validRole(tok) {
			t := lower(tok)
			if t == "image" {
				return "img"
			}
			return t
		}
	}
	return ""
}

// roleOf returns the semantic role: the explicit one, else the native role.
func roleOf(n onehtml.Node) string {
	if r := explicitRole(n); r != "" {
		return r
	}
	return nativeRole(n)
}

// inputType returns the lower-cased type of an input, "text" when missing or
// unknown (HTML "input type state").
func inputType(n onehtml.Node) string {
	t, _ := n.Get("type")
	t = lower(trim(t))
	switch t {
	case "hidden", "text", "search", "tel", "url", "email", "password", "date", "month", "week", "time",
		"datetime-local", "number", "range", "color", "checkbox", "radio", "file", "submit", "image", "reset", "button":
		return t
	}
	return "text"
}

// nativeRole is the role an HTML element has without a role attribute, as
// HTML-AAM maps it, as far as markup alone decides. It returns "" for elements
// with no corresponding role and "generic" for the ones that map to it.
func nativeRole(n onehtml.Node) string {
	if !n.IsElement() {
		return ""
	}
	switch n.Namespace() {
	case onehtml.SVG:
		switch n.Name() {
		case "svg":
			return "graphics-document"
		case "g", "path", "rect", "circle", "ellipse", "line", "polygon", "polyline", "image", "use", "text":
			return "graphics-object"
		}
		return ""
	case onehtml.MathML:
		if n.Name() == "math" {
			return "math"
		}
		return ""
	case onehtml.HTML:
	default:
		return ""
	}
	switch name := n.Name(); name {
	case "a", "area":
		if n.Has("href") {
			return "link"
		}
		if name == "a" {
			return "generic"
		}
		return ""
	case "article":
		return "article"
	case "aside":
		return "complementary"
	case "blockquote":
		return "blockquote"
	case "button":
		return "button"
	case "caption":
		return "caption"
	case "code":
		return "code"
	case "datalist":
		return "listbox"
	case "dd":
		return "definition"
	case "del":
		return "deletion"
	case "details", "fieldset", "optgroup":
		return "group"
	case "dialog":
		return "dialog"
	case "dt":
		return "term"
	case "em":
		return "emphasis"
	case "figure":
		return "figure"
	case "footer":
		if inSectioning(n) {
			return "generic"
		}
		return "contentinfo"
	case "form":
		return "form"
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return "heading"
	case "header":
		if inSectioning(n) {
			return "generic"
		}
		return "banner"
	case "hr":
		return "separator"
	case "img":
		if v, ok := n.Get("alt"); ok && v == "" {
			return "presentation"
		}
		return "img"
	case "input":
		switch t := inputType(n); t {
		case "button", "image", "reset", "submit":
			return "button"
		case "checkbox":
			return "checkbox"
		case "radio":
			return "radio"
		case "range":
			return "slider"
		case "number":
			return "spinbutton"
		case "search":
			if n.Has("list") {
				return "combobox"
			}
			return "searchbox"
		case "email", "tel", "text", "url":
			if n.Has("list") {
				return "combobox"
			}
			return "textbox"
		}
		return ""
	case "ins":
		return "insertion"
	case "li":
		if p := n.Parent(); p.Is("ul") || p.Is("ol") || p.Is("menu") {
			return "listitem"
		}
		return "generic"
	case "main":
		return "main"
	case "menu", "ol", "ul":
		return "list"
	case "meter":
		return "meter"
	case "nav":
		return "navigation"
	case "option":
		return "option"
	case "output":
		return "status"
	case "p":
		return "paragraph"
	case "progress":
		return "progressbar"
	case "search":
		return "search"
	case "section":
		if hasName(n) {
			return "region"
		}
		return "generic"
	case "select":
		if n.Has("multiple") {
			return "listbox"
		}
		if v, ok := n.Get("size"); ok {
			if s, ok := parseInt(v); ok && s > 1 {
				return "listbox"
			}
		}
		return "combobox"
	case "strong":
		return "strong"
	case "sub":
		return "subscript"
	case "sup":
		return "superscript"
	case "table":
		return "table"
	case "tbody", "thead", "tfoot":
		return "rowgroup"
	case "td":
		return cellRole(n, "cell")
	case "th":
		if s, _ := n.Get("scope"); eqFold(trim(s), "row") {
			return cellRole(n, "rowheader")
		}
		return cellRole(n, "columnheader")
	case "textarea":
		return "textbox"
	case "time":
		return "time"
	case "tr":
		return "row"
	case "address", "body", "div", "span", "b", "i", "u", "s", "small", "mark", "q", "cite", "abbr", "dfn", "kbd",
		"samp", "var", "bdi", "bdo", "pre", "label", "legend", "summary", "hgroup", "ruby", "rt", "rp", "data":
		return "generic"
	}
	return ""
}

func cellRole(n onehtml.Node, dflt string) string {
	for a := range n.Ancestors() {
		if a.Is("table") {
			switch explicitRole(a) {
			case "grid", "treegrid":
				if dflt == "cell" {
					return "gridcell"
				}
			}
			return dflt
		}
	}
	return dflt
}

func inSectioning(n onehtml.Node) bool {
	for a := range n.Ancestors() {
		switch a.Name() {
		case "article", "aside", "main", "nav", "section", "blockquote", "details", "dialog", "fieldset", "figure", "td", "body":
			if a.Is("body") {
				return false
			}
			return true
		}
	}
	return false
}

// hasName is a cheap test for an accessible name from attributes alone, used
// where a native role depends on one (a section is a region only when named).
func hasName(n onehtml.Node) bool {
	for _, a := range []string{"aria-label", "aria-labelledby", "title"} {
		if v, ok := n.Get(a); ok && trim(v) != "" {
			return true
		}
	}
	return false
}
