package onehtml

import (
	"slices"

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

// PseudoStyle returns the computed style of the pseudo-element ("before",
// "after" or "marker", without colons) of an element, or nil when no rule
// styles it. Only rules whose selector ends in exactly that pseudo-element
// apply, and the pseudo-element inherits from its element. A pseudo-element
// that generates no box (its content is none or normal) still has a style
// here; the caller reads the content property.
func (s *Styles) PseudoStyle(n Node, pseudo string) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var es []sentry
	for _, rs := range s.eng.sets {
		list := rs.pseudo[pseudo]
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
				es = append(es, sentry{d, skey{d.Group, d.Layer, false, e.spec, prox, e.r.order}})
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
	return &ComputedStyle{s.eng.table.Compute(s.get(n.id), decls)}
}
