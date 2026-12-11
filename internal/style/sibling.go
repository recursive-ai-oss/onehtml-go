package style

import "recursiveai.org/go/onehtml/internal/css"

// Tree counting functions (CSS Values 5 section 7): sibling-index() and
// sibling-count() are integers that depend on the element's place among its
// siblings, so a declaration holding one is substituted per element, like
// attr(), and a style that read one is not shared between elements with
// different places.

// SiblingFunc gives an element's 1-based index among its sibling elements and
// the number of sibling elements, itself included.
type SiblingFunc func() (index, count int)

// isSiblingFn reports whether name is sibling-index or sibling-count.
func isSiblingFn(name string) bool {
	return asciiEq(name, "sibling-index") || asciiEq(name, "sibling-count")
}

// scanSibling records that the range holds a tree counting function.
func (d *Declaration) scanSibling(t *css.Tokens, lo, hi int) {
	for i := lo; i < hi; i++ {
		if t.Kind(i) == css.Function && isSiblingFn(t.Value(i)) {
			d.usesSibling = true
			return
		}
	}
}

// UsesSibling reports whether any declaration holds sibling-index() or
// sibling-count().
func UsesSibling(decls []*Declaration) bool {
	for _, d := range decls {
		if d.usesSibling {
			return true
		}
	}
	return false
}

// siblings is the element's place among its siblings: an element with no tree
// to ask is alone.
func (s *Style) siblings() (index, count int) {
	if s != nil && s.el != nil && s.el.Siblings != nil {
		return s.el.Siblings()
	}
	return 1, 1
}

// siblingArgsEmpty reports whether the function at i has no arguments.
func siblingArgsEmpty(t *css.Tokens, i int) bool {
	lo, hi := t.Inner(i)
	return t.SkipWS(lo, hi) >= hi
}
