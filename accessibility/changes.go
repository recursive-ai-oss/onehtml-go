package accessibility

import (
	"slices"

	"recursiveai.org/go/onehtml"
)

// Changes says how one accessibility tree differs from another in the terms a
// bridge to an assistive-technology service applies them: nodes that appeared
// or went, nodes that moved to another parent, parents whose children
// changed, and nodes whose own facts changed. It is what [AXTree.Diff] says
// with the structure spelled out; a tree made by [AXTree.UpdateWithChanges]
// and one made by [AXTree.ChangesTo] on a fresh build give equal records.
//
// Nodes are matched as for [AXTree.Diff]. The trees are the full ones, with
// ignored nodes; a consumer that exposes the pruned tree lifts the children
// of ignored nodes itself.
//
// A change of position alone is not recorded. The position in set and set
// size of the members of a list, menu or tab list, and the row and column
// indexes, counts and spans of the rows and cells of a table or grid, move
// when a sibling comes, goes or moves; the records leave out a node whose
// only difference is of that kind, so a row added to a list of 100,000 is one
// added node and one changed child list, not 100,000 changed nodes. A bridge
// reads positions from the nodes ([Node.Position], [Node.Grid]); the first
// read in an updated tree works out the sets and tables the edit reached,
// and later reads are lookups. A node that changed in another way, or is
// new, is reported with everything that differs, positions included.
// [AXTree.Diff] is unchanged and lists every difference.
type Changes struct {
	// Added are the later tree's unmatched nodes and Removed the earlier
	// tree's, in tree order, every node of an added or removed subtree.
	Added, Removed []Node
	// AddedRoots and RemovedRoots are the nodes of Added and Removed whose
	// parent is not itself added or removed.
	AddedRoots, RemovedRoots []Node
	// Moved lists matched nodes whose parent differs, in the later tree's
	// order.
	Moved []Move
	// ChildLists lists matched nodes whose children differ, in the later
	// tree's order.
	ChildLists []ChildListChange
	// Changed lists matched nodes whose properties differ, with the
	// properties [TreeDiff] names. A node that differs only in its position
	// in a set, set size or table facts is left out; one that differs in
	// anything else lists its changed positions too.
	Changed []NodeChange
	// Examined is the number of tree nodes the records were made from: all
	// of them for [AXTree.ChangesTo], the nodes an incremental update read
	// again for [AXTree.UpdateWithChanges].
	Examined int
}

// IsEmpty reports whether the trees do not differ.
func (c *Changes) IsEmpty() bool {
	return c == nil || len(c.Added) == 0 && len(c.Removed) == 0 && len(c.Moved) == 0 &&
		len(c.ChildLists) == 0 && len(c.Changed) == 0
}

// A Move is a node that kept its identity under another parent.
type Move struct {
	Before, After        Node // the node in the earlier and the later tree
	OldParent, NewParent Node // its parents in the two trees
}

// A ChildListChange is a node present in both trees whose children differ.
type ChildListChange struct {
	Before, After Node
	// Gained are the later tree's children that were not children of the
	// node before, and Lost the earlier tree's children that no longer are,
	// each in tree order.
	Gained, Lost []Node
	// Reordered is true when the children it kept are in another order.
	Reordered bool
}

// ChangesTo compares the receiver with a later tree of the same document or
// of an edited snapshot of it. cs, when given, is the change set between the
// two snapshots, as for [AXTree.Diff]. Either tree nil or empty counts as
// having no nodes.
func (t *AXTree) ChangesTo(later *AXTree, cs *onehtml.ChangeSet) *Changes {
	return changesBetween(t, later, textRemap(cs), false, false, nil, nil)
}

// UpdateWithChanges is [AXTree.Update] and the records of what changed. After
// an incremental update the records are made from the nodes that were read
// again alone; they equal [AXTree.ChangesTo] on the receiver and the result.
// Neither works out positions in sets or tables to make them (see [Changes]).
func (t *AXTree) UpdateWithChanges(cs *onehtml.ChangeSet, styles *onehtml.Styles) (*AXTree, *Changes, error) {
	nt, tr, err := t.updateWith(cs, styles)
	if err != nil {
		return nil, nil, err
	}
	if tr == nil {
		return nt, t.ChangesTo(nt, cs), nil
	}
	var a, b []int32
	for _, d := range tr.examined {
		if int(d) < len(t.byDOM) && t.byDOM[d] >= 0 {
			a = append(a, t.byDOM[d])
		}
		if int(d) < len(nt.byDOM) && nt.byDOM[d] >= 0 {
			b = append(b, nt.byDOM[d])
		}
	}
	slices.Sort(a)
	slices.Sort(b)
	return nt, changesBetween(t, nt, textRemap(cs), false, true, a, b), nil
}

// keyAt names a node across two trees (see nodeKey); remap renames the DOM
// nodes of an earlier tree into the later tree's numbering.
func (t *AXTree) keyAt(id int32, remap map[int32]int32) nodeKey {
	re := func(d int32) int32 {
		if v, ok := remap[d]; ok {
			return v
		}
		return d
	}
	n := &t.nodes[id]
	if n.dom >= 0 {
		return nodeKey{dom: re(n.dom)}
	}
	k := nodeKey{dom: -1, parent: -1}
	if n.parent >= 0 {
		p := &t.nodes[n.parent]
		k.parent = re(p.dom)
		for j, c := range p.kids {
			if c == id {
				k.ord = int32(j)
				break
			}
		}
	}
	return k
}

func (t *AXTree) idsOrAll(ids []int32, restricted bool) []int32 {
	if restricted || !t.ok() {
		return ids
	}
	all := make([]int32, len(t.nodes))
	for i := range all {
		all[i] = int32(i)
	}
	return all
}

// changesBetween compares a with b. A restricted comparison looks at the
// nodes candA of a and candB of b alone; it is exact when every other node
// is in both trees with the same facts and children.
func changesBetween(a, b *AXTree, remap map[int32]int32, positions, restricted bool, candA, candB []int32) *Changes {
	ca := a.idsOrAll(candA, restricted)
	cb := b.idsOrAll(candB, restricted)
	c := &Changes{Examined: len(ca) + len(cb)}
	oldByKey := make(map[nodeKey]int32, len(ca))
	for _, id := range ca {
		oldByKey[a.keyAt(id, remap)] = id
	}
	matchedOld := make(map[int32]bool, len(cb))
	type pair struct{ o, n int32 }
	var pairs []pair
	addedID := map[int32]bool{}
	for _, id := range cb {
		k := b.keyAt(id, nil)
		if o, ok := oldByKey[k]; ok {
			pairs = append(pairs, pair{o, id})
			matchedOld[o] = true
			continue
		}
		c.Added = append(c.Added, Node{b, id})
		addedID[id] = true
	}
	removedID := map[int32]bool{}
	for _, id := range ca {
		if !matchedOld[id] {
			c.Removed = append(c.Removed, Node{a, id})
			removedID[id] = true
		}
	}
	for _, n := range c.Added {
		if p := n.rec().parent; p < 0 || !addedID[p] {
			c.AddedRoots = append(c.AddedRoots, n)
		}
	}
	for _, n := range c.Removed {
		if p := n.rec().parent; p < 0 || !removedID[p] {
			c.RemovedRoots = append(c.RemovedRoots, n)
		}
	}
	for _, pr := range pairs {
		x, y := Node{a, pr.o}, Node{b, pr.n}
		props := diffProps(x, y, positions)
		if len(props) > 0 && !positions {
			// A node that changed otherwise is reported with everything that
			// differs, positions included.
			props = diffProps(x, y, true)
		}
		if len(props) > 0 {
			c.Changed = append(c.Changed, NodeChange{Old: x, New: y, Properties: props})
		}
		xr, yr := x.rec(), y.rec()
		var oldP, newP Node
		if xr.parent >= 0 {
			oldP = Node{a, xr.parent}
		}
		if yr.parent >= 0 {
			newP = Node{b, yr.parent}
		}
		if (xr.parent < 0) != (yr.parent < 0) || xr.parent >= 0 && a.keyAt(xr.parent, remap) != b.keyAt(yr.parent, nil) {
			c.Moved = append(c.Moved, Move{Before: x, After: y, OldParent: oldP, NewParent: newP})
		}
		if cl, ok := childListChange(a, b, x, y, remap); ok {
			c.ChildLists = append(c.ChildLists, cl)
		}
	}
	return c
}

// childListChange compares the children of two matched nodes by key.
func childListChange(a, b *AXTree, x, y Node, remap map[int32]int32) (ChildListChange, bool) {
	xk, yk := x.rec().kids, y.rec().kids
	oldKeys := make([]nodeKey, len(xk))
	inOld := make(map[nodeKey]bool, len(xk))
	for i, k := range xk {
		oldKeys[i] = a.keyAt(k, remap)
		inOld[oldKeys[i]] = true
	}
	newKeys := make([]nodeKey, len(yk))
	inNew := make(map[nodeKey]bool, len(yk))
	for i, k := range yk {
		newKeys[i] = b.keyAt(k, nil)
		inNew[newKeys[i]] = true
	}
	if slices.Equal(oldKeys, newKeys) {
		return ChildListChange{}, false
	}
	cl := ChildListChange{Before: x, After: y}
	var keptOld, keptNew []nodeKey
	for i, k := range newKeys {
		if inOld[k] {
			keptNew = append(keptNew, k)
		} else {
			cl.Gained = append(cl.Gained, Node{b, yk[i]})
		}
	}
	for i, k := range oldKeys {
		if inNew[k] {
			keptOld = append(keptOld, k)
		} else {
			cl.Lost = append(cl.Lost, Node{a, xk[i]})
		}
	}
	cl.Reordered = !slices.Equal(keptOld, keptNew)
	return cl, true
}
