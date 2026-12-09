package accessibility

import "recursiveai.org/go/onehtml"

// Ancestor questions (the language in force, how many lists enclose an item)
// are asked of every node, and each answer is the parent's plus at most one
// step. Walking up per node costs the depth of the page, which is quadratic
// on a deep one; these walk up only to the first answered ancestor and fill
// in every element on the way.

// langOfDOM returns the lang attribute in force at a DOM node: the nearest
// ancestor-or-self's, trimmed, and whether it is non-empty. An element that
// states an empty lang resets the language.
func (t *AXTree) langOfDOM(n onehtml.Node) (string, bool) {
	for n.Valid() && !n.IsElement() {
		n = parentOf(n)
	}
	if !n.Valid() {
		return "", false
	}
	if t.langDone == nil {
		t.langDone = make([]bool, t.doc.Len())
		t.langVal = make([]string, t.doc.Len())
	}
	var path []int
	val := ""
	for p := n; p.IsElement(); p = parentOf(p) {
		if t.langDone[p.Index()] {
			val = t.langVal[p.Index()]
			break
		}
		path = append(path, p.Index())
		if v, ok := p.Get("lang"); ok {
			val = trimSpace(v)
			break
		}
	}
	for _, i := range path {
		t.langDone[i], t.langVal[i] = true, val
	}
	return val, val != ""
}

// enclosing counts the ancestors of n for which match is true. kind picks
// the memo: 0 for lists, 1 for groups.
func (t *AXTree) enclosing(n onehtml.Node, kind int, match func(onehtml.Node) bool) int {
	if t.encl[kind] == nil {
		t.encl[kind] = make([]int32, t.doc.Len()) // count+1; 0 is unknown
	}
	memo := t.encl[kind]
	var path []onehtml.Node
	count := 0
	for p := n; p.IsElement(); p = parentOf(p) {
		if m := memo[p.Index()]; m != 0 {
			count = int(m) - 1
			if match(p) {
				count++
			}
			break
		}
		path = append(path, p)
	}
	// path[0] is n itself; the count for an element covers its proper ancestors.
	for i := len(path) - 1; i >= 0; i-- {
		memo[path[i].Index()] = int32(count + 1)
		if match(path[i]) {
			count++
		}
	}
	return int(memo[n.Index()]) - 1
}

// inGridRole reports whether the element is inside a grid or tree grid.
func (t *AXTree) inGridRole(n onehtml.Node) bool {
	return t.enclosing(n, 2, func(p onehtml.Node) bool {
		switch t.roles[p.Index()].role {
		case "grid", "treegrid":
			return true
		}
		return false
	}) > 0
}
