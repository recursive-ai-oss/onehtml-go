package onehtml

import "slices"

// Several rules look down the stack of open elements for the first element
// that decides them: the one they name, or a boundary. A page can nest
// thousands of elements and then ask again with every tag, so a long look is
// remembered, and the next one reads only what was pushed since.

// shortScan is how far a look goes before it is worth remembering. It is a
// variable for the tests.
var shortScan = 32

type scanRule uint8

const (
	scanScope      scanRule = iota // an HTML element named x, or a scope boundary
	scanScopeSet                   // a member of a set, or a scope boundary
	scanNode                       // the node x, or a scope boundary
	scanAnyEnd                     // an element the end tag names, or a special one
	scanListItem                   // an li, dd or dt, or what stops the look for one
	scanForeign                    // an element the end tag names, or an HTML one
	scanReset                      // an element that decides the insertion mode
	scanNotBodyEOF                 // an element that may not be open at the end of a body
	scanFoster                     // a table or a template
)

type scanKey struct {
	rule scanRule
	k    scopeKind
	x    int32
	name string
}

// scanSeen says that in the stack as it was after change seq, the look from
// height stopped at index at (-1 for nowhere).
type scanSeen struct {
	seq        uint64
	height, at int
}

// stackChange is a change to the stack at index low or above.
type stackChange struct {
	seq uint64
	low int
}

type stackMemo struct {
	seen map[scanKey][]scanSeen
	// changes holds, with rising seq and low, the changes that no later one
	// reaches under.
	changes []stackChange
	seq     uint64
	read    int // elements the remembered looks have read, for the tests
}

// stackChanged records that the stack differs from index i up. Pushes need no
// record: a look reads what is above the height it remembers anyway, and what
// was popped before them has been recorded.
func (p *parser) stackChanged(i int) {
	m := p.memo
	if m == nil {
		return
	}
	n := len(m.changes)
	for n > 0 && m.changes[n-1].low >= i {
		n--
	}
	m.seq++
	m.changes = append(m.changes[:n], stackChange{m.seq, i})
}

// unchanged returns how much of the stack that s saw is still as it was.
func (m *stackMemo) unchanged(s scanSeen) int {
	i, _ := slices.BinarySearchFunc(m.changes, s.seq+1, func(c stackChange, seq uint64) int {
		if c.seq < seq {
			return -1
		}
		if c.seq > seq {
			return 1
		}
		return 0
	})
	if i < len(m.changes) {
		return min(s.height, m.changes[i].low)
	}
	return s.height
}

// scan returns the highest index below top of the stack of open elements whose
// element stops reports, or -1. key names the question: stops must depend only
// on it and on the element's namespace and name (or identity).
func (p *parser) scan(key scanKey, top int, stops func(n int32) bool) int {
	i := top - 1
	for ; i >= 0 && i >= top-shortScan; i-- {
		if stops(p.stack[i]) {
			return i
		}
	}
	if i < 0 {
		return -1
	}
	return p.scanRemembered(key, top, i, stops)
}

func (p *parser) scanRemembered(key scanKey, top, i int, stops func(n int32) bool) int {
	m := p.memo
	if m == nil {
		m = &stackMemo{seen: map[scanKey][]scanSeen{}}
		p.memo = m
	}
	// The answers are kept with rising indexes; drop those whose element is
	// gone, or lies above what this look is about.
	list := m.seen[key]
	floor := 0
	for len(list) > 0 {
		s := list[len(list)-1]
		h := min(m.unchanged(s), top)
		if s.at < h {
			floor = h
			break
		}
		list = list[:len(list)-1]
	}
	for ; i >= floor; i-- {
		m.read++
		if stops(p.stack[i]) {
			m.seen[key] = append(list, scanSeen{m.seq, top, i})
			return i
		}
	}
	if len(list) == 0 {
		m.seen[key] = append(list, scanSeen{m.seq, top, -1})
		return -1
	}
	s := &list[len(list)-1]
	s.seq, s.height = m.seq, top
	m.seen[key] = list
	return s.at
}
