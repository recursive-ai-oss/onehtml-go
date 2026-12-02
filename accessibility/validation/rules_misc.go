package validation

import (
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
	"recursiveai.org/go/onehtml/internal/css"
	"recursiveai.org/go/onehtml/internal/style"
)

func init() {
	register(spec{id: "avoid-inline-spacing", act: "24afc2:letter-spacing 78fd32:line-height 9e45ec:word-spacing", axe: true, crit: "1.4.12", impact: Serious, tags: "cat.structure",
		desc:  "Text spacing set in a style attribute with !important is at least the WCAG minimum, so users can override it.",
		help:  "Remove !important from letter-spacing, word-spacing and line-height in style attributes, or use larger values.",
		noFix: "the right spacing is a design choice"}, ruleInlineSpacing)
}

var autofillFields = strings.Fields(`name honorific-prefix given-name additional-name family-name honorific-suffix nickname
organization-title username new-password current-password one-time-code organization street-address address-line1
address-line2 address-line3 address-level4 address-level3 address-level2 address-level1 country country-name postal-code
cc-name cc-given-name cc-additional-name cc-family-name cc-number cc-exp cc-exp-month cc-exp-year cc-csc cc-type
transaction-currency transaction-amount language bday bday-day bday-month bday-year sex url photo`)

var autofillContact = strings.Fields(`tel tel-country-code tel-national tel-area-code tel-local tel-local-prefix tel-local-suffix
tel-extension email impp`)

func inList(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// validAutocomplete checks a value against the grammar of the HTML standard's
// autofill detail tokens (4.10.18.7): an optional section-* token, an optional
// shipping or billing, an optional contact type (only with a contact field),
// the field name, and an optional trailing webauthn.
func validAutocomplete(v string) bool {
	toks := fields(lower(v))
	if n := len(toks); n > 0 && toks[n-1] == "webauthn" {
		toks = toks[:n-1]
	}
	i := 0
	if i < len(toks) && strings.HasPrefix(toks[i], "section-") && len(toks[i]) > len("section-") {
		i++
	}
	if i < len(toks) && (toks[i] == "shipping" || toks[i] == "billing") {
		i++
	}
	contact := false
	if i < len(toks) {
		switch toks[i] {
		case "home", "work", "mobile", "fax", "pager":
			contact = true
			i++
		}
	}
	if i != len(toks)-1 {
		return false
	}
	f := toks[i]
	if contact {
		return inList(autofillContact, f)
	}
	return inList(autofillFields, f) || inList(autofillContact, f)
}

func ruleAutocomplete(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		switch n.Name() {
		case "input":
			switch inputType(n) {
			case "checkbox", "radio", "file", "submit", "image", "reset", "button":
				continue
			}
		case "select", "textarea":
		default:
			continue
		}
		if n.Namespace() != onehtml.HTML {
			continue
		}
		v, ok := n.Get("autocomplete")
		v = trim(v)
		if !ok || v == "" || eqFold(v, "on") || eqFold(v, "off") {
			continue
		}
		if !p.Rendered(n) || disabled(n) {
			continue
		}
		if a, _ := n.Get("aria-disabled"); eqFold(trim(a), "true") {
			continue
		}
		if validAutocomplete(v) {
			r.Passed(n, "The autocomplete value is valid.")
		} else {
			r.Failed(n, "The autocomplete value is not valid.", Finding{Attribute: "autocomplete", Value: v})
		}
	}
}

// inlineDecl is a declaration of a style attribute.
type inlineDecl struct {
	name, value string
	important   bool
}

func styleAttrDecls(n onehtml.Node) []inlineDecl {
	src, ok := n.Get("style")
	if !ok {
		return nil
	}
	sh, err := css.ParseDeclarationList(src, nil)
	if err != nil {
		return nil
	}
	var out []inlineDecl
	for c := range sh.Children(css.Root) {
		d, ok := style.FromNode(sh, c)
		if !ok {
			continue
		}
		out = append(out, inlineDecl{lower(sh.NodeName(c)), trim(d.Text()), d.Important})
	}
	return out
}

// cssPx reads a computed length "12.5px"; ok is false for anything else.
func cssPx(s string) (float64, bool) {
	if !strings.HasSuffix(s, "px") {
		return 0, false
	}
	f, err := strconv.ParseFloat(s[:len(s)-2], 64)
	return f, err == nil
}

func hasTextChild(n onehtml.Node) bool {
	for c := range n.Children() {
		if c.Kind() == onehtml.TextNode && trim(c.Data()) != "" {
			return true
		}
	}
	return false
}

// offScreen reports the usual ways of moving an element far off the page: a
// positioned element 1000px or more above or left of the origin, or a very
// negative text-indent.
func offScreen(p *Page, n onehtml.Node) bool {
	if pos := p.CSS(n, "position"); pos == "absolute" || pos == "fixed" {
		for _, prop := range []string{"top", "left"} {
			if v, ok := cssPx(p.CSS(n, prop)); ok && v <= -1000 {
				return true
			}
		}
	}
	if v, ok := cssPx(p.CSS(n, "text-indent")); ok && v <= -1000 {
		return true
	}
	return false
}

func ruleInlineSpacing(p *Page, r *Reporter) {
	type prop struct {
		name string
		min  float64
	}
	props := []prop{{"letter-spacing", 0.12}, {"word-spacing", 0.16}, {"line-height", 1.5}}
	for _, n := range p.ElementList() {
		if n.Namespace() != onehtml.HTML || !n.Has("style") {
			continue
		}
		decls := styleAttrDecls(n)
		if fm := p.Facts(); fm != nil && p.Rendered(n) && !offScreen(p, n) && !hasSpacingDecl(decls) {
			// Axe selects every drawn element with a style attribute; with
			// facts the rule reports the ones that set no spacing as passed.
			if nf, ok := fm.Node(n); ok && nf.HasLayout {
				r.Passed(n, "The style attribute sets no text spacing.")
			}
			continue
		}
		if len(decls) == 0 || !p.Rendered(n) || !hasTextChild(n) || offScreen(p, n) {
			continue
		}
		fs, _ := cssPx(p.CSS(n, "font-size"))
		for _, pr := range props {
			var win *inlineDecl
			for i := range decls {
				d := &decls[i]
				if d.name != pr.name {
					continue
				}
				if win == nil || d.important || !win.important {
					win = d
				}
			}
			if win == nil {
				continue
			}
			if !win.important {
				r.Passed(n, "The "+pr.name+" in the style attribute is not !important.").InAspect(pr.name)
				continue
			}
			switch lower(win.value) {
			case "inherit", "unset", "revert", "revert-layer":
				r.Passed(n, "The "+pr.name+" is inherited, not set.").InAspect(pr.name)
				continue
			}
			got := p.CSS(n, pr.name)
			ratio := 0.0
			if v, ok := cssPx(got); ok && fs > 0 {
				ratio = v / fs
			} else if v, err := strconv.ParseFloat(got, 64); err == nil && pr.name == "line-height" {
				ratio = v
			}
			if ratio >= pr.min-0.0005 {
				r.Passed(n, "The "+pr.name+" is wide enough.").InAspect(pr.name)
			} else if fm := p.Facts(); pr.name == "line-height" && fm != nil && inlineLines(fm, n) < 2 {
				// A line height only matters where the text wraps (ACT 78fd32).
				r.Passed(n, "The text fits on one line, so its line height cannot overlap.").InAspect(pr.name).UsedFacts("text boxes")
			} else {
				r.Failed(n, "The !important "+pr.name+" in the style attribute is below the WCAG text spacing minimum.",
					Finding{Attribute: "style", Value: pr.name + ": " + win.value}).InAspect(pr.name)
			}
		}
	}
}

// inlineLines is how many lines the element's own text takes in the browser.
func inlineLines(fm *accessibility.FactsMap, n onehtml.Node) int {
	lines := 0
	for c := range n.Children() {
		if c.Kind() == onehtml.TextNode {
			if l := fm.TextLines(c); l > lines {
				lines = l
			}
		}
	}
	return lines
}

func hasSpacingDecl(decls []inlineDecl) bool {
	for _, d := range decls {
		switch d.name {
		case "letter-spacing", "word-spacing", "line-height":
			return true
		}
	}
	return false
}
