package accessibility

import (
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
	if n.t != nil && n.t.lazy && r != &noNode {
		n.t.fill(n.id)
	}
	return r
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
	t.work = 0 // each node has its own budget; see lazyWorkPerNode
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
	t.work = 0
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
	if !t.lazy || t.setsDone.Load() {
		return
	}
	t.lz.Lock()
	defer t.lz.Unlock()
	t.setsLocked()
}

// ensureGrid makes the table facts of a lazy tree.
func (t *AXTree) ensureGrid() {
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
	if !t.lazy || t.allDone.Load() {
		return
	}
	t.lz.Lock()
	defer t.lz.Unlock()
	if t.allDone.Load() {
		return
	}
	t.mu.Lock()
	t.work = 0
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
