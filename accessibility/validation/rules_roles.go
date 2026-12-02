package validation

import "recursiveai.org/go/onehtml"

func init() {
	register(spec{id: "presentation-role-conflict", act: "46ca7f", axe: true, impact: Minor, tags: "cat.aria",
		desc: "An element marked decorative (role none or presentation, or an img with empty alt) has no focus or global ARIA attribute that overrides it.",
		help: "Drop the role, or drop what conflicts with it.", noFix: "there are two fixes and the author's intent decides"}, rulePresentationConflict)
	register(spec{id: "nested-interactive", act: "307n5z", axe: true, crit: "4.1.2", impact: Serious, tags: "cat.keyboard",
		desc: "An element whose children are presentational (a button, checkbox, image, ...) has no focusable descendant.",
		help: "Move the interactive content out of the control.", noFix: "the control and its content must be restructured"}, ruleNestedInteractive)
}

func rulePresentationConflict(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !ariaCandidate(n) {
			continue
		}
		er := explicitRole(n)
		alt, hasAlt := n.Get("alt")
		marked := er == "none" || er == "presentation" || n.Is("img") && hasAlt && alt == "" && er == ""
		if !marked {
			continue
		}
		if !p.Exposed(n) {
			r.Passed(n, "The element is hidden, so nothing exposes a conflict.")
			continue
		}
		var fs []Finding
		if p.Focusable(n) {
			fs = append(fs, Finding{Message: "the element is focusable"})
		}
		for _, a := range ariaAttrs(n) {
			name := lower(a.Name())
			if name != "aria-hidden" && globalAttr(name) {
				fs = append(fs, Finding{Attribute: a.Name(), Value: a.Value(), Message: "a global ARIA attribute"})
			}
		}
		if len(fs) > 0 {
			r.Failed(n, "The element is marked decorative but is focusable or has a global ARIA attribute, so it stays in the accessibility tree.", fs...)
		} else {
			r.Passed(n, "The element is decorative and nothing conflicts.")
		}
	}
}

var presentationalChildren = map[string]bool{"button": true, "checkbox": true, "img": true, "menuitemcheckbox": true,
	"menuitemradio": true, "option": true, "progressbar": true, "radio": true, "scrollbar": true, "separator": true,
	"slider": true, "switch": true, "tab": true, "math": true, "meter": true}

func ruleNestedInteractive(p *Page, r *Reporter) {
	list := p.ElementList()
	// first[i] is the first focusable element strictly below element i, found
	// by one reverse pass.
	first := make([]onehtml.Node, p.Doc.Len()+1)
	for i := len(list) - 1; i >= 0; i-- {
		e := list[i]
		par := e.Parent()
		if !par.IsElement() || par.Index() >= len(first) {
			continue
		}
		if p.Focusable(e) {
			first[par.Index()] = e
		} else if f := first[e.Index()]; f.Valid() {
			first[par.Index()] = f
		}
	}
	for _, n := range list {
		if !ariaCandidate(n) || !p.Exposed(n) || !presentationalChildren[effectiveRole(p, n)] {
			continue
		}
		if f := first[n.Index()]; f.Valid() {
			r.Failed(n, "The element's children are presentational, but it contains a focusable <"+f.Name()+">.")
		} else {
			r.Passed(n, "The element contains nothing focusable.")
		}
	}
}
