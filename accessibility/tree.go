// Package accessibility computes the accessibility tree a browser exposes to
// assistive technology, from a parsed onehtml document and its style cascade:
// roles, accessible names and descriptions, states and properties, and the
// tree structure with aria-owns. Names, roles and properties follow WAI-ARIA
// 1.2, HTML-AAM, Core-AAM and the Accessible Name and Description
// Computation 1.2, and where those leave a choice, what Chrome reports.
//
// The happy path is [Tree]:
//
//	doc, _ := onehtml.Parse(r)
//	tree, _ := accessibility.Tree(doc)
//	for n := range tree.Nodes() { fmt.Println(n.Role(), n.Name()) }
//
// Nothing here runs script or fetches anything. Rendered facts from a
// browser, when the caller has them, refine the choices that depend on layout
// ([WithFacts]).
package accessibility

import (
	"context"
	"errors"
	"iter"
	"sync"
	"sync/atomic"

	"recursiveai.org/go/onehtml"
)

// Hidden-status bits of a DOM node (see AXTree.Hidden).
const (
	hDisplay uint8 = 1 << iota // not rendered: display none, hidden, template, closed details
	hAria                      // aria-hidden="true" on the node or an ancestor
	hInert                     // inert on the node or an ancestor
	hVis                       // visibility hidden or collapse
)

// ErrFacts is returned (wrapped) when rendered facts do not describe the
// document they were given with.
var ErrFacts = errors.New("accessibility: rendered facts do not match the document")

type config struct {
	styles       *onehtml.Styles
	ctx          onehtml.StyleContext
	facts        *Facts
	baseURL      string
	maxNameWork  int
	maxIDRefs    int
	maxOwnsWork  int
	maxNameLen   int
	maxTotalName int
	cancel       context.Context
	lazyAt       int // documents with at least this many nodes build lazily; negative: never
}

// Option configures [Tree].
type Option func(*config)

// WithStyles supplies the cascade to read display, visibility, generated
// content and the like. The default is the document's cascade under the
// default style context.
func WithStyles(s *onehtml.Styles) Option { return func(c *config) { c.styles = s } }

// WithStyleContext sets the style context the default cascade is computed under
// (for example the focused element). It is ignored when [WithStyles] is given.
func WithStyleContext(ctx onehtml.StyleContext) Option { return func(c *config) { c.ctx = ctx } }

// WithFacts supplies the layout facts of a browser capture of this document.
// With facts the tree applies the choices a browser makes once layout is
// known: which generic containers are left out, layout tables, list markers
// and layout-dependent hiding.
func WithFacts(f *Facts) Option { return func(c *config) { c.facts = f } }

// WithBaseURL sets the URL relative links and image sources resolve against
// for the url property.
func WithBaseURL(u string) Option { return func(c *config) { c.baseURL = u } }

// WithMaxNameWork bounds the node visits (and 64-byte pieces of text copied)
// all name computations of one tree may make together (default 4 million). A
// name that reaches the bound is cut short and [AXTree.LimitReached] reports
// it. A bound of zero or less cuts every name short.
func WithMaxNameWork(n int) Option { return func(c *config) { c.maxNameWork = n } }

// WithCancel lets ctx stop the build: [Tree] looks at it every few thousand
// steps and returns ctx's error. It has no effect on reads of the tree once
// built, nor on [AXTree.Update]. Styles the caller supplies with [WithStyles]
// are stopped by their own context. A nil ctx, the default, never stops.
func WithCancel(ctx context.Context) Option { return func(c *config) { c.cancel = ctx } }

// cancelled unwinds a build whose context is done.
type cancelled struct{ err error }

// poll looks at the context of [WithCancel] every 256 steps of the build.
func (t *AXTree) poll() {
	if t.cfg.cancel == nil {
		return
	}
	if t.polls&255 == 0 {
		if err := t.cfg.cancel.Err(); err != nil {
			panic(cancelled{err})
		}
	}
	t.polls++
}

// buildCancellable builds the tree unless its context ends first.
func (t *AXTree) buildCancellable() (err error) {
	defer func() {
		if v := recover(); v != nil {
			c, ok := v.(cancelled)
			if !ok {
				panic(v)
			}
			err = c.err
		}
		t.cfg.cancel = nil // later reads are not stopped
	}()
	t.poll()
	t.build()
	return nil
}

// WithMaxTotalNameLength bounds the bytes of all names and descriptions one
// tree holds, counting a string shared by several nodes each time. From the
// first that would pass it, no more are held (they read as empty) and
// [AXTree.LimitReached] reports true. Default 32 MiB; zero or less holds
// none. It does not bound [AXTree.Name] and [AXTree.Description].
func WithMaxTotalNameLength(n int) Option { return func(c *config) { c.maxTotalName = n } }

// WithMaxNameLength cuts every accessible name and description to n UTF-16
// code units (default 1,048,576) and reports the cut through
// [AXTree.LimitReached]. A value of zero or less leaves names empty.
func WithMaxNameLength(n int) Option { return func(c *config) { c.maxNameLen = n } }

// WithMaxIDReferences bounds how many ID references of one attribute
// (aria-labelledby, aria-describedby, aria-owns and the relations) are read;
// later ones are ignored and [AXTree.LimitReached] reports it. The default is
// 4096.
func WithMaxIDReferences(n int) Option { return func(c *config) { c.maxIDRefs = n } }

// WithMaxOwnsWork bounds the steps the aria-owns pass may take in all (the
// default is 16 million); beyond it no further aria-owns is honoured and
// [AXTree.LimitReached] reports it.
func WithMaxOwnsWork(n int) Option { return func(c *config) { c.maxOwnsWork = n } }

// DefaultLazyBuildThreshold is the number of document nodes from which [Tree]
// builds lazily unless [WithLazyBuild] says otherwise.
const DefaultLazyBuildThreshold = 8192

// lazyWorkPerNode is how many name-computation steps per document node the
// work limit must allow for a tree to be built lazily. Below it the names of
// the whole page could reach the limit, and which names are cut short then
// depends on the order they are worked out in, so the tree is built whole.
const lazyWorkPerNode = 16

// WithLazyBuild sets the size from which a tree is built lazily: a document of
// at least threshold nodes gets its structure, hidden status and roles when
// [Tree] returns, and each node's name, description, value, properties and
// position the first time they are read. Every answer equals the one of a
// whole build, except on a page whose names reach a limit: which of them are
// then cut short follows the order they are read in. The default is [DefaultLazyBuildThreshold]; a negative
// threshold never builds lazily and zero always does. A tree is built whole
// regardless when rendered facts are given and when the work limit
// ([WithMaxNameWork]) is below sixteen steps per document node, since names
// that could reach it must be worked out in tree order to be cut short in the
// same places. A lazy tree answers [AXTree.LimitReached] by working out every
// name.
func WithLazyBuild(threshold int) Option { return func(c *config) { c.lazyAt = threshold } }

// nodeKind says what an accessibility node stands for.
type nodeKind uint8

const (
	kDocument nodeKind = iota
	kElement
	kText
	kGenerated
)

type axNode struct {
	dom     int32 // arena index of the DOM node, -1 for a generated node
	kind    nodeKind
	role    string
	chrome  string
	ignored bool
	reasons []string
	name    string
	desc    string
	value   string
	hasVal  bool
	props   []Property
	parent  int32
	kids    []int32
	depth   int32
	nameSrc nameResult
	pos     int32
	size    int32
	det     uint32 // 1 once name, description, value and properties are made (lazy trees)
}

// AXTree is the accessibility tree of one document under one style context.
// It is immutable once built and safe for concurrent reads.
type AXTree struct {
	doc    *onehtml.Document
	styles *onehtml.Styles
	cfg    config

	nodes []axNode
	byDOM []int32

	// Per DOM node, indexed by arena index.
	hid   []uint8
	roles []roleInfo
	cs    []*onehtml.ComputedStyle
	csOK  []bool

	owner    []int32
	owned    map[int32][]int32
	labelMap map[int32][]int32
	cvRoot   map[int32]bool
	selMemo  map[int32]bool
	editMemo []uint8
	langDone []bool
	langVal  []string
	encl     [3][]int32

	actStamp  []uint32 // name computation: nodes active in the current run
	actGen    uint32
	nameStack []nframe
	mu        sync.Mutex // Name and Description share caches and the work count
	popOnce   sync.Once
	popOpen   map[int]bool
	formOnce  sync.Once
	formAssoc map[onehtml.Node]bool // the style context's form-associated elements
	locOnce   sync.Once
	locIx     *onehtml.LocatorIndex
	labelUsed map[int32]bool
	selOpts   map[int][]onehtml.Node
	radioSet  map[radioKey]bool // radio groups with a checked button
	radioReq  map[radioKey]bool // radio groups with a required button

	pseudoCache map[int32]pseudoText
	counterText map[int32]pseudoText

	work     int
	limitHit bool

	// spentBefore is the work of the nodes a lazy tree made earlier: with
	// work it is what the whole tree has used of its limit.
	spentBefore int
	memo        map[memoKey]string
	memoBytes   int
	memoOn      bool // roles are final, so contributions may be kept
	textTotal   int  // bytes of the names and descriptions held
	textFull    bool
	long        [2]struct{ in, out string } // see collapsed
	longNext    int
	dataRows    sync.Map // row index to whether it has a td; see hasDataCell
	polls       int      // steps of the build since it started; see poll

	facts *factsView

	focus       focusInfo
	diag        diagInfo
	ownsIgnored []int32 // aria-owns owners with a reference not honoured
	hasOwns     bool    // some element states aria-owns
	dupIDs      bool    // some ID is carried by more than one element
	ref         refState
	baseOnce    sync.Once
	base        string
	update      UpdateInfo

	// A lazy tree makes the details of a node (name, description, value and
	// properties) when the node is first read, and the sets and grids of the
	// whole tree when the first position or grid fact is. lz guards that
	// work and the copying of nodes a patch makes; it is taken before mu.
	lazy     bool
	lz       sync.Mutex
	setsDone atomic.Bool
	gridDone atomic.Bool
	allDone  atomic.Bool
	// A patch leaves the positions in sets and the table facts of the places
	// an edit reached to be worked out when first read: pend says some are
	// waiting, and pendSets and pendGrid name them by the DOM index of the
	// container or table whose subtree is to be numbered again. Guarded by lz.
	pend     atomic.Bool
	pendSets map[int32]struct{}
	pendGrid map[int32]struct{}
	counters sync.Once // whether a pseudo-element content reads a counter
	countMay bool

	kidPool []int32 // spare room for child lists while the tree is built
}

// idOf is the element an ID names: the first in tree order, as the document's
// own index gives it.
func (t *AXTree) idOf(id string) (int32, bool) {
	if n := t.doc.ElementByID(id); n.Valid() {
		return int32(n.Index()), true
	}
	return -1, false
}

// ErrNoDocument is returned by [Tree] for a nil or zero document.
var ErrNoDocument = errors.New("accessibility: nil document")

// radioKey names a radio button group: the form (or -1) and the name.
type radioKey struct {
	form int32
	name string
}

// Tree builds the accessibility tree of the document.
//
// It uses the document's cascade under the default style context unless
// [WithStyles] or [WithStyleContext] say otherwise. The tree keeps ignored nodes,
// each with its reasons, and their children stay their children; use
// [AXTree.Nodes] with [Node.Ignored] to prune. Tree returns an error only for
// rendered facts that do not match the document, or [ErrNoDocument] for a nil
// or zero document.
//
// The work is CPU-bound and grows with the page; [WithCancel] stops it early.
func Tree(doc *onehtml.Document, opts ...Option) (*AXTree, error) {
	cfg := config{maxNameWork: 4 << 20, maxIDRefs: 4096, maxOwnsWork: 16 << 20, maxNameLen: 1 << 20, maxTotalName: 32 << 20, lazyAt: DefaultLazyBuildThreshold}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return newTree(doc, cfg)
}

func newTree(doc *onehtml.Document, cfg config) (*AXTree, error) {
	if doc == nil || doc.Len() == 0 {
		return nil, ErrNoDocument
	}
	t := &AXTree{doc: doc, cfg: cfg, styles: cfg.styles}
	own := t.styles == nil
	if own {
		t.styles = doc.Style(onehtml.WithStyleContext(cfg.ctx), onehtml.WithStyleCancel(cfg.cancel))
	}
	if cfg.facts != nil {
		fv, err := cfg.facts.bind(doc, nil)
		if err != nil {
			return nil, err
		}
		t.facts = fv
	}
	t.lazy = cfg.facts == nil && cfg.lazyAt >= 0 && doc.Len() >= cfg.lazyAt && cfg.maxNameWork >= lazyWorkPerNode*doc.Len()
	if err := t.buildCancellable(); err != nil {
		return nil, err
	}
	if own && cfg.cancel != nil {
		// Matching may have stopped after the build last looked: such a tree
		// would be built on part of the style rules.
		if err := cfg.cancel.Err(); err != nil {
			return nil, err
		}
		t.styles.SetCancel(nil) // later reads are not stopped
	}
	return t, nil
}

// Document returns the document the tree describes.
func (t *AXTree) Document() *onehtml.Document {
	if t == nil {
		return nil
	}
	return t.doc
}

// ok reports whether t was built by [Tree]; a nil or zero AXTree is empty.
func (t *AXTree) ok() bool { return t != nil && t.doc != nil }

// LimitReached reports whether a work limit cut a name short.
func (t *AXTree) LimitReached() bool {
	if t == nil {
		return false
	}
	t.fillAll()
	return t.limitHit
}

func (t *AXTree) cstyle(n onehtml.Node) *onehtml.ComputedStyle {
	i := n.Index()
	if i >= len(t.cs) {
		return t.styles.ComputedStyle(n)
	}
	if !t.csOK[i] {
		t.cs[i] = t.styles.ComputedStyle(n)
		t.csOK[i] = true
	}
	return t.cs[i]
}

func (t *AXTree) roleOf(n onehtml.Node) string {
	if i := n.Index(); n.IsElement() && i < len(t.roles) {
		return t.roles[i].role
	}
	return ""
}

func (t *AXTree) chromeRoleOf(n onehtml.Node) string {
	if i := n.Index(); n.IsElement() && i < len(t.roles) {
		return t.roles[i].chrome
	}
	return ""
}

func (t *AXTree) ownerOf(idx int) (int32, bool) {
	if idx < len(t.owner) && t.owner[idx] >= 0 {
		return t.owner[idx], true
	}
	return -1, false
}

// next advances a pre-order walk of the DOM below root without recursion. It
// returns the next node, or the zero Node at the end. skip says the children
// of n are not entered.
func nextNode(n, root onehtml.Node, skip bool) onehtml.Node {
	if !skip {
		if c := firstKid(n); c.Valid() {
			return c
		}
	}
	for n.Valid() && n.Index() != root.Index() {
		if s := nextOf(n); s.Valid() {
			return s
		}
		n = parentOf(n)
	}
	return onehtml.Node{}
}

func (t *AXTree) build() {
	N := t.doc.Len()
	t.hid = make([]uint8, N)
	t.roles = make([]roleInfo, N)
	t.cs = make([]*onehtml.ComputedStyle, N)
	t.csOK = make([]bool, N)
	t.owner = make([]int32, N)
	for i := range t.owner {
		t.owner[i] = -1
	}
	t.cvRoot = map[int32]bool{}
	t.dupIDs = t.doc.HasDuplicateIDs()
	t.passHidden()
	t.passOwns()
	t.passRoles()
	t.applyLayoutTables()
	t.applySVG()
	t.memoOn = keepNames
	t.passNodes()
	t.kidPool = nil
	if !t.lazy {
		t.passDetails()
	}
}

// passHidden computes the hidden status of every element and text node.
func (t *AXTree) passHidden() {
	root := t.doc.Root()
	for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
		t.hideNode(n)
	}
}

// hideNode computes the hidden status of one element or text node from its
// parent's, which must be known already.
func (t *AXTree) hideNode(n onehtml.Node) {
	t.poll()
	root := t.doc.Root()
	idx := n.Index()
	p := parentOf(n)
	var pb uint8
	if p.Valid() && p.Index() != root.Index() {
		pb = t.hid[p.Index()]
	}
	switch n.Kind() {
	case onehtml.TextNode:
		t.hid[idx] = pb
		if p.Is("details") && !p.Has("open") {
			// Text inside a closed details is not rendered.
			t.hid[idx] |= hDisplay
		}
	case onehtml.ElementNode:
		b := pb &^ hVis
		cs := t.cstyle(n)
		own := cs.Get("display") == "none"
		if n.Is("template") || n.Is("noscript") {
			own = true
		}
		if own && n.Is("area") && hasAncestor(n, "map") {
			own = false
		}
		if p.Is("details") && !p.Has("open") && !t.isFirstSummary(n) {
			own = true
		}
		if t.cvRoot[int32(p.Index())] {
			own = true
		}
		if !own && t.noBox(n) {
			own = true
		}
		if own {
			b |= hDisplay
		}
		// content-visibility: hidden keeps the element and drops its contents.
		if cs.Get("content-visibility") == "hidden" {
			t.cvRoot[int32(idx)] = true
		}
		if v := cs.Get("visibility"); v == "hidden" || v == "collapse" {
			b |= hVis
		}
		if v, ok := n.Get("aria-hidden"); ok && asciiLower(trimSpace(v)) == "true" {
			b |= hAria
		}
		if n.Has("inert") {
			b |= hInert
		}
		t.hid[idx] = b
	}
}

// passOwns resolves aria-owns (WAI-ARIA 1.2 6.6.6; Core-AAM 5.2).
func (t *AXTree) passOwns() {
	root := t.doc.Root()
	work := 0
	for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
		if !n.IsElement() {
			continue
		}
		v, ok := n.Get("aria-owns")
		if !ok {
			continue
		}
		t.hasOwns = true
		idx := int32(n.Index())
		if t.hid[idx]&(hDisplay|hAria|hInert) != 0 {
			continue
		}
		for i, id := range fields(v) {
			if i >= t.cfg.maxIDRefs {
				t.limitHit = true
				break
			}
			tg, ok := t.idOf(id)
			if !ok || tg == idx {
				continue
			}
			if t.owner[tg] >= 0 {
				t.ownsIgnored = append(t.ownsIgnored, idx)
				continue
			}
			tn := t.doc.NodeAt(int(tg))
			if parentOf(tn).Kind() == onehtml.DocumentNode {
				continue
			}
			if t.hid[tg]&(hDisplay|hVis) != 0 {
				continue
			}
			// The target must not be an ancestor of the owner in the tree built so far.
			cycle := false
			for a := idx; a >= 0; {
				work++
				if work > t.cfg.maxOwnsWork {
					t.limitHit = true
					cycle = true
					break
				}
				if a == tg {
					cycle = true
					break
				}
				if o := t.owner[a]; o >= 0 {
					a = o
				} else if p := parentOf(t.doc.NodeAt(int(a))); p.IsElement() {
					a = int32(p.Index())
				} else {
					break
				}
			}
			if cycle {
				continue
			}
			t.owner[tg] = idx
			if t.owned == nil {
				t.owned = map[int32][]int32{}
			}
			t.owned[idx] = append(t.owned[idx], tg)
			t.rebaseAria(tn, t.hid[idx]&hAria)
		}
	}
}

// rebaseAria recomputes aria-hidden for an owned element and its subtree: an
// owned element is hidden by aria-hidden through its owner, not through the
// DOM ancestors it left (WAI-ARIA 1.2 6.6.6).
func (t *AXTree) rebaseAria(n onehtml.Node, inherited uint8) {
	var stack []onehtml.Node
	bits := map[int]uint8{n.Index(): inherited}
	stack = append(stack, n)
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		in := bits[cur.Index()]
		b := in
		if v, ok := cur.Get("aria-hidden"); ok && asciiLower(trimSpace(v)) == "true" && cur.IsElement() {
			b = hAria
		}
		t.hid[cur.Index()] = t.hid[cur.Index()]&^hAria | b
		for c := range flatKids(cur) {
			bits[c.Index()] = b
			stack = append(stack, c)
		}
	}
}

// passRoles computes every element's role. Landmark roles that need an
// accessible name are decided in a second step, after names can be computed.
func (t *AXTree) passRoles() {
	root := t.doc.Root()
	var needName []onehtml.Node
	for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
		if !n.IsElement() {
			continue
		}
		t.poll()
		used := false
		ri := t.computeRole(n, func() bool { used = true; return true })
		t.roles[n.Index()] = ri
		if used {
			needName = append(needName, n)
		}
	}
	// An aria-owns target's role may depend on its owner, which can come later
	// in the document than the target.
	for _, tgs := range t.owned {
		for _, tg := range tgs {
			if n := t.doc.NodeAt(int(tg)); n.Is("li") {
				t.roles[tg] = t.computeRole(n, func() bool { return false })
			}
		}
	}
	t.roleNames(needName)
}

// roleNames decides again the roles of the elements that asked whether they
// have a name, now that the roles of the others are known.
func (t *AXTree) roleNames(needName []onehtml.Node) {
	if len(needName) == 0 {
		return
	}
	var changed []onehtml.Node
	for _, n := range needName {
		before := t.roles[n.Index()].role
		t.roles[n.Index()] = t.computeNamedRole(n)
		if t.roles[n.Index()].role != before {
			changed = append(changed, n)
		}
	}
	t.recontext(changed)
	t.work = 0
}

// computeNamedRole is computeRole with the name looked for where the role
// depends on having one.
func (t *AXTree) computeNamedRole(n onehtml.Node) roleInfo {
	var memo, have bool
	return t.computeRole(n, func() bool {
		if !have {
			memo = t.computeName(n).text != ""
			have = true
		}
		return memo
	})
}

// readsAncestorRoles reports whether an element's role can depend on the role
// of an element around it: list items, the parts of a table, and explicit
// roles (an option needs a list box).
func readsAncestorRoles(n onehtml.Node) bool {
	switch n.Name() {
	case "li", "td", "th", "tr", "tbody", "thead", "tfoot":
		return true
	}
	return n.Has("role")
}

// recontext decides again the roles that follow the roles around them, below
// the elements whose role changed once their name was looked for: a list item
// or an option inside an unnamed region was first judged as inside a region.
// The elements in changed come with ancestors first.
func (t *AXTree) recontext(changed []onehtml.Node) {
	if len(changed) == 0 {
		return
	}
	// An element below one already walked is done: so each is read once,
	// however the changed elements nest.
	seen := make([]bool, t.doc.Len())
	var stack []onehtml.Node
	for _, c := range changed {
		if seen[c.Index()] {
			continue
		}
		stack = append(stack[:0], c)
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if seen[n.Index()] {
				continue
			}
			seen[n.Index()] = true
			// A parent is read before its children, which may follow it.
			if n != c && readsAncestorRoles(n) {
				t.roles[n.Index()] = t.computeNamedRole(n)
			}
			for k := range flatKids(n) {
				if k.IsElement() {
					stack = append(stack, k)
				}
			}
			for _, id := range t.owned[int32(n.Index())] {
				stack = append(stack, t.doc.NodeAt(int(id)))
			}
		}
	}
}

// Nodes yields every node in tree order (pre-order), the document node first.
// Ignored nodes are included; their children follow them.
func (t *AXTree) Nodes() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		if !t.ok() {
			return
		}
		for i := range t.nodes {
			if !yield(Node{t, int32(i)}) {
				return
			}
		}
	}
}

// Root returns the node of the document.
func (t *AXTree) Root() Node {
	if !t.ok() || len(t.nodes) == 0 {
		return Node{}
	}
	return Node{t, 0}
}

// Len returns the number of nodes, ignored ones included.
func (t *AXTree) Len() int {
	if !t.ok() {
		return 0
	}
	return len(t.nodes)
}

// NodeFor returns the tree node of a DOM node, and false when it has none (it
// is not rendered, or the tree leaves it out).
func (t *AXTree) NodeFor(n onehtml.Node) (Node, bool) {
	if !t.ok() || n.Document() != t.doc || n.Index() >= len(t.byDOM) {
		return Node{}, false
	}
	if id := t.byDOM[n.Index()]; id >= 0 {
		return Node{t, id}, true
	}
	return Node{}, false
}

// Name returns the accessible name of any element of the document, whether or
// not it has a node in the tree: an element that is hidden or ignored still
// has the name the algorithm gives it.
func (t *AXTree) Name(n onehtml.Node) string {
	if !t.ok() || !n.IsElement() || n.Document() != t.doc {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	defer t.ownBudget()()
	return t.computeName(n).text
}

// ownBudget gives one call a work limit of its own and returns what puts the
// tree's count back.
func (t *AXTree) ownBudget() func() {
	before, work := t.spentBefore, t.work
	t.spentBefore, t.work = 0, 0
	return func() { t.spentBefore, t.work = before, work }
}

// Description returns the accessible description of any element.
func (t *AXTree) Description(n onehtml.Node) string {
	if !t.ok() || !n.IsElement() || n.Document() != t.doc {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	defer t.ownBudget()()
	return t.computeDescription(n, t.computeName(n))
}

// Node is a handle on one node of an [AXTree]. The zero Node is invalid.
type Node struct {
	t  *AXTree
	id int32
}

// noNode is what the zero Node reads as: every method of an invalid Node
// answers with empty values instead of panicking.
var noNode = axNode{dom: -1, parent: -1}

func (n Node) rec() *axNode {
	if n.t == nil || n.id < 0 || int(n.id) >= len(n.t.nodes) {
		return &noNode
	}
	return &n.t.nodes[n.id]
}

// Valid reports whether the handle refers to a node. Every other method of
// the zero Node is safe and answers with an empty value.
func (n Node) Valid() bool { return n.t != nil }

// Index is the node's position in tree order, or -1 for the zero Node.
func (n Node) Index() int {
	if n.t == nil {
		return -1
	}
	return int(n.id)
}

// DOM returns the DOM node the tree node stands for: the element, the text
// node, or the document. It is the zero node for a generated node (a list
// marker or a drop-down's popup), which has no DOM node of its own.
func (n Node) DOM() onehtml.Node {
	if d := n.rec().dom; d >= 0 {
		return n.t.doc.NodeAt(int(d))
	}
	return onehtml.Node{}
}

// Locator returns the selector that names the node's element durably, the
// one [onehtml.LocatorIndex.Locator] gives for it in the tree's document. It
// reports false for nodes without an element (the document, text, generated
// nodes) and for elements that have no locator. The index of the document is
// built on the first call.
func (n Node) Locator() (string, bool) {
	el := n.DOM()
	if !el.IsElement() {
		return "", false
	}
	n.t.locOnce.Do(func() { n.t.locIx = onehtml.NewLocatorIndex(n.t.doc) })
	return n.t.locIx.Locator(el)
}

// IsGenerated reports whether the browser made the node up from layout.
func (n Node) IsGenerated() bool { return n.rec().kind == kGenerated }

// IsText reports whether the node is static text.
func (n Node) IsText() bool { return n.rec().kind == kText }

// Role returns the Core-AAM computed role: "button", "generic", "none",
// "StaticText" for text, "RootWebArea" for the document. A node of an element
// with no role of its own has the empty role unless it is ignored, when it is
// "none".
func (n Node) Role() string { return n.rec().role }

// ChromeRole returns the role as Chrome reports it, including its internal
// roles (LabelText, LayoutTable, ListMarker, ...); equal to [Node.Role] when
// Chrome has no other name.
func (n Node) ChromeRole() string {
	if c := n.rec().chrome; c != "" {
		return c
	}
	return n.rec().role
}

// Ignored reports whether the node is not exposed to assistive technology.
func (n Node) Ignored() bool { return n.rec().ignored }

// IgnoredReasons lists why a node is ignored, strongest first, using Chrome's
// names (ariaHiddenElement, presentationalRole, uninteresting, ...).
func (n Node) IgnoredReasons() []string { return n.rec().reasons }

// Name returns the accessible name, white space collapsed.
func (n Node) Name() string { return n.full().name }

// Description returns the accessible description.
func (n Node) Description() string { return n.full().desc }

// Value returns the widget value (the text of a text field, the value of a
// range, the selected option of a combo box) and whether the node has one.
func (n Node) Value() (string, bool) {
	r := n.full()
	return r.value, r.hasVal
}

// Properties returns the states and properties the node states, under
// Chrome's names, in a fixed order.
func (n Node) Properties() []Property { return n.full().props }

// Property returns one property by name.
func (n Node) Property(name string) (Property, bool) {
	for _, p := range n.full().props {
		if p.Name == name {
			return p, true
		}
	}
	return Property{}, false
}

// Depth returns the nesting depth of the node; the document is 0.
func (n Node) Depth() int { return int(n.rec().depth) }

// Parent returns the parent node, or the zero Node for the document.
func (n Node) Parent() Node {
	if n.t == nil || n.id == 0 {
		return Node{}
	}
	return Node{n.t, n.rec().parent}
}

// Children iterates the children in tree order, ignored ones included.
func (n Node) Children() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for _, c := range n.rec().kids {
			if !yield(Node{n.t, c}) {
				return
			}
		}
	}
}

// Exposed iterates the children as assistive technology sees them: an
// ignored child is replaced by its own exposed children.
func (n Node) Exposed() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		type frame struct {
			kids []int32
			i    int
		}
		stack := []frame{{n.rec().kids, 0}}
		for len(stack) > 0 {
			f := &stack[len(stack)-1]
			if f.i >= len(f.kids) {
				stack = stack[:len(stack)-1]
				continue
			}
			c := Node{n.t, f.kids[f.i]}
			f.i++
			if c.rec().ignored {
				stack = append(stack, frame{c.rec().kids, 0})
				continue
			}
			if !yield(c) {
				return
			}
		}
	}
}

// PropKind is the type of a property value.
type PropKind uint8

// Property value kinds.
const (
	PropBool PropKind = iota
	PropInt
	PropNumber
	PropString
)

// Property is one state or property of a node: Chrome's name and a typed
// value. Tristate and token values are strings ("true", "false", "mixed",
// "horizontal").
type Property struct {
	Name string
	Kind PropKind
	Bool bool
	Num  float64
	Str  string
}

func pBool(name string, v bool) Property   { return Property{Name: name, Kind: PropBool, Bool: v} }
func pStr(name, v string) Property         { return Property{Name: name, Kind: PropString, Str: v} }
func pInt(name string, v int) Property     { return Property{Name: name, Kind: PropInt, Num: float64(v)} }
func pNum(name string, v float64) Property { return Property{Name: name, Kind: PropNumber, Num: v} }
func pTri(name string, v string) Property  { return Property{Name: name, Kind: PropString, Str: v} }

// String formats the value: true or false for booleans, the number for numeric properties, the text otherwise.
func (p Property) String() string {
	switch p.Kind {
	case PropBool:
		if p.Bool {
			return "true"
		}
		return "false"
	case PropInt, PropNumber:
		return formatNum(p.Num)
	}
	return p.Str
}

// Position returns the position in set and the set size of a list item, tab,
// option, radio button, menu item or tree item. ok is false for other nodes.
// In a tree made by an update, the first read works out the sets the edit
// reached, as a whole build works them out; later reads are lookups.
func (n Node) Position() (pos, size int, ok bool) {
	if n.t != nil {
		n.t.ensureSets()
	}
	r := n.rec()
	if r.pos == 0 {
		return 0, 0, false
	}
	return int(r.pos), int(r.size), true
}
