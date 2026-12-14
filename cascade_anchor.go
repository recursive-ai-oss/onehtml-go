package onehtml

import (
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
	"recursiveai.org/go/onehtml/internal/style"
)

// @position-try rules (CSS Anchor Positioning 1, section 6.4): a named set of
// position declarations that position-try-fallbacks can name.

// PositionTryRule is the winning @position-try rule of a name; see
// [Styles.PositionTry].
type PositionTryRule struct {
	// Name is the rule's dashed identifier, as written (names are
	// case-sensitive).
	Name string
	// Declarations are the rule's declarations the specification accepts, in
	// the order written, with shorthands split into longhands: position-anchor,
	// position-area, the inset and margin properties, the sizing properties
	// and align-self, justify-self and place-self. Declarations of other
	// properties, invalid ones and !important ones are not here. A value may
	// hold anchor() and anchor-size() in the form the computed style gives.
	Declarations []PositionTryDeclaration
	// Origin is the origin of the style sheet that holds the rule.
	Origin Origin
	// Layer is the cascade layer the rule is in, as a dotted path, or "" for
	// the unlayered rules.
	Layer string
}

// PositionTryDeclaration is one declaration of a @position-try rule.
type PositionTryDeclaration struct {
	// Property is the lower-case property name.
	Property string
	// Value is the specified text of the value with its white space trimmed.
	Value string
	// UsesVar is true when the value holds var(), which the rule cannot
	// resolve: the property is then the shorthand as written.
	UsesVar bool
}

type ptRule struct {
	PositionTryRule
	set   *ruleSet
	layer *layerNode
	order int
}

// positionTryAllowed is what section 6.4 lists for the rule body.
func positionTryAllowed(name string) bool {
	switch name {
	case "position-anchor", "position-area", "top", "right", "bottom", "left",
		"inset", "inset-block", "inset-inline", "inset-block-start", "inset-block-end", "inset-inline-start", "inset-inline-end",
		"margin", "margin-block", "margin-inline", "margin-top", "margin-right", "margin-bottom", "margin-left",
		"margin-block-start", "margin-block-end", "margin-inline-start", "margin-inline-end",
		"width", "height", "min-width", "min-height", "max-width", "max-height",
		"block-size", "inline-size", "min-block-size", "min-inline-size", "max-block-size", "max-inline-size",
		"align-self", "justify-self", "place-self":
		return true
	}
	return false
}

// positionTry records the @position-try rule at node n. A rule whose name is
// not a dashed identifier, or that is inside a style rule, does not exist.
func (b *builder) positionTry(n int, layer *layerNode) {
	sh := b.sh
	t := sh.Tokens
	lo, hi := sh.Prelude(n)
	lo, hi = t.TrimWS(lo, hi)
	if lo >= hi || hi != t.Next(lo) || t.Kind(lo) != css.Ident || sh.Nodes[n].Block == css.None {
		return
	}
	name := t.Value(lo)
	if len(name) < 3 || !strings.HasPrefix(name, "--") {
		return
	}
	r := &ptRule{set: b.set, layer: layer, order: len(b.set.pts)}
	r.Name, r.Origin = name, b.set.origin
	for d := range sh.Children(n) {
		if sh.Nodes[d].Kind != css.NodeDeclaration {
			continue
		}
		dec, ok := style.FromNode(sh, d)
		if !ok || dec.Important || dec.Custom != "" || !positionTryAllowed(dec.Name()) {
			continue
		}
		if ex := dec.Expansion(); ex != nil {
			for _, l := range ex {
				r.Declarations = append(r.Declarations, PositionTryDeclaration{Property: l.Prop.Name(), Value: l.Text})
			}
			continue
		}
		r.Declarations = append(r.Declarations, PositionTryDeclaration{Property: dec.Name(), Value: dec.Text(), UsesVar: dec.HasVar()})
	}
	b.set.pts = append(b.set.pts, r)
}

// positionTryRules finds the winning rule of every name once, the way the
// keyframes rules are chosen.
func (e *engine) positionTryRules() map[string]*ptRule {
	e.ptOnce.Do(func() {
		type rank struct{ set, layer, order int }
		best := map[string]rank{}
		bestTree := map[int32]map[string]rank{}
		e.pt = map[string]*ptRule{}
		e.ptTree = map[int32]map[string]*ptRule{}
		for si, rs := range e.sets {
			for _, r := range rs.pts {
				k := rank{si, int(rs.layerRank(r.layer, false)), r.order}
				// Names are tree-scoped: each tree keeps its own winner too.
				if e.ptTree[rs.root] == nil {
					e.ptTree[rs.root] = map[string]*ptRule{}
					bestTree[rs.root] = map[string]rank{}
				}
				if old, ok := bestTree[rs.root][r.Name]; !ok || !(old.set > k.set || old.set == k.set && (old.layer > k.layer || old.layer == k.layer && old.order > k.order)) {
					bestTree[rs.root][r.Name] = k
					e.ptTree[rs.root][r.Name] = r
				}
				if old, ok := best[r.Name]; ok && (old.set > k.set || old.set == k.set && (old.layer > k.layer || old.layer == k.layer && old.order > k.order)) {
					continue
				}
				best[r.Name] = k
				e.pt[r.Name] = r
			}
		}
		for _, m := range e.ptTree {
			for _, r := range m {
				r.Layer = r.layer.path()
			}
		}
	})
	return e.pt
}

// PositionTry returns the @position-try rule the name (a dashed identifier,
// "--below") refers to: the winning rule among every rule the style sources
// hold, those inside @media, @supports and @layer included when they apply.
// The later rule of a name wins within an origin and layer, an unlayered rule
// beats a layered one, and the author origin beats the user origin. It reports
// false when no rule has the name. The result is shared; do not change it.
func (s *Styles) PositionTry(name string) (*PositionTryRule, bool) {
	if !s.ok() {
		return nil, false
	}
	r, ok := s.eng.positionTryRules()[name]
	if !ok {
		return nil, false
	}
	return &r.PositionTryRule, true
}

// PositionTryFor returns the @position-try rule that name, an entry of element
// n's position-try-fallbacks (or of the position-try shorthand), refers to.
// Names are tree-scoped (CSS Anchor Positioning 1, section 6.4 with CSS
// Scoping 1, section 3.5): the lookup starts in the tree of the declaration
// that gave n its position-try-fallbacks (see [Styles.ReferenceTree]) and
// moves outwards through the trees of the shadow hosts to the document, so a
// name set by an outer rule through ::part() or on a shadow host finds the
// outer tree's rule, and one set inside a shadow tree finds that tree's rule
// first, whatever the order of the rules. Within a tree the winner is chosen
// as for [Styles.PositionTry]. It reports false when no tree on the way has
// the name. The result is shared; do not change it.
func (s *Styles) PositionTryFor(n Node, name string) (*PositionTryRule, bool) {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil, false
	}
	root := s.treeRoot(s.ReferenceTree(n, "position-try-fallbacks"))
	s.eng.positionTryRules()
	d := s.doc
	for hops := 0; hops < maxShadowHops; hops++ {
		if r, ok := s.eng.ptTree[root][name]; ok {
			return &r.PositionTryRule, true
		}
		if root < 0 {
			return nil, false
		}
		root, _ = s.shadowPlace(d.nodes[root].aux)
	}
	return nil, false
}
