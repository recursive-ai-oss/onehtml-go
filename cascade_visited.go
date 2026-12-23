package onehtml

// ScrollButton names one scroll button: the ::scroll-button() of an element
// in a direction (CSS Overflow 5 section 3.4).
type ScrollButton struct {
	// Element is the scroll container the button belongs to.
	Element Node
	// Direction is the button's direction as written in ::scroll-button(): up,
	// down, left, right, block-start, block-end, inline-start, inline-end,
	// prev or next, in any letter case. A button also counts as named when
	// the same direction is named in the other vocabulary (up and block-start
	// under a horizontal writing mode). "*" names every direction.
	Direction string
}

// VisitedColorProperties are the properties whose value may differ in
// [Styles.VisitedStyle] from the one [Styles.ComputedStyle] gives (Selectors
// 4, section 6.1, privacy): the colours. A renderer paints a visited link
// with these from the visited style and everything else from the ordinary
// one, so that nothing but a colour tells that a link was visited.
var VisitedColorProperties = []string{
	"color", "background-color", "border-top-color", "border-right-color",
	"border-bottom-color", "border-left-color", "outline-color", "column-rule-color",
	"text-decoration-color", "text-emphasis-color", "caret-color", "fill", "stroke",
	"-webkit-text-fill-color", "-webkit-text-stroke-color",
}

// VisitedStyle returns the style n paints with when it, or a link above it,
// is one of [ContextLists.Visited]: in it :visited matches the visited links
// and :link the other links, and what a link sets is inherited by the elements
// inside it. Read only [VisitedColorProperties] from it; every other property
// is the one [Styles.ComputedStyle] gives, as a page must not see whether a
// link was visited.
//
// With no visited links in the context it is [Styles.ComputedStyle]. It
// returns nil for a node that is not an element of the document.
func (s *Styles) VisitedStyle(n Node) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	if len(s.ctx.lists().Visited) == 0 || s.visitedPass {
		return s.ComputedStyle(n)
	}
	s.visitedOnce.Do(func() {
		v := newStyles(s.doc, s.ctx, s.eng)
		v.visitedPass = true
		s.visited = v
	})
	return s.visited.ComputedStyle(n)
}

// VisitedPseudoStyle returns the style the pseudo-element kind of n paints
// with when n, or a link above it, is one of [ContextLists.Visited]: the
// pseudo-element counterpart of [Styles.VisitedStyle]. A rule such as
// a:visited::before { color: red } applies to it, and it inherits from the
// visited style of its element. kind is as for [Styles.PseudoStyle], and
// the result is nil in the same cases. Read only [VisitedColorProperties]
// from it (Selectors 4, section 6.1); every other property is the one
// PseudoStyle gives.
//
// With no visited links in the context it is [Styles.PseudoStyle]. It
// returns nil for a node that is not an element of the document.
func (s *Styles) VisitedPseudoStyle(n Node, kind string) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	if len(s.ctx.lists().Visited) == 0 || s.visitedPass {
		return s.PseudoStyle(n, kind)
	}
	s.visitedOnce.Do(func() {
		v := newStyles(s.doc, s.ctx, s.eng)
		v.visitedPass = true
		s.visited = v
	})
	return s.visited.PseudoStyle(n, kind)
}
