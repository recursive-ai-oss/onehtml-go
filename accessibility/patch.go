package accessibility

import (
	"maps"
	"slices"
	"strings"

	"recursiveai.org/go/onehtml"
)

// An edit is patched into the tree when it stays inside what the patch can
// follow; otherwise [AXTree.Update] builds the tree afresh, which is always
// correct. Everything the patch does not carry over is computed again by the
// code a full build uses, so a patched tree is the tree a build of the new
// document gives.

// maxPatchNodes bounds the elements and texts one patch computes again.
const maxPatchNodes = 4096

// patchAttrs are the attributes whose change the patch follows: each is read
// by the element that states it, by the elements that name it by ID, and by
// the elements that read its contents. Attributes that other elements read
// from afar (role-defining ancestors, form and table structure, editing
// hosts, set positions) are not here, and an edit to one is not patched.
var patchAttrs = setOf(`aria-label aria-labelledby aria-describedby aria-description aria-details aria-errormessage
aria-flowto aria-controls aria-activedescendant aria-expanded aria-pressed aria-checked aria-selected aria-current
aria-invalid aria-required aria-readonly aria-disabled aria-haspopup aria-keyshortcuts aria-roledescription aria-level
aria-placeholder aria-live aria-atomic aria-relevant aria-busy aria-valuenow aria-valuemin aria-valuemax aria-valuetext
aria-hidden aria-modal aria-orientation aria-autocomplete aria-multiline
title alt placeholder href src id for class style name value disabled readonly required min max step tabindex hidden
inert role lang target rel download width height autofocus
type checked selected multiple size label form open
colspan rowspan scope headers abbr aria-rowindex aria-colindex aria-rowcount aria-colcount aria-rowspan aria-colspan aria-sort`)

// patchDeclineElements are elements whose structure or state other nodes read
// beyond what the patch follows (dialogs, option lists a control names,
// frames and media).
var patchDeclineElements = setOf(`dialog datalist slot template iframe frame frameset object embed audio video
canvas map area title`)

// patchDeclineRoles are roles whose members count each other or their
// contents (sets, grids, trees, menus, groups), so an edit around one is
// not patched.
var patchDeclineRoles = setOf(`tab tablist tabpanel tree treeitem menu menubar menuitem
menuitemcheckbox menuitemradio radiogroup radio treegrid toolbar`)

// A patchTrace says which nodes a patch recomputed, as DOM node indexes, so
// that change records can be made from them alone.
type patchTrace struct {
	examined []int32 // DOM indexes of the nodes read again, made or dropped
}

// patchPlan is the work of one patch.
type patchPlan struct {
	old *AXTree
	nt  *AXTree
	doc *onehtml.Document
	cs  *onehtml.ChangeSet

	elems      map[int32]struct{} // existing elements read again
	queue      []int32
	added      map[int32]struct{} // every node of the added subtrees
	addedRoots []int32
	removed    []int32 // removed elements, old indexes
	removedAll []int32 // removed elements and texts, old indexes
	texts      map[int32]struct{}
	structural map[int32]struct{} // elements whose children changed
	regions    map[int32]struct{} // blocks whose inline text may read a changed neighbour
	runs       map[int32]struct{} // children of blocks whose run of inline siblings may read a changed neighbour
	gridDirty  map[int32]struct{} // elements whose place in a table, grid or row may have changed
	seeds      []int32

	idRemove   []idChange
	idAdd      []idChange
	refsTouch  bool
	labelTouch bool
	reason     string
}

type idChange struct {
	id  string
	idx int32
}

func (p *patchPlan) decline(reason string) {
	if p.reason == "" {
		p.reason = reason
	}
}

// patchable checks what must hold of the old tree and the edit as a whole.
func (t *AXTree) patchable(cs *onehtml.ChangeSet) string {
	switch {
	case t.facts != nil:
		return "the tree was built with rendered facts"
	case t.limitHit:
		return "a work limit was reached"
	case t.work > t.cfg.maxNameWork/4:
		return "the names used much of the work limit"
	case cs.Old.HasShadowRoots() || cs.New.HasShadowRoots():
		return "the page has shadow trees"
	case cs.Old.IsFragment():
		return "the document is a fragment"
	}
	t.mu.Lock()
	counters := t.counterText != nil
	t.mu.Unlock()
	if t.lazy && t.countersMayTakePart() {
		return "CSS counters may take part in a name"
	}
	if counters {
		return "CSS counters took part in a name"
	}
	return ""
}

// patch makes the tree of cs.New from t, or says why it cannot.
func (t *AXTree) patch(cs *onehtml.ChangeSet, ns *onehtml.Styles) (*AXTree, *patchTrace, string) {
	if r := t.patchable(cs); r != "" {
		return nil, nil, r
	}
	reach, ok := ns.ReachSince(t.styles)
	if !ok {
		return nil, nil, "the styles are not a restyle of the tree's, or the restyle dropped every style"
	}
	p := &patchPlan{
		old: t, doc: cs.New, cs: cs,
		elems: map[int32]struct{}{}, added: map[int32]struct{}{}, texts: map[int32]struct{}{},
		structural: map[int32]struct{}{}, regions: map[int32]struct{}{}, runs: map[int32]struct{}{}, gridDirty: map[int32]struct{}{},
	}
	p.nt = t.skeleton(cs.New, ns)
	// The scan reads styles of the old tree, which fill in on demand.
	t.mu.Lock()
	if p.scan(reach); p.reason == "" {
		p.closure()
	}
	if p.reason == "" {
		p.ownedInvolved()
	}
	t.mu.Unlock()
	if p.reason != "" {
		return nil, nil, p.reason
	}
	tr := p.apply()
	if p.reason != "" {
		return nil, nil, p.reason
	}
	p.nt.memoOn = true
	return p.nt, tr, ""
}

// skeleton is a tree of the new snapshot that shares with t everything the
// edit can leave alone and holds copies of what a patch writes.
func (t *AXTree) skeleton(d *onehtml.Document, ns *onehtml.Styles) *AXTree {
	n := d.Len()
	nt := &AXTree{doc: d, cfg: t.cfg, styles: ns}
	nt.cfg.styles = ns
	nt.hid = make([]uint8, n)
	copy(nt.hid, t.hid)
	nt.roles = make([]roleInfo, n)
	copy(nt.roles, t.roles)
	nt.cs = make([]*onehtml.ComputedStyle, n)
	nt.csOK = make([]bool, n)
	nt.owner = t.owner
	if t.hasOwns {
		// Owners and what they own do not change in a patch, but the document
		// may have gained text nodes, which are owned by no one.
		nt.owner = slices.Grow(slices.Clone(t.owner), n-len(t.owner))
		for len(nt.owner) < n {
			nt.owner = append(nt.owner, -1)
		}
		nt.owned, nt.ownsIgnored, nt.hasOwns = t.owned, t.ownsIgnored, true
	}
	nt.cvRoot = maps.Clone(t.cvRoot)
	if nt.cvRoot == nil {
		nt.cvRoot = map[int32]bool{}
	}
	nt.dupIDs = t.dupIDs
	nt.textTotal, nt.textFull = t.textTotal, t.textFull
	// The nodes are copied while no read is making a node's details, and
	// with them what a lazy tree has made so far.
	t.lz.Lock()
	nt.nodes = slices.Grow(slices.Clone(t.nodes), 64)
	nt.lazy = t.lazy
	nt.setsDone.Store(t.setsDone.Load())
	nt.gridDone.Store(t.gridDone.Load())
	nt.allDone.Store(t.allDone.Load())
	// What the earlier tree has not numbered yet stays to be numbered.
	if t.pend.Load() {
		nt.pendSets, nt.pendGrid = maps.Clone(t.pendSets), maps.Clone(t.pendGrid)
		nt.pend.Store(true)
	}
	t.lz.Unlock()
	nt.byDOM = make([]int32, n)
	copy(nt.byDOM, t.byDOM)
	for i := len(t.byDOM); i < n; i++ {
		nt.byDOM[i] = -1
	}
	return nt
}

// maxPatchDepth bounds how far up the patch climbs from one node; a page
// nested deeper is built afresh.
const maxPatchDepth = 1024

// attached reports whether n is in the document, climbing at most
// maxPatchDepth parents; past that it declines the patch.
func (p *patchPlan) attached(n onehtml.Node) bool {
	for steps := 0; n.Valid(); n = n.Parent() {
		if n.Kind() == onehtml.DocumentNode {
			return true
		}
		if steps++; steps > maxPatchDepth {
			p.decline("the page is nested very deeply")
			return false
		}
	}
	return false
}

func (p *patchPlan) depthOf(n onehtml.Node) int {
	d := 0
	for q := n.Parent(); q.Valid(); q = q.Parent() {
		if d++; d > maxPatchDepth {
			p.decline("the page is nested very deeply")
			return d
		}
	}
	return d
}

// checkElement declines elements the patch does not follow.
func (p *patchPlan) checkElement(n onehtml.Node) {
	if n.Namespace() != onehtml.HTML {
		p.decline("a foreign element is involved")
		return
	}
	name := n.Name()
	if patchDeclineElements[name] {
		p.decline("a <" + name + "> element is involved")
		return
	}
	if n.Has("aria-owns") && !p.old.hasOwns {
		p.decline("an element states aria-owns")
		return
	}
	if name == "input" && asciiLower(trimSpace(attrOr(n, "type"))) == "radio" {
		p.decline("a radio button is involved")
	}
}

func (p *patchPlan) isLabelish(n onehtml.Node) bool {
	return n.Is("label") || p.nt.labelable(n)
}

// scan reads the change set and the style reach into seeds.
func (p *patchPlan) scan(reach onehtml.StyleReach) {
	D, old := p.doc, p.old.doc
	for _, ch := range p.cs.Changes {
		if p.reason != "" {
			return
		}
		n := ch.Node
		switch {
		case ch.Has(onehtml.ChangeMoved):
			p.decline("a node moved")
			return
		case p.old.hasOwns && ch.Has(onehtml.ChangeRemoved|onehtml.ChangeAdded) && n.Kind() != onehtml.TextNode:
			// Which elements an aria-owns reaches depends on where they are.
			p.decline("an element came or went on a page with aria-owns")
			return
		case ch.Has(onehtml.ChangeRemoved):
			par := n.Parent() // of the old snapshot
			p.structural[int32(par.Index())] = struct{}{}
			p.gridDirty[int32(par.Index())] = struct{}{}
			p.seedParent(int32(par.Index()))
			if n.Kind() == onehtml.TextNode || n.IsElement() {
				p.removeSubtree(n)
			}
		case ch.Has(onehtml.ChangeAdded):
			par := n.Parent()
			p.structural[int32(par.Index())] = struct{}{}
			p.gridDirty[int32(par.Index())] = struct{}{}
			p.seedParent(int32(par.Index()))
			p.addSubtree(n)
		default:
			if ch.Has(onehtml.ChangeChildren) && n.IsElement() {
				p.structural[int32(n.Index())] = struct{}{}
				p.gridDirty[int32(n.Index())] = struct{}{}
				// What came or went is recorded with its own entry, which also
				// records the runs around it.
				p.seedParent(int32(n.Index()))
			}
			if ch.Has(onehtml.ChangeText) && n.Kind() == onehtml.TextNode {
				p.texts[int32(n.Index())] = struct{}{}
				p.seed(int32(n.Parent().Index()))
			}
			if ch.Has(onehtml.ChangeAttributes) {
				p.attributes(n, ch)
			}
		}
	}
	// A th is a column or a row header by what its row holds, so a row whose
	// cells changed reads its headers again.
	for e := range p.structural {
		if n := D.NodeAt(int(e)); n.IsElement() && n.Is("tr") {
			for c := n.FirstChild(); c.Valid(); c = c.NextSibling() {
				if c.Is("th") {
					p.seed(int32(c.Index()))
				}
			}
		}
	}
	p.widgets()
	for _, e := range reach.Elements {
		p.styled(e, false)
	}
	for _, e := range reach.Subtrees {
		p.styled(e, true)
	}
	_ = D
	_ = old
	if len(p.elems)+len(p.texts)+len(p.added) > maxPatchNodes {
		p.decline("the edit reaches too many nodes")
	}
}

// ownedInvolved declines a patch on a page with aria-owns that reads again an
// element an aria-owns gave to another parent, or one inside such an element:
// its hidden status came through its owner, not its parent.
func (p *patchPlan) ownedInvolved() {
	if !p.old.hasOwns {
		return
	}
	owned := func(n onehtml.Node) bool {
		steps := 0
		for a := n; a.IsElement(); a = a.Parent() {
			if steps++; steps > maxPatchDepth {
				return true
			}
			if i := a.Index(); i < len(p.old.owner) && p.old.owner[i] >= 0 {
				return true
			}
		}
		return false
	}
	for e := range p.elems {
		if owned(p.doc.NodeAt(int(e))) {
			p.decline("an element owned through aria-owns is involved")
			return
		}
	}
	for t := range p.texts {
		if owned(p.doc.NodeAt(int(t)).Parent()) {
			p.decline("an element owned through aria-owns is involved")
			return
		}
	}
}

// styled marks an element whose style may differ (with everything below it
// when sub).
func (p *patchPlan) styled(e onehtml.Node, sub bool) {
	if !e.IsElement() || !p.attached(e) {
		return
	}
	if _, isNew := p.added[int32(e.Index())]; isNew {
		return
	}
	if !sub && p.sameStyle(e) {
		return
	}
	mark := func(x onehtml.Node) {
		if _, isNew := p.added[int32(x.Index())]; isNew {
			return
		}
		p.seed(int32(x.Index()))
		for c := x.FirstChild(); c.Valid(); c = c.NextSibling() {
			if c.Kind() == onehtml.TextNode {
				p.texts[int32(c.Index())] = struct{}{}
			}
		}
	}
	mark(e)
	if sub {
		for d := range e.Descendants() {
			if d.IsElement() {
				mark(d)
			}
			if len(p.elems)+len(p.texts) > maxPatchNodes {
				p.decline("the edit reaches too many nodes")
				return
			}
		}
	}
}

// sameStyle reports whether an element has the very style it had, with no
// generated content either time: the restyle names the siblings an edit can
// reach through selectors, and most come out unchanged. The cascade gives
// one style for one parent and one set of winning declarations, so equal
// styles are the same value.
func (p *patchPlan) sameStyle(e onehtml.Node) bool {
	idx := e.Index()
	if idx >= p.old.doc.Len() {
		return false
	}
	o := p.old.doc.NodeAt(idx)
	if !o.IsElement() || !p.old.cstyle(o).Same(p.nt.cstyle(e)) {
		return false
	}
	for _, kind := range [...]string{"before", "after"} {
		if p.old.styles.PseudoStyle(o, kind) != nil || p.nt.styles.PseudoStyle(e, kind) != nil {
			return false
		}
	}
	return true
}

// seed marks an existing element to be read again, with the block whose
// inline texts may read it.
func (p *patchPlan) seed(idx int32) {
	if n, ok := p.reread(idx); ok {
		p.regionOf(n)
	}
}

// seedParent marks the parent of a node that came or went to be read again.
// Its own inline content is not read by anything but the run around the node
// that came or went, which the caller records.
func (p *patchPlan) seedParent(idx int32) { p.reread(idx) }

// reread marks an existing element to be read again.
func (p *patchPlan) reread(idx int32) (onehtml.Node, bool) {
	n := p.doc.NodeAt(int(idx))
	if !n.IsElement() {
		return n, false
	}
	if _, isNew := p.added[idx]; isNew {
		return n, false
	}
	if _, ok := p.elems[idx]; !ok {
		p.elems[idx] = struct{}{}
		p.queue = append(p.queue, idx)
		p.seeds = append(p.seeds, idx)
	}
	return n, true
}

// regionOf records what the trimming of texts at a line edge may read about
// n: for a block its whole inline content and the run of inline siblings
// around it, for an inline element the run it belongs to (see runAround).
func (p *patchPlan) regionOf(n onehtml.Node) {
	if !n.IsElement() {
		return
	}
	if p.nt.displayOf(n) != "inline" {
		p.regions[int32(n.Index())] = struct{}{}
	}
	p.runAround(n)
}

// runAround records the run of inline-level siblings around n up to the
// blocks on either side: a text's trimming at a line edge reads its
// neighbours, but not across a block, so a long list of blocks costs nothing
// here. An element inside inline elements is looked for from the outermost
// one, whose siblings form the run.
func (p *patchPlan) runAround(n onehtml.Node) {
	for steps := 0; ; steps++ {
		if steps > maxPatchDepth {
			p.decline("the page is nested very deeply")
			return
		}
		par := n.Parent()
		if !par.IsElement() || p.nt.displayOf(par) != "inline" {
			break
		}
		n = par
	}
	p.runs[int32(n.Index())] = struct{}{}
}

// removedAt records what a removed node may have been read by: the runs of
// its neighbours, and, when a neighbour is not there any more, its parent's
// whole content. root belongs to the old snapshot.
func (p *patchPlan) removedAt(root onehtml.Node) {
	par := p.doc.NodeAt(root.Parent().Index())
	if !par.IsElement() {
		return
	}
	p.runAround(par)
	whole := false
	for _, nb := range [...]onehtml.Node{root.PrevSibling(), root.NextSibling()} {
		if !nb.Valid() {
			continue
		}
		cur := p.doc.NodeAt(nb.Index())
		if !cur.Valid() || cur.Parent().Index() != par.Index() {
			whole = true
			continue
		}
		p.runAround(cur)
	}
	if whole {
		p.regionOf(par)
	}
}

// breaksRun reports whether the node ends a run of inline-level siblings: an
// element laid out as a block or as another box that stands on its own line.
// A floated or positioned element does not; its neighbours share a line.
func (p *patchPlan) breaksRun(c onehtml.Node) bool {
	if !c.IsElement() {
		return false
	}
	d := p.nt.displayOf(c)
	if d == "inline" || d == "contents" || d == "none" || strings.HasPrefix(d, "inline-") || strings.HasPrefix(d, "ruby") {
		return false
	}
	if cs := p.nt.cstyle(c); cs != nil {
		switch cs.Get("position") {
		case "absolute", "fixed":
			return false
		}
		if f := cs.Get("float"); f != "none" && f != "" {
			return false
		}
	}
	return true
}

func (p *patchPlan) addSubtree(root onehtml.Node) {
	p.addedRoots = append(p.addedRoots, int32(root.Index()))
	p.added[int32(root.Index())] = struct{}{}
	if root.IsElement() {
		p.checkElement(root)
		p.noteAdded(root)
	}
	p.runAround(root)
	if root.IsElement() {
		p.regionOf(root)
	}
	for d := range root.Descendants() {
		p.added[int32(d.Index())] = struct{}{}
		if d.IsElement() {
			p.checkElement(d)
			p.noteAdded(d)
		}
		if len(p.added) > maxPatchNodes {
			p.decline("the edit adds too many nodes")
			return
		}
	}
}

// noteAdded records the IDs and references an added element brings.
func (p *patchPlan) noteAdded(n onehtml.Node) {
	if id, ok := n.Get("id"); ok && id != "" {
		p.idAdd = append(p.idAdd, idChange{id, int32(n.Index())})
	}
	if statesRefs(n) {
		p.refsTouch = true
	}
	if p.isLabelish(n) {
		p.labelTouch = true
	}
}

// removeSubtree records the elements of a removed subtree, in the old
// snapshot.
func (p *patchPlan) removeSubtree(root onehtml.Node) {
	p.removedAt(root)
	visit := func(n onehtml.Node) {
		p.removedAll = append(p.removedAll, int32(n.Index()))
		if !n.IsElement() {
			return
		}
		p.checkElement(n)
		if i := n.Index(); p.old.hasOwns && i < len(p.old.owner) {
			// An owner that goes gives what it owned back to its parent, and an
			// owned element that goes leaves its owner.
			if _, owns := p.old.owned[int32(i)]; owns || p.old.owner[i] >= 0 {
				p.decline("an element involved in aria-owns was removed")
			}
		}
		p.removed = append(p.removed, int32(n.Index()))
		if id, ok := n.Get("id"); ok && id != "" {
			p.idRemove = append(p.idRemove, idChange{id, int32(n.Index())})
		}
		if statesRefs(n) {
			p.refsTouch = true
		}
		if n.Is("label") || p.old.labelable(n) {
			p.labelTouch = true
		}
	}
	visit(root)
	for d := range root.Descendants() {
		visit(d)
		if len(p.removed) > maxPatchNodes {
			p.decline("the edit removes too many nodes")
			return
		}
	}
}

// attributes handles an element whose attributes changed.
func (p *patchPlan) attributes(n onehtml.Node, ch onehtml.Change) {
	if !n.IsElement() {
		return
	}
	p.checkElement(n)
	for _, a := range ch.Attrs {
		if a.Namespace != onehtml.NoNamespace {
			p.decline("a namespaced attribute changed")
			return
		}
		name := asciiLower(a.Name)
		ok := patchAttrs[name] || len(name) > 5 && name[:5] == "data-"
		if name == "value" && (n.Is("li") || n.Is("option")) {
			ok = false
		}
		if !ok {
			p.decline("the attribute " + name + " changed")
			return
		}
		if gridAttrNames[name] {
			p.gridDirty[int32(n.Index())] = struct{}{}
		}
		switch name {
		case "id":
			if a.HadOld && a.Old != "" {
				p.idRemove = append(p.idRemove, idChange{a.Old, int32(n.Index())})
			}
			if a.HasNew && a.New != "" {
				p.idAdd = append(p.idAdd, idChange{a.New, int32(n.Index())})
			}
		case "for":
			p.labelTouch = true
			p.refsTouch = true
		default:
			if refAttrs[name] {
				p.refsTouch = true
			}
		}
	}
	if p.isLabelish(n) {
		p.labelTouch = true
	}
	p.seed(int32(n.Index()))
}

// labelTarget finds the element a label labels in the tree t describes.
func (t *AXTree) labelTarget(n onehtml.Node) onehtml.Node {
	var target onehtml.Node
	if f, ok := n.Get("for"); ok {
		if id, ok := t.idOf(f); ok {
			target = t.doc.NodeAt(int(id))
		}
	} else {
		for d := range n.Descendants() {
			if t.labelable(d) {
				target = d
				break
			}
		}
	}
	if target.Valid() && t.labelable(target) {
		return target
	}
	return onehtml.Node{}
}

// closure adds to the elements read again every element that reads them:
// their ancestors (names read contents), the elements naming their IDs, and
// the labels and controls tied to them.
func (p *patchPlan) closure() {
	old, D := p.old, p.doc
	var refs *refIndex
	index := func() *refIndex {
		if refs == nil {
			refs = old.refs()
		}
		return refs
	}
	readers := func(id string) {
		for _, r := range index().by[id] {
			if int(r) < D.Len() {
				p.addReader(D.NodeAt(int(r)))
			}
		}
	}
	// Elements that left the document are read through the ones that named
	// them, and a removed label through the control it labelled.
	for _, r := range p.removed {
		o := old.doc.NodeAt(int(r))
		if id, ok := o.Get("id"); ok && id != "" {
			readers(id)
		}
		if o.Is("label") {
			if tg := old.labelTarget(o); tg.Valid() && tg.Index() < D.Len() {
				p.addReader(D.NodeAt(tg.Index()))
			}
		}
	}
	// Elements that entered the document are read through the ones naming
	// their IDs, and an added label through its control.
	for _, a := range p.idAdd {
		readers(a.id)
	}
	for _, r := range p.addedRoots {
		root := D.NodeAt(int(r))
		check := func(x onehtml.Node) {
			if x.IsElement() && x.Is("label") {
				if tg := p.nt.labelTarget(x); tg.Valid() {
					p.addReader(tg)
				}
			}
		}
		check(root)
		for d := range root.Descendants() {
			check(d)
		}
	}
	for len(p.queue) > 0 {
		if len(p.elems) > maxPatchNodes {
			p.decline("the edit reaches too many nodes")
			return
		}
		idx := p.queue[len(p.queue)-1]
		p.queue = p.queue[:len(p.queue)-1]
		n := D.NodeAt(int(idx))
		p.checkElement(n)
		if p.reason != "" {
			return
		}
		p.addReader(n.Parent())
		// The elements that name this one's ID, before and after.
		for _, id := range p.idsOf(idx) {
			readers(id)
		}
		// An image that fills its figure is named by the caption, so what else
		// the figure holds decides the image's name.
		if n.Is("figure") {
			for c := n.FirstChild(); c.Valid(); c = c.NextSibling() {
				if c.Is("img") {
					p.addReader(c)
				}
			}
		}
		// A label and its control read each other.
		if n.Is("label") {
			if int(idx) < old.doc.Len() {
				if o := old.doc.NodeAt(int(idx)); o.IsElement() {
					if tg := old.labelTarget(o); tg.Valid() && tg.Index() < D.Len() {
						p.addReader(D.NodeAt(tg.Index()))
					}
				}
			}
			if tg := p.nt.labelTarget(n); tg.Valid() {
				p.addReader(tg)
			}
		}
	}
}

// addReader marks an existing element to be read again.
func (p *patchPlan) addReader(x onehtml.Node) {
	if !x.IsElement() || !p.attached(x) {
		return
	}
	xi := int32(x.Index())
	if _, isNew := p.added[xi]; isNew {
		return
	}
	if _, ok := p.elems[xi]; !ok {
		p.elems[xi] = struct{}{}
		p.queue = append(p.queue, xi)
	}
}

// idsOf lists the IDs an element has now and had before the edit.
func (p *patchPlan) idsOf(idx int32) []string {
	var out []string
	if n := p.doc.NodeAt(int(idx)); n.IsElement() {
		if id, ok := n.Get("id"); ok && id != "" {
			out = append(out, id)
		}
	}
	if int(idx) < p.old.doc.Len() {
		if o := p.old.doc.NodeAt(int(idx)); o.IsElement() {
			if id, ok := o.Get("id"); ok && id != "" && (len(out) == 0 || out[0] != id) {
				out = append(out, id)
			}
		}
	}
	return out
}

// gridAttrNames are the attributes that decide where a cell or row sits in
// its table.
var gridAttrNames = setOf(`colspan rowspan aria-rowindex aria-colindex aria-rowcount aria-colcount aria-rowspan aria-colspan`)

// widgets reads again what a control reads from the elements around it:
// everything of a select (its value is its selected option, and an option's
// state counts its siblings), everything of a fieldset or details that was
// itself touched (a disabled fieldset disables the controls inside it, a
// closed details hides them), and the summaries of a details whose children
// changed.
func (p *patchPlan) widgets() {
	D := p.doc
	touched := make([]int32, 0, len(p.elems)+len(p.structural))
	for e := range p.elems {
		touched = append(touched, e)
	}
	for e := range p.structural {
		if _, ok := p.elems[e]; !ok {
			touched = append(touched, e)
		}
	}
	slices.Sort(touched)
	all := func(n onehtml.Node) {
		for d := range n.Descendants() {
			if d.IsElement() {
				p.seed(int32(d.Index()))
			}
			if len(p.elems) > maxPatchNodes {
				p.decline("the edit reaches too many nodes")
				return
			}
		}
	}
	for _, e := range touched {
		n := D.NodeAt(int(e))
		if !n.IsElement() || p.reason != "" {
			continue
		}
		steps := 0
		for a := n; a.IsElement(); a = a.Parent() {
			if steps++; steps > maxPatchDepth {
				p.decline("the page is nested very deeply")
				return
			}
			if a.Is("select") {
				all(a)
				break
			}
		}
		switch {
		case n.Is("fieldset") || n.Is("details"):
			all(n)
		}
	}
}
