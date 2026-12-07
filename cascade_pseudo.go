package onehtml

import (
	"slices"
	"strings"

	"recursiveai.org/go/onehtml/internal/style"
)

// indexPseudo files the complex selectors of the rule that end in a
// pseudo-element under the pseudo-element's name, for [Styles.PseudoStyle].
func (rs *ruleSet) indexPseudo(r *rule) {
	for i, c := range r.sel.items {
		if c.never || c.pseudo == nil {
			continue
		}
		if rs.pseudo == nil {
			rs.pseudo = map[string][]entry{}
		}
		name := asciiLowerString(c.pseudo.Name)
		rs.pseudo[name] = append(rs.pseudo[name], entry{r, int32(i), c.spec})
	}
}

// pseudoNames lists the names a pseudo-element kind goes by in selectors:
// the standard name and the vendor names pages use.
func pseudoNames(kind string) []string {
	switch kind {
	case "slider-thumb":
		return []string{"slider-thumb", "-webkit-slider-thumb", "-moz-range-thumb"}
	case "slider-track":
		return []string{"slider-track", "-webkit-slider-runnable-track", "-moz-range-track"}
	case "slider-fill":
		return []string{"slider-fill", "-moz-range-progress"}
	}
	return []string{kind}
}

// pseudoExists says whether the element can have the pseudo-element at all,
// whatever the rules say: a placeholder needs a placeholder to show, the parts
// of a slider a range input.
func pseudoExists(n Node, kind string) bool {
	switch kind {
	case "placeholder":
		if !n.Is("input") && !n.Is("textarea") {
			return false
		}
		v, _ := n.Get("placeholder")
		return v != ""
	case "slider-thumb", "slider-track", "slider-fill":
		if !n.Is("input") {
			return false
		}
		t, _ := n.Get("type")
		return asciiLowerString(strings.TrimSpace(t)) == "range"
	}
	return true
}

// highlightProps are the properties a highlight pseudo-element such as
// ::selection accepts (CSS Pseudo-Elements 4, section 3.2, "Styling
// highlights"), and custom properties.
var highlightProps = map[string]bool{
	"color": true, "background-color": true, "text-decoration": true, "text-decoration-line": true,
	"text-decoration-style": true, "text-decoration-color": true, "text-decoration-thickness": true,
	"text-decoration-skip-ink": true, "text-underline-offset": true, "text-underline-position": true,
	"text-shadow": true, "text-emphasis-color": true, "-webkit-text-fill-color": true,
	"-webkit-text-stroke": true, "-webkit-text-stroke-color": true, "-webkit-text-stroke-width": true,
	"fill": true, "stroke": true, "stroke-width": true, "caret-color": true, "paint-order": true,
}

// pseudoDecls collects the declarations of the rules whose selector ends in
// one of the pseudo-element names and matches n, in ascending precedence.
func (s *Styles) pseudoDecls(n Node, names []string, highlight bool) []*style.Declaration {
	var es []sentry
	for _, rs := range s.eng.sets {
		for _, name := range names {
			list := rs.pseudo[name]
			if len(list) == 0 {
				continue
			}
			base := len(es)
			for _, e := range list {
				ok, prox := s.itemMatches(&e, n)
				if !ok {
					continue
				}
				// A rule whose selector list matches through several items counts once,
				// with the strongest specificity.
				dup := false
				for j := base; j < len(es); j++ {
					if es[j].k.order == e.r.order && es[j].k.group == groupOf(rs.origin, false) {
						dup = true
						break
					}
				}
				if dup {
					continue
				}
				for _, d := range e.r.decls {
					if highlight && d.Custom == "" && !highlightProps[d.Prop.Name()] {
						continue
					}
					es = append(es, sentry{d, skey{d.Group, d.Layer, false, e.spec, prox, e.r.order}})
				}
			}
		}
	}
	if len(es) == 0 {
		return nil
	}
	slices.SortStableFunc(es, func(a, b sentry) int { return cmpKey(&a.k, &b.k) })
	decls := make([]*style.Declaration, len(es))
	for i := range es {
		decls[i] = es[i].d
	}
	return decls
}

// PseudoStyle returns the computed style of a pseudo-element of an element,
// or nil when the element has none. kind is the pseudo-element's name without
// colons: "before", "after", "marker", "selection", "placeholder",
// "slider-thumb", "slider-track" or "slider-fill" (the vendor names of the
// slider parts in selectors, such as ::-webkit-slider-thumb, count too). Only
// rules whose selector ends in exactly that pseudo-element apply, and the
// pseudo-element inherits from its element. A pseudo-element that generates
// no box (its content is none or normal) still has a style here; the caller
// reads the content property.
//
// A ::before or ::after has a style only when a rule styles it. A ::marker
// also has one on a list item (an li element or display: list-item) that no rule styles, and
// a ::placeholder only on an input or textarea with a non-empty placeholder
// attribute, the slider parts only on an input of type range. A ::selection
// takes only the properties highlights accept, and inherits from the
// ::selection of its parent element, so it has a style when any ancestor
// does.
func (s *Styles) PseudoStyle(n Node, kind string) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	kind = asciiLowerString(strings.TrimLeft(kind, ":"))
	if !pseudoExists(n, kind) {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if kind == "selection" {
		if st := s.highlight(n.id, names1(kind)); st != nil {
			return &ComputedStyle{st}
		}
		return nil
	}
	decls := s.pseudoDecls(n, pseudoNames(kind), false)
	if len(decls) == 0 {
		if kind != "marker" || !n.Is("li") && s.get(n.id).Get("display") != "list-item" {
			return nil
		}
	}
	return &ComputedStyle{s.computeFor(n.id, s.get(n.id), decls, true)}
}

func names1(k string) []string { return []string{k} }

// highlight computes the style of a highlight pseudo-element: it inherits from
// the same pseudo-element of the parent element, or from the parent element
// when none has one. It is nil when neither the element nor any ancestor has a
// rule for it. The caller holds s.mu.
func (s *Styles) highlight(id int32, names []string) *style.Style {
	d := s.doc
	if s.hl == nil {
		s.hl = map[int32]*style.Style{}
	}
	var chain []int32
	for x := id; x >= 0 && d.nodes[x].kind == ElementNode; x = d.nodes[x].parent {
		if _, ok := s.hl[x]; ok {
			break
		}
		chain = append(chain, x)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		x := chain[i]
		var parentHL *style.Style
		var parent *style.Style
		if p := d.nodes[x].parent; p >= 0 && d.nodes[p].kind == ElementNode {
			parentHL = s.hl[p]
			parent = s.get(p)
		}
		decls := s.pseudoDecls(d.h(x), names, true)
		switch {
		case len(decls) == 0 && parentHL == nil:
			s.hl[x] = nil
		default:
			if parentHL != nil {
				parent = parentHL
			}
			s.hl[x] = s.computeFor(x, parent, decls, true)
		}
	}
	return s.hl[id]
}
