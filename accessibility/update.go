package accessibility

import (
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml"
)

// UpdateInfo says how a tree made by [AXTree.Update] or [AXTree.WithContext]
// came about.
type UpdateInfo struct {
	// Incremental is true when the tree was patched from the previous tree,
	// which carries over every node the edit did not reach. The tree is
	// always equal to a fresh build of the new document; this only says how
	// it was reached.
	Incremental bool
	// Examined is the number of DOM nodes a patch read again, made or
	// dropped; zero for a tree that was built afresh.
	Examined int
	// Reason says why the tree was built afresh. It is empty for a tree
	// that was not made by an update, or that was patched.
	Reason string
	// PatchDeclined says why an update did not patch the tree and built it
	// afresh instead: what in the edit or the page the patch does not follow.
	PatchDeclined string
}

// Reasons an update builds the tree afresh.
const (
	reasonRebuilt = "the edit is not one the patch follows; the tree is built afresh"
	reasonContext = "the style context changed; the tree is rebuilt under it"
)

// UpdateInfo reports how the tree was made when it came from [AXTree.Update]
// or [AXTree.WithContext]; any other tree reports the zero value.
func (t *AXTree) UpdateInfo() UpdateInfo {
	if !t.ok() {
		return UpdateInfo{}
	}
	return t.update
}

// Update returns the tree of the edited document cs.New. It equals [Tree] on
// that document with the options this tree was built with and the cascade
// styles (nil: the receiver's cascade restyled through cs). The receiver is
// not changed.
//
// An edit that stays inside what the tree can follow is patched: every node
// the edit did not reach is carried over, and only the elements it touched,
// the elements that read them (their ancestors, the elements that name their
// IDs, labels and their controls) and the nodes the edit added are computed
// again; when rows come or go, the set positions around them are worked out
// again too. Edits to tables, form groups, option lists, disclosure widgets
// and the like, to attributes other elements read from afar (role-defining
// ancestors, editing hosts), that move nodes or change what is hidden or an
// element's role, and pages with aria-owns or shadow trees are built afresh.
// [UpdateInfo] says which happened and, when the tree was built afresh,
// why. Styles passed in must come from the receiver's by [onehtml.Styles.Restyle]
// for a patch to be possible.
//
// Update returns [onehtml.ErrStaleChanges] when cs does not start at the
// receiver's document, and [ErrFacts] when the receiver was built with
// rendered facts, which describe only the old snapshot.
func (t *AXTree) Update(cs *onehtml.ChangeSet, styles *onehtml.Styles) (*AXTree, error) {
	nt, _, err := t.updateWith(cs, styles)
	return nt, err
}

func (t *AXTree) updateWith(cs *onehtml.ChangeSet, styles *onehtml.Styles) (*AXTree, *patchTrace, error) {
	if !t.ok() {
		return nil, nil, ErrNoDocument
	}
	if cs == nil || cs.New == nil || cs.Old != t.doc {
		return nil, nil, onehtml.ErrStaleChanges
	}
	if styles == nil {
		var err error
		if styles, err = t.styles.Restyle(cs); err != nil {
			return nil, nil, err
		}
	}
	if cs.New == t.doc && styles == t.styles {
		return t, &patchTrace{}, nil
	}
	nt, tr, reason := t.patch(cs, styles)
	if nt != nil {
		nt.update = UpdateInfo{Incremental: true, Examined: len(tr.examined)}
		return nt, tr, nil
	}
	nt, err := Tree(cs.New, func(c *config) { *c = t.cfg; c.styles = styles })
	if err != nil {
		return nil, nil, err
	}
	nt.update = UpdateInfo{Reason: reasonRebuilt, PatchDeclined: reason}
	return nt, nil, nil
}

// WithContext returns the tree of the same document under another style
// context (the focused element, the viewport, the colour scheme). It equals
// [Tree] with [WithStyleContext](ctx) and the other options of the receiver.
// A nil or zero tree answers nil.
func (t *AXTree) WithContext(ctx onehtml.StyleContext) *AXTree {
	if !t.ok() {
		return nil
	}
	nt, err := Tree(t.doc, func(c *config) { *c = t.cfg; c.ctx = ctx; c.styles = t.styles.WithContext(ctx) })
	if err != nil {
		// Only rendered facts can fail, and these are bound to this document.
		return nil
	}
	nt.update = UpdateInfo{Reason: reasonContext}
	return nt
}

// A PropertyChange is one property that differs between two trees. The
// properties are role, name, description, ignored, hidden (the reasons a node
// is ignored, comma-separated), and each state or property by the name
// [Node.Properties] gives it, with values as [Property.String] prints them.
type PropertyChange struct {
	Name     string
	Old, New string
	// HadOld and HasNew say whether the node stated the property before and
	// after; a property in only one tree has the empty value in the other.
	HadOld, HasNew bool
}

// A NodeChange is a node present in both trees whose properties differ.
type NodeChange struct {
	Old, New   Node
	Properties []PropertyChange
}

// A TreeDiff is the difference between two trees of one document lineage.
type TreeDiff struct {
	// Added are the later tree's unmatched nodes and Removed the earlier
	// tree's, in tree order, every node of an added or removed subtree.
	Added, Removed []Node
	// Changed are the matched nodes whose properties differ, in the later
	// tree's order.
	Changed []NodeChange
}

// IsEmpty reports whether the trees do not differ.
func (d *TreeDiff) IsEmpty() bool {
	return d == nil || len(d.Added) == 0 && len(d.Removed) == 0 && len(d.Changed) == 0
}

// nodeKey identifies a tree node across two trees: the arena index of its DOM
// node, which a surviving node keeps across edits. A generated node (a
// pseudo-element's text, a list marker) has none, so it is named by its
// parent's key and its place among the parent's children.
type nodeKey struct {
	dom    int32
	parent int32 // for generated nodes: the parent's DOM index
	ord    int32
}

// textRemap maps the arena index of each text node an edit replaced to the
// index of the text node that took its place under the same parent, the
// first replaced node claiming the first added one. A surviving node keeps
// its index, but replacing a text node's content makes a new node.
func textRemap(cs *onehtml.ChangeSet) map[int32]int32 {
	if cs.Empty() {
		return nil
	}
	removed := map[int][]int32{}
	added := map[int][]int32{}
	for _, c := range cs.Changes {
		if c.Node.Kind() != onehtml.TextNode {
			continue
		}
		switch {
		case c.Has(onehtml.ChangeRemoved):
			p := c.Node.Parent()
			removed[p.Index()] = append(removed[p.Index()], int32(c.Node.Index()))
		case c.Has(onehtml.ChangeAdded):
			p := c.Node.Parent()
			added[p.Index()] = append(added[p.Index()], int32(c.Node.Index()))
		}
	}
	var m map[int32]int32
	for p, rs := range removed {
		for i, r := range rs {
			if i < len(added[p]) {
				if m == nil {
					m = map[int32]int32{}
				}
				m[r] = added[p][i]
			}
		}
	}
	return m
}

// keys names every node. remap renames the DOM nodes of an earlier tree into
// the later tree's numbering.
func (t *AXTree) keys(remap map[int32]int32) []nodeKey {
	keys := make([]nodeKey, len(t.nodes))
	re := func(d int32) int32 {
		if v, ok := remap[d]; ok {
			return v
		}
		return d
	}
	for i := range t.nodes {
		n := &t.nodes[i]
		if n.dom >= 0 {
			keys[i] = nodeKey{dom: re(n.dom)}
			continue
		}
		k := nodeKey{dom: -1, parent: -1}
		if n.parent >= 0 {
			p := &t.nodes[n.parent]
			k.parent = re(p.dom)
			for j, c := range p.kids {
				if int(c) == i {
					k.ord = int32(j)
					break
				}
			}
		}
		keys[i] = k
	}
	return keys
}

// Diff compares the receiver with a later tree of the same document or of an
// edited snapshot of it. Nodes are matched by identity: the DOM node, whose
// index survives edits; cs, when given, is the change set between the two
// snapshots, and lets a text node that an edit replaced match its successor.
// Either tree nil or empty counts as having no nodes. [AXTree.ChangesTo]
// gives the same comparison with the structure spelled out.
func (t *AXTree) Diff(later *AXTree, cs *onehtml.ChangeSet) *TreeDiff {
	c := changesBetween(t, later, textRemap(cs), true, false, nil, nil)
	return &TreeDiff{Added: c.Added, Removed: c.Removed, Changed: c.Changed}
}

type namedValue struct{ name, value string }

// stated lists what a node states, in a fixed order. Without positions it
// leaves out the position in set, the set size and the row and column facts,
// which are read live from a node and cost a look at the whole set or table
// the first time.
func stated(n Node, positions bool) []namedValue {
	var r *axNode
	if positions {
		r = n.full()
		n.t.ensureSets()
	} else {
		r = n.baseFull()
	}
	out := []namedValue{{"role", r.role}, {"name", r.name}, {"description", r.desc}, {"ignored", boolText(r.ignored)},
		{"hidden", strings.Join(r.reasons, ",")}}
	for _, p := range r.props {
		if !positions && gridPropNames[p.Name] {
			continue
		}
		out = append(out, namedValue{p.Name, p.String()})
	}
	if positions && r.pos != 0 {
		out = append(out, namedValue{"posinset", strconv.Itoa(int(r.pos))}, namedValue{"setsize", strconv.Itoa(int(r.size))})
	}
	return out
}

func boolText(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// diffProps lists what differs between two nodes; positions says whether the
// position in set and the table facts count.
func diffProps(a, b Node, positions bool) []PropertyChange {
	x, y := stated(a, positions), stated(b, positions)
	var out []PropertyChange
	find := func(s []namedValue, name string) (string, bool) {
		for _, p := range s {
			if p.name == name {
				return p.value, true
			}
		}
		return "", false
	}
	for _, p := range y {
		old, had := find(x, p.name)
		if !had || old != p.value {
			out = append(out, PropertyChange{Name: p.name, Old: old, New: p.value, HadOld: had, HasNew: true})
		}
	}
	for _, p := range x {
		if _, has := find(y, p.name); !has {
			out = append(out, PropertyChange{Name: p.name, Old: p.value, HadOld: true})
		}
	}
	return out
}

// A ReadingChange is a reading step present in both views whose wording or
// language differs.
type ReadingChange struct{ Before, After ReadingItem }

// A ReadingViewDiff is the difference between two reading views.
type ReadingViewDiff struct {
	// Added are the later view's unmatched steps, Removed the earlier view's.
	Added, Removed []ReadingItem
	// Changed are matched steps whose Text, Lang or HasLang differ.
	Changed []ReadingChange
}

// IsEmpty reports whether the views do not differ.
func (d *ReadingViewDiff) IsEmpty() bool {
	return d == nil || len(d.Added) == 0 && len(d.Removed) == 0 && len(d.Changed) == 0
}

type stepKey struct {
	node nodeKey
	kind ReadingKind
	nth  int32 // the n-th step with the same node and kind
}

func stepKeys(v *ReadingView, remap map[int32]int32) []stepKey {
	if v == nil || len(v.items) == 0 {
		return nil
	}
	var tk []nodeKey
	if t := v.items[0].Node.t; t != nil {
		tk = t.keys(remap)
	}
	count := map[stepKey]int32{}
	out := make([]stepKey, len(v.items))
	for i, it := range v.items {
		k := stepKey{kind: it.Kind}
		if id := int(it.Node.id); id >= 0 && id < len(tk) {
			k.node = tk[id]
		}
		k.nth = count[k]
		count[k]++
		out[i] = k
	}
	return out
}

// Diff compares the receiver with a later reading view. A step is identified
// by its tree node and kind (a text run by its first text node); matched
// steps are changed when their wording or language differs, and a step that
// only moved is not a change. cs is the change set between the two
// snapshots, as for [AXTree.Diff], and may be nil.
func (r *ReadingView) Diff(later *ReadingView, cs *onehtml.ChangeSet) *ReadingViewDiff {
	d := &ReadingViewDiff{}
	ka, kb := stepKeys(r, textRemap(cs)), stepKeys(later, nil)
	inOld := make(map[stepKey]int, len(ka))
	for i, k := range ka {
		inOld[k] = i
	}
	inNew := make(map[stepKey]bool, len(kb))
	for i, k := range kb {
		inNew[k] = true
		o, ok := inOld[k]
		if !ok {
			d.Added = append(d.Added, later.items[i])
			continue
		}
		a, b := r.items[o], later.items[i]
		if a.Text != b.Text || a.Lang != b.Lang || a.HasLang != b.HasLang {
			d.Changed = append(d.Changed, ReadingChange{a, b})
		}
	}
	for i, k := range ka {
		if !inNew[k] {
			d.Removed = append(d.Removed, r.items[i])
		}
	}
	return d
}
