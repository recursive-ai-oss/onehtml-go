package accessibility

import (
	"slices"
	"strings"
	"sync/atomic"
)

// Lazy trees. A tree built lazily (see [WithLazyBuild]) holds the structure,
// hidden status and roles of the whole page, and works out the rest of a node
// when it is first read:
//
//   - name, description, value and properties, node by node;
//   - position in set and set size, for the whole tree at the first read of
//     one, since a node's place counts the members around it;
//   - the row and column facts of tables and grids, for the whole tree at the
//     first read of any node that states them, for the same reason.
//
// Each of these is made by the code a whole build runs, so a read gives what a
// whole build gives. Reads are safe from many goroutines: the first read of a
// node takes the tree's lock and later reads take none.

// full returns the node's record with its details made.
func (n Node) full() *axNode {
	r := n.rec()
	if n.t != nil && r != &noNode {
		if n.t.lazy {
			n.t.fill(n.id)
		}
		if n.t.pend.Load() && n.t.isGridNode(r) {
			n.t.settle()
		}
	}
	return r
}

// baseFull is full without the table facts, which may be stale or not made:
// a row, cell or table of a lazy tree whose facts are not made yet gets its
// other details only, and its details are made again, with the facts, at the
// first read of one. It serves the comparison of two trees that leaves
// positions out.
func (n Node) baseFull() *axNode {
	r := n.rec()
	if n.t != nil && n.t.lazy && r != &noNode {
		if n.t.isGridNode(r) && !n.t.gridDone.Load() {
			n.t.fillBase(n.id)
		} else {
			n.t.fill(n.id)
		}
	}
	return r
}

// fillBase makes the details of grid node i other than its table facts.
func (t *AXTree) fillBase(i int32) {
	if atomic.LoadUint32(&t.nodes[i].det) != 0 {
		return
	}
	t.lz.Lock()
	defer t.lz.Unlock()
	if t.gridDone.Load() || atomic.LoadUint32(&t.nodes[i].det) != 0 {
		return
	}
	t.mu.Lock()
	t.nextNode()
	t.detailsOf(int(i))
	t.mu.Unlock()
}

// isGridNode reports whether passGrid writes row and column facts to the node.
func (t *AXTree) isGridNode(ax *axNode) bool {
	return ax.kind == kElement && !ax.ignored && (isGridRole(ax.role) || ax.role == "row" || isCellRole(ax.role))
}

// fill makes the details of node i in a lazy tree.
func (t *AXTree) fill(i int32) {
	if atomic.LoadUint32(&t.nodes[i].det) != 0 {
		return
	}
	t.lz.Lock()
	defer t.lz.Unlock()
	t.fillLocked(i)
}

func (t *AXTree) fillLocked(i int32) {
	ax := &t.nodes[i]
	if atomic.LoadUint32(&ax.det) != 0 {
		return
	}
	if t.isGridNode(ax) {
		// A row or cell reads the facts of its whole table.
		t.gridLocked()
		return
	}
	t.mu.Lock()
	t.nextNode()
	t.detailsOf(int(i))
	t.mu.Unlock()
	atomic.StoreUint32(&ax.det, 1)
}

// gridLocked makes the details of every node a table fact is written to and
// then the facts. The caller holds lz.
func (t *AXTree) gridLocked() {
	if t.gridDone.Load() {
		return
	}
	t.mu.Lock()
	t.nextNode()
	for i := range t.nodes {
		if ax := &t.nodes[i]; t.isGridNode(ax) && atomic.LoadUint32(&ax.det) == 0 {
			t.detailsOf(i)
		}
	}
	t.mu.Unlock()
	t.passGrid()
	for i := range t.nodes {
		if ax := &t.nodes[i]; t.isGridNode(ax) {
			atomic.StoreUint32(&ax.det, 1)
		}
	}
	t.gridDone.Store(true)
}

func (t *AXTree) setsLocked() {
	if !t.setsDone.Load() {
		t.passSets(0, len(t.nodes))
		t.setsDone.Store(true)
	}
}

// ensureSets makes the set positions of a lazy tree.
func (t *AXTree) ensureSets() {
	if t.pend.Load() {
		t.settle()
	}
	if !t.lazy || t.setsDone.Load() {
		return
	}
	t.lz.Lock()
	defer t.lz.Unlock()
	t.setsLocked()
}

// ensureGrid makes the table facts of a lazy tree.
func (t *AXTree) ensureGrid() {
	if t.pend.Load() {
		t.settle()
	}
	if !t.lazy || t.gridDone.Load() {
		return
	}
	t.lz.Lock()
	defer t.lz.Unlock()
	t.gridLocked()
}

// fillAll makes everything a lazy tree has not made yet, in tree order as a
// whole build does, for the calls that read the whole tree.
func (t *AXTree) fillAll() {
	if t.pend.Load() {
		t.settle()
	}
	if !t.lazy || t.allDone.Load() {
		return
	}
	t.lz.Lock()
	defer t.lz.Unlock()
	if t.allDone.Load() {
		return
	}
	t.mu.Lock()
	t.nextNode()
	for i := range t.nodes {
		ax := &t.nodes[i]
		if atomic.LoadUint32(&ax.det) != 0 || t.isGridNode(ax) {
			continue
		}
		t.detailsOf(i)
		atomic.StoreUint32(&ax.det, 1)
	}
	t.mu.Unlock()
	t.gridLocked()
	t.setsLocked()
	t.allDone.Store(true)
}

// settle works out the positions in sets and the table facts a patch left
// for the first read: the subtree of each container and table it reached is
// numbered again as a whole build numbers it, and nothing else is touched.
func (t *AXTree) settle() {
	t.lz.Lock()
	defer t.lz.Unlock()
	if !t.pend.Load() {
		return
	}
	type span struct{ lo, hi int }
	spansOf := func(set map[int32]struct{}, from int) []span {
		var out []span
		for dom := range set {
			if dom < 0 || int(dom) >= len(t.byDOM) || t.byDOM[dom] < 0 {
				continue
			}
			id := int(t.byDOM[dom])
			out = append(out, span{id + from, int(t.subtreeEnd(int32(id)))})
		}
		slices.SortFunc(out, func(a, b span) int { return a.lo - b.lo })
		return out
	}
	last := 0
	for i, s := range spansOf(t.pendSets, 1) {
		if i > 0 && s.hi <= last {
			continue
		}
		// A node that stopped being an item must not keep its old place.
		for j := s.lo; j < s.hi; j++ {
			t.nodes[j].pos, t.nodes[j].size = 0, 0
		}
		t.passSets(s.lo, s.hi)
		last = s.hi
	}
	last = 0
	for i, s := range spansOf(t.pendGrid, 0) {
		if i > 0 && s.hi <= last {
			continue
		}
		for j := s.lo; j < s.hi; j++ {
			n := &t.nodes[j]
			n.props, _ = splitGrid(n.props)
		}
		t.passGridRange(int32(s.lo), int32(s.hi))
		last = s.hi
	}
	t.pendSets, t.pendGrid = nil, nil
	t.pend.Store(false)
}

// countersMayTakePart reports whether the content of any ::before or ::after
// of the page reads a CSS counter, in which case a name can depend on
// elements far from it and an edit anywhere may change it. A tree that has
// worked out every name knows from the names; a lazy one looks at the
// pseudo-elements once.
func (t *AXTree) countersMayTakePart() bool {
	t.counters.Do(func() {
		if t.styles == nil {
			return
		}
		root := t.doc.Root()
		for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
			if !n.IsElement() {
				continue
			}
			for _, which := range [...]string{"before", "after"} {
				if cs := t.styles.PseudoStyle(n, which); cs != nil && strings.Contains(cs.Get("content"), "counter") {
					t.countMay = true
					return
				}
			}
		}
	})
	return t.countMay
}

// nextNode counts the work of the node just made against the tree's limit: all
// the names of a tree share it, as in a whole build. The caller holds mu.
func (t *AXTree) nextNode() {
	t.spentBefore += t.work
	t.work = 0
}
