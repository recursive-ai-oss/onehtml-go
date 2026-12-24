package accessibility

import (
	"maps"
	"slices"

	"recursiveai.org/go/onehtml"
)

// collectRegions adds to the texts read again every text whose edge trimming
// may read what changed: the inline texts of each block that holds a changed
// node (CSS Text 3: a segment break or block boundary ends a line).
func (p *patchPlan) collectRegions() {
	nt := p.nt
	visited := 0
	over := func() bool {
		if visited++; visited > 4*maxPatchNodes {
			p.decline("the edit reaches too many nodes")
			return true
		}
		return false
	}
	// take adds the texts of the inline content of the nodes of one level,
	// looking into inline elements.
	take := func(first onehtml.Node) bool {
		stack := []onehtml.Node{first}
		for len(stack) > 0 {
			c := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if over() {
				return false
			}
			ci := int32(c.Index())
			if _, isNew := p.added[ci]; isNew {
				continue
			}
			switch c.Kind() {
			case onehtml.TextNode:
				p.texts[ci] = struct{}{}
			case onehtml.ElementNode:
				if nt.displayOf(c) == "inline" {
					for k := c.LastChild(); k.Valid(); k = k.PrevSibling() {
						stack = append(stack, k)
					}
				}
			}
			if len(p.texts) > maxPatchNodes {
				p.decline("the edit reaches too many nodes")
				return false
			}
		}
		return true
	}
	for _, b := range slices.Sorted(maps.Keys(p.regions)) {
		for c := p.doc.NodeAt(int(b)).FirstChild(); c.Valid(); c = c.NextSibling() {
			if !take(c) {
				return
			}
		}
	}
	// A run is the inline-level siblings in a row around a node, so the nodes
	// beside a block are looked at only as far as the next block.
	for _, a := range slices.Sorted(maps.Keys(p.runs)) {
		start := p.doc.NodeAt(int(a))
		if !start.Valid() {
			continue
		}
		left := start
		if p.breaksRun(start) {
			left = start.PrevSibling()
		}
		for c := left; c.Valid() && !p.breaksRun(c); c = c.PrevSibling() {
			if !take(c) || over() {
				return
			}
		}
		for c := start.NextSibling(); c.Valid() && !p.breaksRun(c); c = c.NextSibling() {
			if !take(c) || over() {
				return
			}
		}
	}
}

// updateIDs gives the new tree the IDs of the new document.
func (p *patchPlan) updateIDs() {
	if len(p.idRemove) == 0 && len(p.idAdd) == 0 {
		return
	}
	if p.old.dupIDs {
		p.decline("an ID changed on a page that repeats IDs")
		return
	}
	if p.old.hasOwns {
		p.decline("an ID changed on a page with aria-owns")
		return
	}
	// The new document's own index already answers for the new IDs; an ID
	// that now repeats is the one case the patch does not follow.
	if p.doc.HasDuplicateIDs() {
		p.decline("an element took an ID another element has")
	}
}

// sortedByDepth orders element indexes so that ancestors come first.
func (p *patchPlan) sortedByDepth(set map[int32]struct{}) []int32 {
	type ent struct {
		idx   int32
		depth int
	}
	l := make([]ent, 0, len(set))
	for i := range set {
		l = append(l, ent{i, p.depthOf(p.doc.NodeAt(int(i)))})
	}
	slices.SortFunc(l, func(a, b ent) int {
		if a.depth != b.depth {
			return a.depth - b.depth
		}
		return int(a.idx) - int(b.idx)
	})
	out := make([]int32, len(l))
	for i, e := range l {
		out[i] = e.idx
	}
	return out
}

// addedInOrder lists the nodes of the added subtrees, each subtree in tree
// order, parents before children.
func (p *patchPlan) addedInOrder() []onehtml.Node {
	var out []onehtml.Node
	for _, r := range p.addedRoots {
		root := p.doc.NodeAt(int(r))
		out = append(out, root)
		for d := range root.Descendants() {
			out = append(out, d)
		}
	}
	return out
}

// apply makes the new tree from the plan.
func (p *patchPlan) apply() *patchTrace {
	old, nt, D := p.old, p.nt, p.doc
	if p.settleHidden(); p.reason != "" {
		return nil
	}
	p.collectRegions()
	if p.updateIDs(); p.reason != "" {
		return nil
	}
	if !p.labelTouch && len(p.idRemove) == 0 && len(p.idAdd) == 0 {
		old.mu.Lock()
		nt.labelMap = old.labelMap
		old.mu.Unlock()
	}
	if !p.refsTouch {
		nt.ref.idx = old.builtRefs()
	}

	existing := p.sortedByDepth(p.elems)
	texts := slices.Sorted(maps.Keys(p.texts))
	added := p.addedInOrder()

	// Hidden status of the elements was settled first; texts follow their
	// parents.
	for _, t := range texts {
		nt.hideNode(D.NodeAt(int(t)))
	}
	for _, n := range added {
		nt.hideNode(n)
	}

	// Roles.
	var need []onehtml.Node
	role := func(n onehtml.Node) {
		used := false
		ri := nt.computeRole(n, func() bool { used = true; return true })
		nt.roles[n.Index()] = ri
		if used {
			need = append(need, n)
		}
	}
	for _, e := range existing {
		role(D.NodeAt(int(e)))
	}
	for _, n := range added {
		if n.IsElement() {
			role(n)
		}
	}
	nt.roleNames(need)
	for _, e := range existing {
		if nt.roles[e] != old.roles[e] {
			p.decline("the role of an element changed")
			return nil
		}
		if p.firstRoleChanged(D.NodeAt(int(e))) {
			p.decline("the role attribute of an element with others inside changed")
			return nil
		}
		if patchDeclineRoles[nt.roles[e].role] {
			p.decline("an element with the role " + nt.roles[e].role + " is involved")
			return nil
		}
	}
	for _, n := range added {
		if n.IsElement() && patchDeclineRoles[nt.roles[n.Index()].role] {
			p.decline("an added element has the role " + nt.roles[n.Index()].role)
			return nil
		}
	}

	// Nodes of the elements read again keep their place and children.
	var dirtyNodes []int32             // tree ids, in the old numbering
	keepGrid := map[int32][]Property{} // table facts of the nodes read again, by DOM index
	for _, e := range existing {
		id := old.byDOM[e]
		if id < 0 {
			continue
		}
		ax := nt.baseElement(D.NodeAt(int(e)), nt.roles[e])
		nt.finishElement(&ax)
		o := &nt.nodes[id]
		if ax.role != o.role || ax.chrome != o.chrome {
			p.decline("the role of a node changed")
			return nil
		}
		if ax.ignored != o.ignored {
			// Siblings count each other in sets and tables only when exposed.
			par := int32(D.NodeAt(int(e)).Parent().Index())
			p.structural[par] = struct{}{}
			p.gridDirty[par] = struct{}{}
			// A table places its cells only while it is exposed.
			p.gridDirty[e] = struct{}{}
			o.ignored = ax.ignored
		}
		o.reasons = ax.reasons
		if g := gridProps(o.props); g != nil {
			keepGrid[old.nodes[id].dom] = g
		}
		o.name, o.desc, o.value, o.hasVal, o.props, o.nameSrc = "", "", "", false, nil, nameResult{}
		dirtyNodes = append(dirtyNodes, id)
	}

	// Texts: kept in place when they still have a node, else their parent's
	// children are made again.
	structural := maps.Clone(p.structural)
	for _, t := range texts {
		n := D.NodeAt(int(t))
		par := n.Parent()
		if !par.IsElement() || noChildren(par) || nt.cvRoot[int32(par.Index())] || nt.svgLeaf(par) {
			continue
		}
		pid := old.byDOM[par.Index()]
		if pid < 0 {
			continue
		}
		had := int(t) < len(old.byDOM) && old.byDOM[t] >= 0
		ax, ok := nt.textNode(pid, n)
		switch {
		case ok && had:
			o := &nt.nodes[old.byDOM[t]]
			ax.parent, ax.depth = o.parent, o.depth
			*o = ax
			nt.fillTextProps(o)
			if nt.lazy {
				o.det = 1
			}
		case ok != had:
			structural[int32(par.Index())] = struct{}{}
		}
	}

	// Children lists of the elements whose children changed.
	var parents []int32
	for _, e := range slices.Sorted(maps.Keys(structural)) {
		n := D.NodeAt(int(e))
		if !n.IsElement() || int(e) >= len(old.byDOM) || old.byDOM[e] < 0 {
			continue
		}
		if nt.cvRoot[e] && !old.cvRoot[e] {
			nt.nodes[old.byDOM[e]].kids = nil // its contents are no longer rendered
			continue
		}
		if noChildren(n) || nt.cvRoot[e] || nt.svgLeaf(n) {
			continue
		}
		parents = append(parents, e)
	}
	var fresh []int32 // final tree ids of the nodes made anew
	if len(parents) > 0 {
		base := int32(len(old.nodes))
		for _, e := range parents {
			pid := old.byDOM[e]
			nt.nodes[pid].kids = nil
			for _, c := range nt.childrenForName(D.NodeAt(int(e))) {
				ci := int32(c.Index())
				_, isNew := p.added[ci]
				_, redo := p.texts[ci]
				switch {
				case c.Kind() == onehtml.TextNode && (isNew || redo):
					nt.addText(pid, c)
				case isNew:
					nt.grow([]nodeFrame{{pid, []nodeKid{{n: c}}, 0}})
				case c.IsElement() && nt.hid[ci]&hDisplay != 0:
					// Not rendered any more: no node.
				case c.IsElement() && (ci >= int32(len(old.byDOM)) || old.byDOM[ci] < 0):
					// Rendered now, not before: its subtree is made anew.
					nt.grow([]nodeFrame{{pid, []nodeKid{{n: c}}, 0}})
				case ci < int32(len(old.byDOM)) && old.byDOM[ci] >= 0:
					nt.nodes[pid].kids = append(nt.nodes[pid].kids, old.byDOM[ci])
				}
			}
		}
		fresh = nt.emit(base)
		if p.reason != "" {
			return nil
		}
		if !nt.lazy || nt.setsDone.Load() {
			p.sets(parents)
		}
		for i, id := range dirtyNodes {
			dirtyNodes[i] = nt.byDOM[old.nodes[id].dom] // -1 for a node that left the tree
		}
	}
	// Names, descriptions and properties of what was read again.
	for _, id := range dirtyNodes {
		if id >= 0 {
			nt.detailed(id)
		}
	}
	for _, id := range fresh {
		nt.detailed(id)
	}
	if !nt.lazy || nt.gridDone.Load() {
		p.regrid(keepGrid, dirtyNodes, fresh)
	}
	return p.trace(structural)
}

// detailed makes the details of node id in a tree a patch is building. In a
// lazy tree whose table facts are not made yet, a row or cell is left to be
// made with them.
func (t *AXTree) detailed(id int32) {
	t.detailsOf(int(id))
	if t.lazy {
		ax := &t.nodes[id]
		ax.det = 0
		if !t.isGridNode(ax) || t.gridDone.Load() {
			ax.det = 1
		}
	}
}

// emit renumbers the nodes in tree order, dropping those no longer
// reachable, and gives the new tree its byDOM table. base is the first id of
// a node made by the patch. It returns the new ids of those nodes.
func (t *AXTree) emit(base int32) []int32 {
	work := t.nodes
	total := 0
	for i := range work {
		total += len(work[i].kids)
	}
	backing := make([]int32, total)
	final := make([]axNode, 0, len(work))
	var fresh []int32
	for i := range t.byDOM {
		t.byDOM[i] = -1
	}
	type frame struct {
		work, final int32
		next        int
	}
	root := work[0]
	root.kids = nil
	if k := len(work[0].kids); k > 0 {
		root.kids, backing = backing[:k:k], backing[k:]
	}
	final = append(final, root)
	t.byDOM[root.dom] = 0
	stack := []frame{{0, 0, 0}}
	for len(stack) > 0 {
		f := &stack[len(stack)-1]
		wk := work[f.work].kids
		if f.next >= len(wk) {
			stack = stack[:len(stack)-1]
			continue
		}
		k := wk[f.next]
		parent := final[f.final]
		fid := int32(len(final))
		node := work[k]
		node.parent = f.final
		node.depth = parent.depth + 1
		node.kids = nil
		if n := len(work[k].kids); n > 0 {
			node.kids, backing = backing[:n:n], backing[n:]
		}
		final = append(final, node)
		final[f.final].kids[f.next] = fid
		f.next++
		if node.dom >= 0 {
			t.byDOM[node.dom] = fid
		}
		if k >= base {
			fresh = append(fresh, fid)
		}
		if len(work[k].kids) > 0 {
			stack = append(stack, frame{k, fid, 0})
		}
	}
	t.nodes = final
	return fresh
}

// sets leaves the position in set and set size of the items in the containers
// around the elements whose children changed to be worked out when first
// read (see [AXTree.settle]): which members came, went or moved is the edit's
// news; the numbers of the members around them are not reported.
func (p *patchPlan) sets(parents []int32) {
	nt := p.nt
	for _, e := range parents {
		id := nt.byDOM[e]
		if id < 0 {
			continue
		}
		c := id
		for c > 0 {
			n := &nt.nodes[c]
			if !n.ignored && n.role != "generic" && n.role != "none" && n.role != "" {
				break
			}
			c = n.parent
		}
		if c < 0 {
			c = 0
		}
		// The container is not a member of its own sets.
		nt.lz.Lock()
		if nt.pendSets == nil {
			nt.pendSets = map[int32]struct{}{}
		}
		nt.pendSets[nt.nodes[c].dom] = struct{}{}
		nt.lz.Unlock()
		nt.pend.Store(true)
	}
}

// trace lists the DOM nodes whose nodes may differ between the two trees.
func (p *patchPlan) trace(structural map[int32]struct{}) *patchTrace {
	seen := map[int32]struct{}{}
	var tr patchTrace
	add := func(i int32) {
		if _, ok := seen[i]; !ok {
			seen[i] = struct{}{}
			tr.examined = append(tr.examined, i)
		}
	}
	for i := range p.elems {
		add(i)
	}
	for i := range p.texts {
		add(i)
	}
	for i := range p.added {
		add(i)
	}
	for i := range structural {
		add(i)
	}
	for _, i := range p.removedAll {
		add(i)
	}
	slices.Sort(tr.examined)
	return &tr
}

// gridProps lists the row and column facts among props, nil when none.
func gridProps(props []Property) []Property {
	var out []Property
	for _, pr := range props {
		if gridPropNames[pr.Name] {
			out = append(out, pr)
		}
	}
	return out
}

// subtreeEnd gives the index just past the subtree of node id.
func (t *AXTree) subtreeEnd(id int32) int32 {
	j := id + 1
	for int(j) < len(t.nodes) && t.nodes[j].depth > t.nodes[id].depth {
		j++
	}
	return j
}

// regrid marks the row and column facts of the tables an edit reached to be
// worked out when first read (see [AXTree.settle]): the nearest exposed table,
// grid or tree grid around each element whose children or whose placing
// attributes changed, and the tables made anew. A row or cell with no such
// table around it states the facts of its own attributes, which are worked out
// here. The nodes read again elsewhere get back the facts they had. keep holds
// those, by DOM index; dirty and fresh are the nodes read again and made anew.
func (p *patchPlan) regrid(keep map[int32][]Property, dirty, fresh []int32) {
	nt := p.nt
	type span struct{ lo, hi int32 }
	var spans []span
	// around gives the table that places node c, or c itself when it is one, and
	// -1 when there is none. An ignored table places nothing, so its parts belong
	// to the table around it.
	around := func(c int32) int32 {
		for ; c >= 0; c = nt.nodes[c].parent {
			if n := &nt.nodes[c]; n.kind == kElement && !n.ignored && isGridRole(n.role) {
				break
			}
		}
		return c
	}
	for dom := range p.gridDirty {
		if int(dom) >= len(nt.byDOM) {
			continue
		}
		if c := around(nt.byDOM[dom]); c >= 0 {
			spans = append(spans, span{c, nt.subtreeEnd(c)})
		}
	}
	for _, r := range p.addedRoots {
		if id := nt.byDOM[r]; id >= 0 {
			spans = append(spans, span{id, nt.subtreeEnd(id)})
		}
	}
	// A table can be made anew with nothing inside it, or with no table around
	// the element that changed.
	for _, id := range fresh {
		if n := &nt.nodes[id]; nt.isGridNode(n) && isGridRole(n.role) {
			spans = append(spans, span{id, nt.subtreeEnd(id)})
		}
	}
	slices.SortFunc(spans, func(a, b span) int { return int(a.lo) - int(b.lo) })
	covered := func(id int32) bool {
		for _, s := range spans {
			if id >= s.lo && id < s.hi {
				return true
			}
		}
		return false
	}
	for _, ids := range [...][]int32{dirty, fresh} {
		for _, id := range ids {
			if id >= 0 && nt.isGridNode(&nt.nodes[id]) && around(id) < 0 && !covered(id) {
				delete(keep, nt.nodes[id].dom)
				nt.passGridRange(id, id+1)
			}
		}
	}
	// Nodes read again outside every span keep their facts, unless they are
	// ignored now: an ignored node states none.
	if len(spans) > 0 || len(keep) > 0 {
		for dom, g := range keep {
			id := nt.byDOM[dom]
			if id < 0 || !nt.isGridNode(&nt.nodes[id]) || len(spans) > 0 && covered(id) {
				continue
			}
			nt.nodes[id].props = append(nt.nodes[id].props, g...)
		}
	}
	// The facts of the spans are worked out when first read.
	if len(spans) > 0 {
		nt.lz.Lock()
		if nt.pendGrid == nil {
			nt.pendGrid = map[int32]struct{}{}
		}
		for _, s := range spans {
			nt.pendGrid[nt.nodes[s.lo].dom] = struct{}{}
		}
		nt.lz.Unlock()
		nt.pend.Store(true)
	}
}

// splitGrid separates the row and column facts, which a build writes last,
// from the other properties. The first result has no spare capacity, so a
// later append does not write over the slice it came from.
func splitGrid(props []Property) (rest, grid []Property) {
	i := slices.IndexFunc(props, func(pr Property) bool { return gridPropNames[pr.Name] })
	if i < 0 {
		return props, nil
	}
	if !slices.ContainsFunc(props[i:], func(pr Property) bool { return !gridPropNames[pr.Name] }) {
		return props[:i:i], props[i:]
	}
	for _, pr := range props {
		if gridPropNames[pr.Name] {
			grid = append(grid, pr)
		} else {
			rest = append(rest, pr)
		}
	}
	return rest, grid
}

// settleHidden works out again the hidden status of the elements read again.
// When an element's status differs from what it was (or it began or ceased to
// hide its contents), everything below it is read again too, since the status
// is inherited, and its parent's children and sets are made again, since the
// element may have gained or lost its node or its place among its siblings.
func (p *patchPlan) settleHidden() {
	old, nt, D := p.old, p.nt, p.doc
	order := p.sortedByDepth(p.elems)
	for i := 0; i < len(order) && p.reason == ""; i++ {
		e := order[i]
		n := D.NodeAt(int(e))
		wasCV := old.cvRoot[e]
		delete(nt.cvRoot, e)
		nt.hideNode(n)
		if nt.hid[e] == old.hid[e] && nt.cvRoot[e] == wasCV {
			continue
		}
		if old.hasOwns {
			p.decline("the hidden status of an element changed on a page with aria-owns")
			return
		}
		par := n.Parent()
		p.structural[int32(par.Index())] = struct{}{}
		p.gridDirty[int32(par.Index())] = struct{}{}
		p.runAround(n)
		p.regionOf(n)
		for d := range n.Descendants() {
			di := int32(d.Index())
			if _, isNew := p.added[di]; isNew {
				continue
			}
			switch {
			case d.IsElement():
				if _, ok := p.elems[di]; !ok {
					p.elems[di] = struct{}{}
					order = append(order, di)
				}
			case d.Kind() == onehtml.TextNode:
				p.texts[di] = struct{}{}
			}
			if len(p.elems)+len(p.texts) > maxPatchNodes {
				p.decline("the edit reaches too many nodes")
				return
			}
		}
	}
}

// firstRoleChanged reports whether the role attribute of an element that has
// others inside it names another role than before. Their roles may follow the
// attribute even where the element's own role stays: an unnamed region is a
// list again once the name is looked for, but its items were decided before.
func (p *patchPlan) firstRoleChanged(n onehtml.Node) bool {
	if n.Index() >= p.old.doc.Len() {
		return false
	}
	o := p.old.doc.NodeAt(n.Index())
	if !o.IsElement() || explicitRole(o, nil) == explicitRole(n, nil) {
		return false
	}
	if _, owns := p.old.owned[int32(n.Index())]; owns {
		return true
	}
	for c := n.FirstChild(); c.Valid(); c = c.NextSibling() {
		if c.IsElement() {
			return true
		}
	}
	return false
}
