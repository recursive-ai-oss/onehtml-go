package validation

import (
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// Tree returns the accessibility tree of the page, built once under the same
// cascade the check runs under. A nil result means the tree could not be
// built; rules that need it then report nothing.
func (p *Page) Tree() *accessibility.AXTree {
	if !p.haveTree {
		p.haveTree = true
		p.tree, _ = accessibility.Tree(p.Doc, accessibility.WithStyles(p.Styles))
	}
	return p.tree
}

// AX returns the accessibility node of an element: false when the element has
// none (it is not rendered).
func (p *Page) AX(n onehtml.Node) (accessibility.Node, bool) {
	t := p.Tree()
	if t == nil {
		return accessibility.Node{}, false
	}
	return t.NodeFor(n)
}

// inTree reports whether the element is included in the accessibility tree
// (the "included in the accessibility tree" of the ACT rules).
func (p *Page) inTree(n onehtml.Node) (accessibility.Node, bool) {
	ax, ok := p.AX(n)
	if !ok || ax.Ignored() {
		return ax, false
	}
	return ax, true
}

// namedRule registers a rule that applies to elements for which match holds
// and that are in the accessibility tree, and passes when the accessible name
// is not empty (WCAG 4.1.2 or 1.1.1).
func registerNamed(s spec, match func(n onehtml.Node, role string) bool) {
	registerNamedA(s, match, nil)
}

// registerNamedA is registerNamed for rules that cover several ACT rules, one
// per role: aspect names the ACT rule's part of the result.
func registerNamedA(s spec, match func(n onehtml.Node, role string) bool, aspect func(n onehtml.Node, role string) string) {
	register(s, func(p *Page, r *Reporter) {
		for _, n := range p.ElementList() {
			ax, ok := p.AX(n)
			if !ok || !p.Exposed(n) || !match(n, ax.Role()) {
				continue
			}
			// Read the name from the tree even when the node is ignored: an
			// object or svg element with a name is still judged.
			a := ""
			if aspect != nil {
				a = aspect(n, ax.Role())
			}
			if trim(p.Tree().Name(n)) != "" {
				r.Passed(n, "The element has an accessible name.").InAspect(a)
			} else {
				r.Failed(n, "The element has no accessible name.").InAspect(a)
			}
		}
	})
}

func hasRole(set string, role string) bool { return inList(splitSpace(set), role) }

func splitSpace(s string) []string { return fields(s) }

func init() {
	const nameHelp = "Give the element an accessible name: text content, aria-label, aria-labelledby or a label."
	registerNamed(spec{id: "button-name", act: "97a4e1", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.name-role-value",
		desc: "A button element has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool { return n.Is("button") && role == "button" })
	registerNamed(spec{id: "input-button-name", act: "97a4e1", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.name-role-value",
		desc: "An input button has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			switch n.Is("input") && role == "button" {
			case true:
				t := inputType(n)
				return t == "button" || t == "submit" || t == "reset"
			}
			return false
		})
	registerNamedA(spec{id: "aria-command-name", act: "97a4e1:button c487ae:link m6b1q3:menuitem", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.aria",
		desc: "An element whose role attribute makes it a button, link or menu item has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			er := explicitRole(n)
			return er == role && (role == "button" || role == "link" || role == "menuitem")
		}, func(n onehtml.Node, role string) string { return role })
	registerNamed(spec{id: "link-name", act: "c487ae", axe: true, crit: "2.4.4 4.1.2", impact: Serious, tags: "cat.name-role-value",
		desc: "A link has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			return n.Is("a") && (role == "link" || hasRole("doc-backlink doc-biblioref doc-glossref doc-noteref", role))
		})
	register(spec{id: "area-alt", act: "c487ae", axe: true, crit: "1.1.1 2.4.4 4.1.2", impact: Critical, tags: "cat.text-alternatives",
		desc: "An image map area with a link has an accessible name.", help: "Add alt text to the area.", noFix: "alt text is content"}, ruleAreaAlt)
	registerNamed(spec{id: "select-name", act: "e086e5", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.forms",
		desc: "A select element has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			return n.Is("select") && role != "none" && role != "presentation"
		})
	registerNamed(spec{id: "label", act: "e086e5", axe: true, crit: "4.1.2", impact: Critical, tags: "cat.forms",
		desc: "A form field has an accessible name from a label or ARIA.", help: nameHelp, noFix: "a label is content"},
		func(n onehtml.Node, role string) bool {
			if role == "none" || role == "presentation" {
				return false
			}
			switch n.Name() {
			case "textarea":
				return true
			case "input":
				switch inputType(n) {
				case "hidden", "button", "submit", "reset", "image":
					return false
				}
				return true
			}
			return false
		})
	registerNamed(spec{id: "aria-input-field-name", act: "e086e5", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.aria",
		desc: "An ARIA input field has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			er := explicitRole(n)
			return er == role && hasRole("combobox listbox searchbox slider spinbutton textbox", role)
		})
	registerNamed(spec{id: "aria-toggle-field-name", act: "e086e5", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.aria",
		desc: "An ARIA toggle field has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			er := explicitRole(n)
			return er == role && hasRole("checkbox menuitemcheckbox menuitemradio radio switch option", role)
		})
	register(spec{id: "input-image-alt", act: "59796f", axe: true, crit: "1.1.1 4.1.2", impact: Critical, tags: "cat.text-alternatives",
		desc: "An image button has an accessible name.", help: "Add alt text to the input.", noFix: "alt text is content"}, ruleInputImageAlt)
	registerNamed(spec{id: "frame-title", act: "cae760", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.text-alternatives",
		desc: "An iframe or frame has an accessible name.", help: "Add a title attribute to the frame.", noFix: "a title is content"},
		func(n onehtml.Node, role string) bool {
			if t, ok := tabIndex(n); ok && t < 0 {
				return false
			}
			return n.Is("iframe") || n.Is("frame")
		})
	registerNamed(spec{id: "empty-heading", act: "ffd0e9", axe: true, crit: "2.4.6", impact: Minor, tags: "cat.name-role-value",
		desc: "A heading has an accessible name.", help: "Give the heading text.", noFix: "heading text is content"},
		func(n onehtml.Node, role string) bool { return role == "heading" })
	registerNamed(spec{id: "summary-name", act: "2t702h", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.name-role-value",
		desc: "A summary element has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool { return n.Is("summary") })
	registerNamed(spec{id: "svg-img-alt", act: "23a2a8 7d6734", axe: true, crit: "1.1.1", impact: Serious, tags: "cat.text-alternatives",
		desc: "An svg element with an img role has an accessible name.", help: "Add a title or aria-label to the svg.", noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			if n.Namespace() != onehtml.SVG {
				return false
			}
			switch explicitRole(n) {
			case "img", "graphics-document", "graphics-symbol":
				return true
			}
			return false
		})
	registerNamed(spec{id: "role-img-alt", act: "23a2a8", axe: true, crit: "1.1.1", impact: Serious, tags: "cat.text-alternatives",
		desc: "An element with role img has an accessible name.", help: "Add aria-label or aria-labelledby.", noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			return explicitRole(n) == "img" && !n.Is("img") && n.Namespace() == onehtml.HTML
		})
	registerNamed(spec{id: "object-alt", act: "8fc3b6", axe: true, crit: "1.1.1", impact: Serious, tags: "cat.text-alternatives",
		desc: "An object element has an accessible name.", help: "Give the object a title or aria-label.", noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			if r := explicitRole(n); r == "none" || r == "presentation" {
				return false
			}
			return n.Is("object") && !textObject(n)
		})
	registerNamed(spec{id: "aria-dialog-name", axe: true, impact: Serious, tags: "cat.aria",
		desc: "A dialog has an accessible name.", help: nameHelp, noFix: "a name is content"},
		func(n onehtml.Node, role string) bool {
			return explicitRole(n) == role && (role == "dialog" || role == "alertdialog")
		})
	register(spec{id: "image-alt", act: "23a2a8", axe: true, crit: "1.1.1", impact: Critical, tags: "cat.text-alternatives",
		desc: "An img element has alternative text, or is marked decorative.", help: "Add an alt attribute; use alt=\"\" for decorative images.",
		noFix: "alt text is content"}, ruleImageAlt)
}

func ruleImageAlt(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("img") || !p.Exposed(n) {
			continue
		}
		alt, hasAlt := n.Get("alt")
		er := explicitRole(n)
		marked := hasAlt && alt == "" || er == "none" || er == "presentation"
		if marked && !p.Focusable(n) && !hasGlobalAria(n) {
			r.Passed(n, "The image is marked decorative.")
			continue
		}
		if trim(p.Tree().Name(n)) != "" {
			r.Passed(n, "The image has an accessible name.")
		} else {
			r.Failed(n, "The image has no alternative text.")
		}
	}
}

// textObject reports an object that embeds text or a document rather than
// non-text content, which the object rule leaves alone.
func textObject(n onehtml.Node) bool {
	if t, _ := n.Get("type"); hasPrefixFold(trim(t), "text/") {
		return true
	}
	d := lower(trim(attrOr(n, "data")))
	return strings.HasSuffix(d, ".html") || strings.HasSuffix(d, ".htm") || strings.HasSuffix(d, ".txt")
}

// attrName reports a name an element carries in its own attributes: alt,
// aria-label, title, or an aria-labelledby that names a non-empty element.
func attrName(p *Page, n onehtml.Node, withAlt bool) bool {
	for _, a := range []string{"aria-label", "title"} {
		if trim(attrOr(n, a)) != "" {
			return true
		}
	}
	if withAlt && trim(attrOr(n, "alt")) != "" {
		return true
	}
	for _, id := range fields(attrOr(n, "aria-labelledby")) {
		for _, t := range p.ByID(id) {
			if trim(t.TextContent()) != "" {
				return true
			}
		}
	}
	return false
}

// ruleInputImageAlt: an image button's name comes from its own attributes;
// the browser's default label ("Submit") is not a name an author gave.
func ruleInputImageAlt(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("input") || inputType(n) != "image" || !p.Exposed(n) {
			continue
		}
		if attrName(p, n, true) {
			r.Passed(n, "The image button has an accessible name.")
		} else {
			r.Failed(n, "The image button has no accessible name.")
		}
	}
}

// ruleAreaAlt: an area with a link needs a name from its own attributes.
func ruleAreaAlt(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !n.Is("area") || !n.Has("href") || p.AriaHidden(n) {
			continue
		}
		if attrName(p, n, true) {
			r.Passed(n, "The area has an accessible name.")
		} else {
			r.Failed(n, "The area has no accessible name.")
		}
	}
}
