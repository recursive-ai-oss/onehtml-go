package onehtml

import (
	"bytes"
	"strings"

	"recursiveai.org/go/onehtml/internal/atom"
	"recursiveai.org/go/onehtml/internal/selector"
)

var (
	atomID    = atom.LookupString("id")
	atomClass = atom.LookupString("class")
)

// slowAfter is how much matching work one matcher does before it starts to
// keep caches. Small queries never pay for them; a large document soon does.
const slowAfter = 2048

// listKey is one question asked of a list that nested rules share.
type listKey struct {
	l                   *cList
	id, scope, treeRoot int32
}

// memoKey is one question about element id: what says whether it is asked of
// the elements above id, of its earlier siblings, or of the search of :has().
type memoKey struct {
	c                   *cCompound
	id, scope, treeRoot int32
	what                uint8
}

const (
	memoUp uint8 = iota
	memoBefore
	memoHas
	memoHasAfter
	memoHasBelow
)

// maxMemo is how many answers a matcher holds before it starts over.
const maxMemo = 1 << 20

// matcher holds the state of matching against one document. Nothing here
// recurses on the depth of the document: ancestors and siblings are walked
// with loops, and the only recursion follows the selector, whose size the
// parser limits.
type matcher struct {
	d        *Document
	cfg      *queryConfig
	scope    int32
	quirks   bool
	work     int
	slow     bool
	memo     map[memoKey]bool
	ofPos    map[ofKey]map[int32]int32
	ofCount  int
	pos      *posCache
	fastHas  map[*cComplex][]uint8
	target   int32
	targetOK bool
	facts    *htmlFacts
	// treeRoot is the shadow root whose style sheet the selector comes from,
	// or -1. Inside that tree the shadow host takes the place of the root: it
	// is the parent of the root's children, and only the host forms
	// (:host, :host(), :host-context()) can match it.
	treeRoot int32
	// lists remembers the answers of the lists that have keep set, without
	// which a list referred to twice at each level of nesting is read twice as
	// often at each level.
	lists map[listKey]bool
	// keep holds memo and lists from one element to the next. It is set where
	// the document cannot change while the matcher is in use.
	keep bool
	// classSets holds the class names of elements with very long class
	// attributes, which are not read through again for every selector.
	classSets map[int32]map[string]bool
}

func (m *matcher) bind(d *Document, cfg *queryConfig) {
	if m.d == d && m.cfg == cfg {
		return
	}
	*m = matcher{d: d, cfg: cfg, scope: -1, quirks: d.quirks == Quirks, treeRoot: -1, keep: m.keep}
	if cfg.hasScope {
		if cfg.scope.doc == d {
			switch cfg.scope.rec().kind {
			case ElementNode:
				m.scope = cfg.scope.id
			case DocumentNode:
				if de := d.DocumentElement(); de.Valid() {
					m.scope = de.id
				}
			}
		}
	} else if de := d.DocumentElement(); de.Valid() {
		m.scope = de.id
	}
}

// top matches one complex selector against element id.
func (m *matcher) top(c *cComplex, id int32) bool {
	if c.never {
		return false
	}
	if !m.keep || len(m.memo)+len(m.lists) > maxMemo {
		if !m.keep {
			m.ofPos, m.ofCount = nil, 0
			m.classSets = nil
		}
		// Clearing a large map costs its size every time after.
		if len(m.memo) > 1024 {
			m.memo = nil
		} else {
			clear(m.memo)
		}
		if len(m.lists) > 1024 {
			m.lists = nil
		} else {
			clear(m.lists)
		}
	}
	return m.complex(c, len(c.comps)-1, id)
}

func (m *matcher) list(l *cList, id int32) bool {
	if !l.keep {
		return m.anyOf(l, id)
	}
	k := listKey{l, id, m.scope, m.treeRoot}
	if v, ok := m.lists[k]; ok {
		return v
	}
	v := m.anyOf(l, id)
	if m.lists == nil {
		m.lists = map[listKey]bool{}
	}
	m.lists[k] = v
	return v
}

func (m *matcher) anyOf(l *cList, id int32) bool {
	if l.index != nil {
		return m.anyIndexed(l, id)
	}
	return m.anyItem(l.items, id)
}

func (m *matcher) remember(k memoKey, v bool) {
	if m.memo == nil {
		m.memo = make(map[memoKey]bool)
	}
	m.memo[k] = v
}

// complex matches compounds [0, i] of c with the last of them on element id,
// working right to left. The recursion is as deep as the selector is long.
func (m *matcher) complex(c *cComplex, i int, id int32) bool {
	if !m.compound(&c.comps[i], id) {
		return false
	}
	if i == 0 {
		return true
	}
	nodes := m.d.nodes
	switch c.comps[i].comb {
	case selector.CombChild:
		p := nodes[id].parent
		if p >= 0 && p == m.treeRoot {
			return m.hostAncestor(c, i-1, nodes[p].aux)
		}
		return p >= 0 && nodes[p].kind == ElementNode && m.complex(c, i-1, p)
	case selector.CombDescendant:
		p := nodes[id].parent
		if i == 1 {
			// The common case, a short climb for one compound, kept tight.
			for n := 0; n < plainSteps && p >= 0 && nodes[p].kind == ElementNode; n, p = n+1, nodes[p].parent {
				if m.compound(&c.comps[0], p) {
					return true
				}
			}
		}
		return m.reaches(c, i-1, p, memoUp)
	case selector.CombNextSibling:
		for s := nodes[id].prev; s >= 0; s = nodes[s].prev {
			if nodes[s].kind == ElementNode {
				return m.complex(c, i-1, s)
			}
		}
	case selector.CombSubsequentSibling:
		return m.reaches(c, i-1, nodes[id].prev, memoBefore)
	}
	return false
}

// plainSteps is how far reaches walks for a single compound before it looks
// for what an earlier element found out: shallow documents never do.
const plainSteps = 32

// memoPerNode is the matching work, per node of the document, after which
// reaches remembers short walks too.
const memoPerNode = 8

// reaches reports whether compounds [0, i] of c match x or an element above it
// (memoUp), or x or an element sibling before it (memoBefore). In slow mode
// every element passed remembers the answer, so that the elements of a
// document walk past each other a bounded number of times, however deep or
// wide it is and however many combinators the selector has.
func (m *matcher) reaches(c *cComplex, i int, x int32, what uint8) bool {
	nodes := m.d.nodes
	pre := c.comps[i].canon
	scope, root := m.scope, m.treeRoot
	var buf [16]int32
	trail := buf[:0]
	found, known := false, false
	// Remembering costs more than it saves while the walks of the document are
	// short: it starts once they add up to many times its size.
	long := m.work > memoPerNode*len(nodes)
	for steps := 0; x >= 0; {
		next := nodes[x].prev
		if what == memoUp {
			if nodes[x].kind != ElementNode {
				break
			}
			next = nodes[x].parent
		} else if nodes[x].kind != ElementNode {
			x = next
			continue
		} else {
			m.work++
		}
		if m.slow && (long || steps >= plainSteps) {
			if v, ok := m.memo[memoKey{pre, x, scope, root, what}]; ok {
				found, known = v, true
				break
			}
			trail = append(trail, x)
		}
		if m.complex(c, i, x) {
			found = true
			break
		}
		steps++
		x = next
	}
	if what == memoUp && !found && !known && x >= 0 && x == root {
		found = m.hostAncestor(c, i, nodes[x].aux)
	}
	for _, t := range trail {
		m.remember(memoKey{pre, t, scope, root, what}, found)
	}
	return found
}

// rel matches the relative selector c from compound i on, looking for
// elements related to anchor by the combinator of compound i. It is :has()'s
// forward search.
func (m *matcher) rel(c *cComplex, i int, anchor int32) bool {
	nodes := m.d.nodes
	switch c.comps[i].comb {
	case selector.CombChild:
		for x := nodes[anchor].first; x >= 0; x = nodes[x].next {
			if nodes[x].kind == ElementNode && m.relTry(c, i, x) {
				return true
			}
		}
	case selector.CombNextSibling:
		for x := nodes[anchor].next; x >= 0; x = nodes[x].next {
			if nodes[x].kind == ElementNode {
				return m.relTry(c, i, x)
			}
		}
	case selector.CombSubsequentSibling:
		return m.relAfter(c, i, nodes[anchor].next)
	default: // descendant
		if m.slow {
			return m.relBelow(c, i, anchor)
		}
		x := nodes[anchor].first
		for x >= 0 {
			if nodes[x].kind == ElementNode {
				m.work++
				if m.relTry(c, i, x) {
					return true
				}
			}
			if f := nodes[x].first; f >= 0 {
				x = f
				continue
			}
			for x >= 0 && x != anchor && nodes[x].next < 0 {
				x = nodes[x].parent
			}
			if x < 0 || x == anchor {
				break
			}
			x = nodes[x].next
		}
	}
	return false
}

// relAfter reports whether relTry holds for x or a later sibling of it, and
// remembers that of each it passes: the anchors of a long list of siblings
// otherwise each read the rest of it.
func (m *matcher) relAfter(c *cComplex, i int, x int32) bool {
	nodes := m.d.nodes
	k := memoKey{&c.comps[i], 0, m.scope, m.treeRoot, memoHasAfter}
	var buf [16]int32
	trail := buf[:0]
	found := false
	// A lone compound is answered for all elements at once from here on (see
	// hasFast), so there is nothing to remember for it.
	keep := c.fast == fastNone || c.scoped
	for ; x >= 0; x = nodes[x].next {
		if nodes[x].kind != ElementNode {
			continue
		}
		m.work++
		if m.slow && keep {
			k.id = x
			if v, ok := m.memo[k]; ok {
				found = v
				break
			}
			trail = append(trail, x)
		}
		if m.relTry(c, i, x) {
			found = true
			break
		}
	}
	for _, t := range trail {
		k.id = t
		m.remember(k, found)
	}
	return found
}

// relBelow reports whether relTry holds for a descendant of anchor. An element
// remembers whether it or something below it did, and is not entered again.
func (m *matcher) relBelow(c *cComplex, i int, anchor int32) bool {
	nodes := m.d.nodes
	k := memoKey{&c.comps[i], 0, m.scope, m.treeRoot, memoHasBelow}
	for x := nodes[anchor].first; x >= 0; {
		if nodes[x].kind == ElementNode {
			m.work++
			k.id = x
			found, known := m.memo[k]
			if !known && m.relTry(c, i, x) {
				found = true
			}
			if found {
				for p := x; p >= 0 && p != anchor; p = nodes[p].parent {
					k.id = p
					m.remember(k, true)
				}
				return true
			}
			if !known && nodes[x].first >= 0 {
				x = nodes[x].first
				continue
			}
			k.id = x
			m.remember(k, false)
		}
		// Up to the next element not yet read; one left behind held nothing.
		for nodes[x].next < 0 {
			if x = nodes[x].parent; x < 0 || x == anchor {
				return false
			}
			k.id = x
			m.remember(k, false)
		}
		x = nodes[x].next
	}
	return false
}

func (m *matcher) relTry(c *cComplex, i int, x int32) bool {
	k := memoKey{&c.comps[i], x, m.scope, m.treeRoot, memoHas}
	again := m.slow && c.comps[i].again
	if again {
		if _, failed := m.memo[k]; failed {
			return false
		}
	}
	if !m.compound(&c.comps[i], x) {
		return false
	}
	if i == len(c.comps)-1 || m.rel(c, i+1, x) {
		return true
	}
	if again {
		m.remember(k, false)
	}
	return false
}

func (m *matcher) has(s *cSimple, id int32) bool {
	for _, c := range s.sub.items {
		if c.never {
			continue
		}
		if c.fast != fastNone && !c.scoped {
			m.work += 4
			if m.slow {
				if m.hasFast(c)[id]&1 != 0 {
					return true
				}
				continue
			}
		}
		if m.rel(c, 0, id) {
			return true
		}
	}
	return false
}

// hasFast computes, for every node at once, whether a descendant (or a later
// sibling) matches the single compound of c. :has() of such a selector would
// otherwise rescan a subtree for every element, which is quadratic on deep
// or wide documents.
func (m *matcher) hasFast(c *cComplex) []uint8 {
	if arr, ok := m.fastHas[c]; ok {
		return arr
	}
	nodes := m.d.nodes
	arr := make([]uint8, len(nodes))
	// Preorder of every tree in the arena (the document, template contents,
	// detached subtrees); children come after their parents, so the reverse is
	// a valid bottom-up order.
	order := make([]int32, 0, len(nodes))
	var stack []int32
	for r := range nodes {
		if nodes[r].parent >= 0 {
			continue
		}
		stack = append(stack[:0], int32(r))
		for len(stack) > 0 {
			x := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			order = append(order, x)
			for ch := nodes[x].last; ch >= 0; ch = nodes[ch].prev {
				stack = append(stack, ch)
			}
		}
	}
	comp := &c.comps[0]
	for k := len(order) - 1; k >= 0; k-- {
		x := order[k]
		if nodes[x].kind != ElementNode {
			continue
		}
		if !(m.compound(comp, x) || arr[x]&1 != 0) {
			continue
		}
		if c.fast == fastDesc {
			if p := nodes[x].parent; p >= 0 {
				arr[p] |= 1
			}
			continue
		}
		for p := nodes[x].prev; p >= 0; p = nodes[p].prev {
			if nodes[p].kind == ElementNode {
				arr[p] |= 1
				break
			}
		}
	}
	if m.fastHas == nil {
		m.fastHas = make(map[*cComplex][]uint8)
	}
	m.fastHas[c] = arr
	return arr
}

func (m *matcher) compound(c *cCompound, id int32) bool {
	m.work++
	if m.work > slowAfter {
		m.slow = true
	}
	if m.treeRoot >= 0 && id == m.d.nodes[m.treeRoot].aux {
		return m.featureless(c, id)
	}
	for i := range c.simples {
		if !m.simple(&c.simples[i], id) {
			return false
		}
	}
	return true
}

func (m *matcher) simple(s *cSimple, id int32) bool {
	d := m.d
	r := &d.nodes[id]
	switch s.Kind {
	case selector.KindUniversal:
		return m.nsMatches(s, r.ns)
	case selector.KindType:
		want, wa := s.Name, s.atom
		// Type selectors fold case only for HTML elements of an HTML
		// document; in an XML document names compare exactly (Selectors 4
		// section 5.1, Namespaces and document languages).
		if r.ns == HTML && !d.xml {
			want, wa = s.lname, s.latom
		}
		if wa != 0 {
			if r.name != wa {
				return false
			}
		} else if r.name < atom.Count || d.atomString(r.name) != want {
			return false
		}
		return m.nsMatches(s, r.ns)
	case selector.KindID:
		v, ok := m.attrByName(r, atomID, "id")
		if !ok {
			return false
		}
		if m.quirks {
			return eqBytes(v, s.lname, true)
		}
		return eqBytes(v, s.Name, false)
	case selector.KindClass:
		v, ok := m.attrByName(r, atomClass, "class")
		if !ok {
			return false
		}
		name := s.Name
		if m.quirks {
			name = s.lname
		}
		if len(v) > longClassList {
			return m.classSet(id, v)[name]
		}
		return m.hasClass(v, name)
	case selector.KindAttribute:
		return m.attribute(s, r)
	case selector.KindNesting:
		return id == m.scope
	case selector.KindPseudoClass:
		return m.pseudo(s, id)
	}
	return false
}

func (m *matcher) nsMatches(s *cSimple, ns Namespace) bool {
	switch s.NSKind {
	case selector.NSDefault:
		return s.NS == "" || ns.URI() == s.NS
	case selector.NSAny:
		return true
	case selector.NSNone:
		return ns == NoNamespace
	}
	return ns.URI() == s.NS
}

// attrByName finds the no-namespace attribute with the given name. a is the
// name's static atom, or 0.
func (m *matcher) attrByName(r *node, a atom.Atom, name string) ([]byte, bool) {
	d := m.d
	for i := int32(0); i < int32(r.nattr); i++ {
		at := &d.attrs[r.attr+i]
		if at.ns != NoNamespace {
			continue
		}
		if a != 0 {
			if at.name != a {
				continue
			}
		} else if at.name < atom.Count || d.atomString(at.name) != name {
			continue
		}
		return d.strBytes(at.value), true
	}
	return nil, false
}

func (m *matcher) hasClass(v []byte, name string) bool {
	for i := 0; i < len(v); {
		for i < len(v) && isASCIISpace(v[i]) {
			i++
		}
		j := i
		for j < len(v) && !isASCIISpace(v[j]) {
			j++
		}
		if j > i {
			if eqBytes(v[i:j], name, m.quirks) {
				return true
			}
		}
		i = j
	}
	return false
}

// longClassList is the length of a class attribute from which its names are
// put in a set.
const longClassList = 512

func (m *matcher) classSet(id int32, v []byte) map[string]bool {
	if set, ok := m.classSets[id]; ok {
		return set
	}
	set := map[string]bool{}
	for i := 0; i < len(v); {
		for i < len(v) && isASCIISpace(v[i]) {
			i++
		}
		j := i
		for j < len(v) && !isASCIISpace(v[j]) {
			j++
		}
		if j > i {
			if m.quirks {
				set[asciiLowerString(string(v[i:j]))] = true
			} else {
				set[string(v[i:j])] = true
			}
		}
		i = j
	}
	if m.classSets == nil {
		m.classSets = map[int32]map[string]bool{}
	}
	m.classSets[id] = set
	return set
}

func isASCIISpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}

// htmlInsensitiveAttrs is the list of attributes whose values HTML compares
// ASCII case-insensitively in selectors (HTML, "Case-sensitivity of selectors").
var htmlInsensitiveAttrs = map[string]bool{
	"accept": true, "accept-charset": true, "align": true, "alink": true, "axis": true, "bgcolor": true,
	"charset": true, "checked": true, "clear": true, "codetype": true, "color": true, "compact": true,
	"declare": true, "defer": true, "dir": true, "direction": true, "disabled": true, "enctype": true,
	"face": true, "frame": true, "hreflang": true, "http-equiv": true, "lang": true, "language": true,
	"link": true, "media": true, "method": true, "multiple": true, "nohref": true, "noresize": true,
	"noshade": true, "nowrap": true, "readonly": true, "rel": true, "rev": true, "rules": true,
	"scope": true, "scrolling": true, "selected": true, "shape": true, "target": true, "text": true,
	"type": true, "valign": true, "valuetype": true, "vlink": true,
}

func (m *matcher) attribute(s *cSimple, r *node) bool {
	d := m.d
	html := r.ns == HTML && !d.xml
	want, wa := s.Name, s.atom
	if html {
		want, wa = s.lname, s.latom
	}
	for i := int32(0); i < int32(r.nattr); i++ {
		at := &d.attrs[r.attr+i]
		switch s.NSKind {
		case selector.NSDefault, selector.NSNone:
			if at.ns != NoNamespace {
				continue
			}
		case selector.NSNamed:
			if at.ns.URI() != s.NS {
				continue
			}
		}
		if wa != 0 && at.ns == NoNamespace {
			if at.name != wa {
				continue
			}
		} else {
			n := d.atomString(at.name)
			if at.ns != NoNamespace {
				n = localPart(n)
			}
			if n != want {
				continue
			}
		}
		if s.AttrOp == selector.AttrExists {
			return true
		}
		fold := false
		switch s.Case {
		case selector.CaseInsensitive:
			fold = true
		case selector.CaseDefault:
			fold = html && at.ns == NoNamespace && htmlInsensitiveAttrs[want]
		}
		if attrValueMatches(s, d.strBytes(at.value), fold) {
			return true
		}
	}
	return false
}

// localPart strips the prefix the parser keeps on namespaced foreign attributes.
func localPart(n string) string {
	if i := strings.IndexByte(n, ':'); i >= 0 {
		return n[i+1:]
	}
	return n
}

// eqBytes compares v with w, which must already be lower case when fold is
// set. Working on the bytes keeps the hot path from copying attribute values.
func eqBytes(v []byte, w string, fold bool) bool {
	if len(v) != len(w) {
		return false
	}
	for i := range v {
		c := v[i]
		if fold {
			c = lowerASCII(c)
		}
		if c != w[i] {
			return false
		}
	}
	return true
}

// attrValueMatches applies the attribute matcher of s to a value; with fold
// set the comparison is ASCII case-insensitive.
func attrValueMatches(s *cSimple, v []byte, fold bool) bool {
	w := s.Value
	if fold {
		w = s.lvalue
	}
	switch s.AttrOp {
	case selector.AttrEquals:
		return eqBytes(v, w, fold)
	case selector.AttrIncludes:
		if w == "" {
			return false
		}
		for i := 0; i < len(w); i++ {
			if isASCIISpace(w[i]) {
				return false
			}
		}
		for i := 0; i < len(v); {
			for i < len(v) && isASCIISpace(v[i]) {
				i++
			}
			j := i
			for j < len(v) && !isASCIISpace(v[j]) {
				j++
			}
			if j > i && eqBytes(v[i:j], w, fold) {
				return true
			}
			i = j
		}
		return false
	case selector.AttrDashMatch:
		return eqBytes(v, w, fold) || (len(v) > len(w) && eqBytes(v[:len(w)], w, fold) && v[len(w)] == '-')
	case selector.AttrPrefix:
		return w != "" && len(v) >= len(w) && eqBytes(v[:len(w)], w, fold)
	case selector.AttrSuffix:
		return w != "" && len(v) >= len(w) && eqBytes(v[len(v)-len(w):], w, fold)
	case selector.AttrSubstring:
		if w == "" {
			return false
		}
		// A long value is searched in time linear in its length, whatever it and
		// the selector repeat.
		if len(v) > 64 {
			if fold {
				low := make([]byte, len(v))
				for i, c := range v {
					low[i] = lowerASCII(c)
				}
				v = low
			}
			return bytes.Contains(v, []byte(w))
		}
		for i := 0; i+len(w) <= len(v); i++ {
			if eqBytes(v[i:i+len(w)], w, fold) {
				return true
			}
		}
	}
	return false
}
