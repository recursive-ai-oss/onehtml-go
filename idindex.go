package onehtml

import (
	"sync"
	"sync/atomic"
)

// The ID index answers getElementById (DOM Standard section 4.2.4: the first
// element in tree order whose id is the value) without walking the document.
// A document keeps one, built the first time a lookup asks for it. A commit
// hands the next snapshot a table derived from the last one when the edit
// adds, removes or moves no element that shares an ID with another, so a page
// that is edited and queried in turn does not pay a walk per edit.

// idCell is the index of one snapshot, shared by the snapshots an edit left
// alone as far as IDs go.
type idCell struct {
	once  sync.Once
	tab   *idTable
	built atomic.Bool
}

// idTable is an immutable ID table: either a whole one (parent nil) or the
// changes made on top of another (values below zero mean the ID is gone).
type idTable struct {
	parent *idTable
	depth  int
	m      map[string]int32
	// dups holds the IDs more than one element carries. It is that of the
	// whole table underneath and never changes in a delta, because a delta is
	// made only when no such ID is touched.
	dups map[string]struct{}
}

// maxIDDepth is how many deltas may stack before the next lookup after an
// edit rebuilds the table in one walk, which keeps a lookup's chain short.
const maxIDDepth = 24

func (t *idTable) get(id string) (int32, bool) {
	for ; t != nil; t = t.parent {
		if v, ok := t.m[id]; ok {
			return v, v >= 0
		}
	}
	return -1, false
}

// idTableOf walks the tree once, in tree order, for the first element of each
// ID.
func buildIDTable(d *Document) *idTable {
	t := &idTable{m: map[string]int32{}}
	for e := range d.Root().DescendantElements() {
		v, ok := e.Get("id")
		if !ok || v == "" {
			continue
		}
		if _, seen := t.m[v]; seen {
			if t.dups == nil {
				t.dups = map[string]struct{}{}
			}
			t.dups[v] = struct{}{}
			continue
		}
		t.m[v] = int32(e.id)
	}
	return t
}

// table returns the document's ID table, or nil when the document keeps none
// (a snapshot still being edited, whose tree is not final).
func (d *Document) idTab() *idTable {
	c := d.ids
	if c == nil {
		return nil
	}
	c.once.Do(func() { c.tab = buildIDTable(d); c.built.Store(true) })
	return c.tab
}

// elementIndexByID is ElementByID for the callers inside the package that
// work on arena indexes: it returns the first element carrying id, or -1.
func (d *Document) elementIndexByID(id string) int32 {
	if id == "" {
		return -1
	}
	if t := d.idTab(); t != nil {
		if v, ok := t.get(id); ok {
			return v
		}
		return -1
	}
	for e := range d.Root().DescendantElements() {
		if v, ok := e.Get("id"); ok && v == id {
			return e.id
		}
	}
	return -1
}

// deriveIDs makes the ID cell of the snapshot an edit published. When the old
// snapshot's table was never built, or the edit touches an ID that several
// elements share, or would make one, the new cell builds its own when first
// asked.
func deriveIDs(old, nw *Document, cs *ChangeSet) *idCell {
	oc := old.ids
	if oc == nil {
		return &idCell{}
	}
	if !oc.built.Load() {
		return &idCell{}
	}
	tab := oc.tab
	var gone, came []idEntry
	var moved []Node
	for _, ch := range cs.Changes {
		if ch.Kind&ChangeRemoved != 0 {
			gone = appendIDs(gone, ch.Node)
		}
		if ch.Kind&ChangeAdded != 0 {
			came = appendIDs(came, ch.Node)
		}
		if ch.Kind&ChangeMoved != 0 {
			moved = append(moved, ch.Node)
		}
		if ch.Kind&ChangeAttributes != 0 && ch.AttrChanged("id") {
			for _, a := range ch.Attrs {
				if a.Namespace == NoNamespace && equalFold(a.Name, "id") {
					if a.HadOld && a.Old != "" {
						gone = append(gone, idEntry{a.Old, ch.Node.id})
					}
					if a.HasNew && a.New != "" {
						came = append(came, idEntry{a.New, ch.Node.id})
					}
				}
			}
		}
	}
	// A subtree that moved out of a removed one is in the removed subtree's
	// walk but survives: its elements come back where they now are.
	if len(gone) > 0 && len(moved) > 0 {
		was := make(map[idEntry]struct{}, len(gone))
		for _, g := range gone {
			was[g] = struct{}{}
		}
		for _, m := range moved {
			for _, e := range appendIDs(nil, m) {
				if _, ok := was[e]; ok {
					came = append(came, e)
				}
			}
		}
	}
	if len(gone) == 0 && len(came) == 0 && len(moved) == 0 {
		return sharedIDCell(tab)
	}
	if len(tab.dups) > 0 {
		for _, m := range moved {
			for _, e := range appendIDs(nil, m) {
				if _, d := tab.dups[e.id]; d {
					return &idCell{}
				}
			}
		}
	}
	if tab.depth >= maxIDDepth {
		return &idCell{}
	}
	delta := map[string]int32{}
	cur := func(id string) (int32, bool) {
		if v, ok := delta[id]; ok {
			return v, v >= 0
		}
		return tab.get(id)
	}
	for _, g := range gone {
		if _, d := tab.dups[g.id]; d {
			return &idCell{}
		}
		if v, ok := cur(g.id); !ok || v != g.idx {
			return &idCell{}
		}
		delta[g.id] = -1
	}
	for _, c := range came {
		if _, d := tab.dups[c.id]; d {
			return &idCell{}
		}
		if _, ok := cur(c.id); ok {
			return &idCell{}
		}
		delta[c.id] = c.idx
	}
	if len(delta) == 0 {
		return sharedIDCell(tab)
	}
	return sharedIDCell(&idTable{parent: tab, depth: tab.depth + 1, m: delta, dups: tab.dups})
}

func sharedIDCell(t *idTable) *idCell {
	c := &idCell{tab: t}
	c.once.Do(func() {})
	c.built.Store(true)
	return c
}

type idEntry struct {
	id  string
	idx int32
}

// appendIDs adds the IDs of the elements of the subtree at root, root
// included.
func appendIDs(out []idEntry, root Node) []idEntry {
	if root.doc == nil {
		return out
	}
	add := func(n Node) {
		if n.rec().kind != ElementNode {
			return
		}
		if v, ok := n.Get("id"); ok && v != "" {
			out = append(out, idEntry{v, n.id})
		}
	}
	add(root)
	for d := range root.Descendants() {
		add(d)
	}
	return out
}

// HasDuplicateIDs reports whether two elements of the document carry the same
// non-empty id, in which case ID references name the first in tree order and
// the others are unreachable by ID. It uses the ID index. A nil or zero
// document has none.
func (d *Document) HasDuplicateIDs() bool {
	if d.empty() {
		return false
	}
	if t := d.idTab(); t != nil {
		return len(t.dups) > 0
	}
	seen := map[string]struct{}{}
	for e := range d.Root().DescendantElements() {
		if v, ok := e.Get("id"); ok && v != "" {
			if _, dup := seen[v]; dup {
				return true
			}
			seen[v] = struct{}{}
		}
	}
	return false
}
