package accessibility

import (
	"iter"
	"sort"
	"sync"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/internal/whatwgurl"
)

// Autofocus reports whether the node's element has the autofocus attribute
// (HTML section 6.6.4).
func (n Node) Autofocus() bool {
	d := n.DOM()
	return d.IsElement() && d.Has("autofocus")
}

// Labels iterates the label elements of a labelable form control, in document
// order: those that name it through for or by containing it (HTML section
// 4.10.4). Other nodes have none.
func (n Node) Labels() iter.Seq[onehtml.Node] {
	return func(yield func(onehtml.Node) bool) {
		r := n.rec()
		if r.kind != kElement {
			return
		}
		for _, l := range n.t.labelsOfLocked(r.dom) {
			if !yield(n.t.doc.NodeAt(int(l))) {
				return
			}
		}
	}
}

// labelsOfLocked is labelsOf for callers that may race: the label map is
// built once under the tree's lock.
func (t *AXTree) labelsOfLocked(idx int32) []int32 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.labelsOf(idx)
}

// RoleOrigin says how the node's element got its role. It is empty for text,
// generated nodes and the document.
func (n Node) RoleOrigin() RoleOrigin {
	r := n.rec()
	if r.kind != kElement {
		return ""
	}
	return n.t.roles[r.dom].origin
}

// Relation is one kind of ID-reference relation of an element.
type Relation struct {
	// Kind is one of "labelledby", "describedby", "controls", "details",
	// "errormessage", "flowto", "activedescendant" and "owns".
	Kind string
	// Targets are the elements the IDs name, in attribute order, each once.
	// An ID names the first element of the document that carries it, whether
	// or not that element has a node in the tree.
	Targets []onehtml.Node
	// Broken are the IDs that name no element, in attribute order.
	Broken []string
}

var relationAttrs = [...]struct{ kind, attr string }{
	{"labelledby", "aria-labelledby"},
	{"describedby", "aria-describedby"},
	{"controls", "aria-controls"},
	{"details", "aria-details"},
	{"errormessage", "aria-errormessage"},
	{"flowto", "aria-flowto"},
	{"activedescendant", "aria-activedescendant"},
	{"owns", "aria-owns"},
}

// Relations lists the relations the node's element states, in the order
// labelledby, describedby, controls, details, errormessage, flowto,
// activedescendant, owns. The list attribute of an input counts as controls.
// For owns only the elements the tree adopted are targets (an element
// another one already owns, or one that would form a cycle, is left out).
// The number of IDs read per attribute is bounded by [WithMaxIDReferences].
func (n Node) Relations() []Relation {
	r := n.rec()
	if r.kind != kElement {
		return nil
	}
	t := n.t
	el := t.doc.NodeAt(int(r.dom))
	var out []Relation
	for _, ra := range relationAttrs {
		v, ok := el.Get(ra.attr)
		if ra.kind == "controls" && el.Is("input") {
			if l, has := el.Get("list"); has && !ok {
				v, ok = l, true
			}
		}
		var invoked onehtml.Node
		if ra.kind == "details" && !ok {
			// A popover invoker points at its popover while it shows, unless the
			// author names something else with aria-details.
			if tg, inv := t.popoverInvokerTarget(el); inv && t.popoverShowing(tg) {
				invoked, ok = tg, true
			}
		}
		if !ok {
			continue
		}
		rel := Relation{Kind: ra.kind}
		if invoked.Valid() {
			rel.Targets = append(rel.Targets, invoked)
			out = append(out, rel)
			continue
		}
		seen := map[string]bool{}
		for i, id := range fields(v) {
			if i >= t.cfg.maxIDRefs {
				break
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			tg, found := t.idOf(id)
			if !found {
				rel.Broken = append(rel.Broken, id)
				continue
			}
			if ra.kind == "owns" && t.owner[tg] != r.dom {
				continue
			}
			rel.Targets = append(rel.Targets, t.doc.NodeAt(int(tg)))
		}
		out = append(out, rel)
	}
	return out
}

// Focus describes how an element takes part in sequential keyboard focus.
type Focus struct {
	// TabIndex is the parsed tabindex attribute; without one, 0 for an
	// element that is focusable by its markup and -1 otherwise.
	TabIndex int
	// Focusable is true when the element can take focus: focusable by markup
	// (HTML section 6.6.3), rendered, not visibility hidden, not inert and
	// not disabled. aria-hidden does not prevent focus.
	Focusable bool
	// Tabbable is true when Sequential focus reaches it: focusable with a
	// non-negative TabIndex.
	Tabbable bool
	// SequentialIndex is the position in [AXTree.FocusOrder], or -1.
	SequentialIndex int
}

type focusInfo struct {
	once  sync.Once
	order []int32
	seq   map[int32]int
}

func (t *AXTree) isFocusable(n onehtml.Node) bool {
	return t.focusableByMarkup(n) && t.hid[n.Index()]&(hDisplay|hVis) == 0
}

func (t *AXTree) tabIndexOf(n onehtml.Node) int {
	if v, ok := n.Get("tabindex"); ok {
		if i, ok := parseInt(v); ok {
			return i
		}
	}
	if t.focusableByMarkup(n) {
		return 0
	}
	return -1
}

func (t *AXTree) focusOrder() *focusInfo {
	f := &t.focus
	f.once.Do(func() {
		type ent struct {
			idx int32
			ti  int
		}
		var pos, zero []ent
		root := t.doc.Root()
		for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
			if !n.IsElement() || !t.isFocusable(n) {
				continue
			}
			ti := t.tabIndexOf(n)
			switch {
			case ti > 0:
				pos = append(pos, ent{int32(n.Index()), ti})
			case ti == 0:
				zero = append(zero, ent{int32(n.Index()), ti})
			}
		}
		sort.SliceStable(pos, func(i, j int) bool { return pos[i].ti < pos[j].ti })
		f.seq = map[int32]int{}
		for _, e := range append(pos, zero...) {
			f.seq[e.idx] = len(f.order)
			f.order = append(f.order, e.idx)
		}
	})
	return f
}

// Focus reports the keyboard focus facts of the node's element. Nodes of
// other kinds answer with the zero value and a SequentialIndex of -1.
func (n Node) Focus() Focus {
	r := n.rec()
	if r.kind != kElement {
		return Focus{TabIndex: -1, SequentialIndex: -1}
	}
	t := n.t
	el := t.doc.NodeAt(int(r.dom))
	f := Focus{TabIndex: t.tabIndexOf(el), SequentialIndex: -1}
	f.Focusable = t.isFocusable(el)
	f.Tabbable = f.Focusable && f.TabIndex >= 0
	if f.Tabbable {
		if i, ok := t.focusOrder().seq[r.dom]; ok {
			f.SequentialIndex = i
		}
	}
	return f
}

// FocusOrder iterates the elements sequential keyboard navigation visits:
// those with a positive tabindex in ascending order (document order breaks
// ties), then the other tabbable elements in document order.
func (t *AXTree) FocusOrder() iter.Seq[onehtml.Node] {
	return func(yield func(onehtml.Node) bool) {
		if !t.ok() {
			return
		}
		for _, i := range t.focusOrder().order {
			if !yield(t.doc.NodeAt(int(i))) {
				return
			}
		}
	}
}

// Hidden says why an element is hidden from the tree's point of view.
type Hidden struct {
	// Reasons holds, in this order, "display-none" (display none, the hidden
	// attribute, a template, a closed details), "aria-hidden", "inert" and
	// "visibility-hidden" (hidden or collapse), for those that apply.
	Reasons []string
	// Origin is the nearest element, the element itself included, that
	// causes the first reason; the zero Node when nothing hides the element.
	Origin onehtml.Node
	// Inherited is true when Origin is an ancestor.
	Inherited bool
}

// Hidden reports whether and why an element of the document is hidden.
func (t *AXTree) Hidden(n onehtml.Node) Hidden {
	var h Hidden
	if !t.ok() || !n.IsElement() || n.Document() != t.doc || n.Index() >= len(t.hid) {
		return h
	}
	b := t.hid[n.Index()]
	type reason struct {
		name string
		bit  uint8
		own  func(onehtml.Node) bool
	}
	for _, r := range [...]reason{
		{"display-none", hDisplay, t.ownDisplayNone},
		{"aria-hidden", hAria, func(e onehtml.Node) bool {
			v, ok := e.Get("aria-hidden")
			return ok && asciiLower(trimSpace(v)) == "true"
		}},
		{"inert", hInert, func(e onehtml.Node) bool { return e.Has("inert") }},
		{"visibility-hidden", hVis, func(e onehtml.Node) bool {
			v := t.cstyle(e).Get("visibility")
			return v == "hidden" || v == "collapse"
		}},
	} {
		if b&r.bit == 0 {
			continue
		}
		h.Reasons = append(h.Reasons, r.name)
		if h.Origin.Valid() {
			continue
		}
		// The topmost element of the unbroken run of causes above n would
		// also do; the nearest is the one that states it.
		for e := n; e.IsElement(); e = parentOf(e) {
			if r.own(e) {
				h.Origin = e
				break
			}
		}
	}
	h.Inherited = h.Origin.Valid() && h.Origin.Index() != n.Index()
	return h
}

func (t *AXTree) ownDisplayNone(e onehtml.Node) bool {
	if e.Is("template") || e.Is("noscript") || t.cstyle(e).Get("display") == "none" {
		return true
	}
	if p := parentOf(e); p.Is("details") && !p.Has("open") && !t.isFirstSummary(e) {
		return true
	}
	return t.hid[e.Index()]&hDisplay != 0 && !parentOf(e).IsElement()
}

// Diagnostic is one finding about the tree.
type Diagnostic struct {
	// Kind is one of "role" (an ID reference that names nothing),
	// "broken-id-reference" (aria-controls, aria-details, aria-errormessage,
	// aria-flowto, aria-activedescendant or list names an element that has no
	// node in the tree), "missing-required-context",
	// "missing-required-owned-elements", "focusable-under-aria-hidden",
	// "nameless-interactive", "empty-name-required", "aria-owns-ignored" and
	// "limit-exceeded".
	Kind string
	// Node is the element concerned; the zero Node for "limit-exceeded".
	Node onehtml.Node
	// Attribute is the attribute concerned, when there is one.
	Attribute string
}

var requiredContext = map[string][]string{
	"caption": {"figure", "grid", "table", "treegrid"}, "cell": {"row"}, "columnheader": {"row"},
	"gridcell": {"row"}, "listitem": {"list"}, "menuitem": {"group", "menu", "menubar"},
	"menuitemcheckbox": {"group", "menu", "menubar"}, "menuitemradio": {"group", "menu", "menubar"},
	"option": {"listbox"}, "row": {"grid", "rowgroup", "table", "treegrid"},
	"rowgroup": {"grid", "table", "treegrid"}, "rowheader": {"row"}, "tab": {"tablist"},
	"treeitem": {"group", "tree"},
}

var requiredOwned = map[string][]string{
	"feed": {"article"}, "grid": {"row", "rowgroup"}, "list": {"listitem"},
	"listbox": {"option"}, "menu": {"menuitem", "menuitemcheckbox", "menuitemradio", "group"},
	"menubar": {"menuitem", "menuitemcheckbox", "menuitemradio", "group"},
	"row":     {"cell", "columnheader", "gridcell", "rowheader"}, "rowgroup": {"row"},
	"table": {"row", "rowgroup"}, "tablist": {"tab"}, "tree": {"treeitem", "group"},
	"treegrid": {"row", "rowgroup"},
}

var namedInteractive = setOf(`button link checkbox radio switch textbox searchbox combobox listbox slider spinbutton menuitem menuitemcheckbox menuitemradio tab treeitem option`)
var nameRequired = setOf(`alertdialog dialog img meter progressbar scrollbar`)

type diagInfo struct {
	once sync.Once
	list []Diagnostic
}

// Diagnostics lists what the tree builder noticed about the page, in tree
// order; see [Diagnostic] for the kinds. It is computed once.
func (t *AXTree) Diagnostics() []Diagnostic {
	if !t.ok() {
		return nil
	}
	t.diag.once.Do(func() {
		t.fillAll()
		t.diag.list = t.computeDiagnostics()
	})
	return t.diag.list
}

// Diagnostics lists the diagnostics that concern the node's element.
func (n Node) Diagnostics() []Diagnostic {
	r := n.rec()
	if r.kind != kElement {
		return nil
	}
	var out []Diagnostic
	for _, d := range n.t.Diagnostics() {
		if d.Node.Valid() && d.Node.Index() == int(r.dom) {
			out = append(out, d)
		}
	}
	return out
}

func (t *AXTree) computeDiagnostics() []Diagnostic {
	var out []Diagnostic
	add := func(kind string, n onehtml.Node, attr string) {
		out = append(out, Diagnostic{Kind: kind, Node: n, Attribute: attr})
	}
	// ownsIgnored was filled while the tree was built, in document order.
	ign := map[int32][]string{}
	for _, o := range t.ownsIgnored {
		ign[o] = append(ign[o], "aria-owns")
	}
	root := t.doc.Root()
	for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
		if !n.IsElement() {
			continue
		}
		idx := int32(n.Index())
		id := t.byDOM[idx]
		for _, d := range t.ElementRole(n).Diagnostics {
			add("role", n, d.Attribute)
		}
		for _, ra := range relationAttrs {
			switch ra.kind {
			case "controls", "details", "errormessage", "flowto", "activedescendant":
			default:
				continue
			}
			v, ok := n.Get(ra.attr)
			if !ok {
				continue
			}
			for i, ref := range fields(v) {
				if i >= t.cfg.maxIDRefs {
					break
				}
				if tg, found := t.idOf(ref); found && t.byDOM[tg] < 0 {
					add("broken-id-reference", n, ra.attr)
					break
				}
			}
		}
		if l, ok := n.Get("list"); ok && n.Is("input") {
			if tg, found := t.idOf(l); found && t.byDOM[tg] < 0 {
				add("broken-id-reference", n, "list")
			}
		}
		if _, ok := ign[idx]; ok {
			add("aria-owns-ignored", n, "aria-owns")
		}
		if t.hid[idx]&hAria != 0 && t.isFocusable(n) {
			add("focusable-under-aria-hidden", n, "")
		}
		if id < 0 || t.nodes[id].ignored {
			continue
		}
		ax := &t.nodes[id]
		if namedInteractive[ax.role] && ax.name == "" {
			add("nameless-interactive", n, "")
		} else if nameRequired[ax.role] && ax.name == "" {
			add("empty-name-required", n, "")
		}
		if want, ok := requiredContext[ax.role]; ok && !t.hasAncestorRole(id, want) {
			add("missing-required-context", n, "")
		}
		if want, ok := requiredOwned[ax.role]; ok {
			if ax.role != "combobox" && !t.hasDescendantRole(id, want) && !isBusy(n) {
				add("missing-required-owned-elements", n, "")
			}
		}
	}
	if t.limitHit {
		add("limit-exceeded", onehtml.Node{}, "")
	}
	return out
}

func isBusy(n onehtml.Node) bool {
	v, ok := ariaBoolAttr(n, "aria-busy")
	return ok && v
}

func (t *AXTree) hasAncestorRole(id int32, want []string) bool {
	for p := t.nodes[id].parent; p >= 0; p = t.nodes[p].parent {
		role := t.nodes[p].role
		if t.nodes[p].ignored && t.nodes[p].kind == kElement {
			role = t.roles[t.nodes[p].dom].role
		}
		for _, w := range want {
			if role == w {
				return true
			}
		}
	}
	return false
}

func (t *AXTree) hasDescendantRole(id int32, want []string) bool {
	stack := append([]int32(nil), t.nodes[id].kids...)
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		role := t.nodes[c].role
		for _, w := range want {
			if role == w {
				return true
			}
		}
		stack = append(stack, t.nodes[c].kids...)
	}
	return false
}

// documentBase returns the URL relative references resolve against: the
// href of the first base element, resolved against the URL given with
// [WithBaseURL] (HTML section 2.5.2), or that URL itself.
func (t *AXTree) documentBase() string {
	t.baseOnce.Do(func() {
		t.base = t.cfg.baseURL
		for n := range t.doc.Nodes() {
			if n.Is("base") {
				if h, ok := n.Get("href"); ok {
					if u, ok := whatwgurl.Resolve(h, t.cfg.baseURL); ok {
						t.base = u
					}
					break
				}
			}
		}
	})
	return t.base
}

// resolveURL resolves a link or image reference per the URL Standard; ok is
// false when it does not parse.
func (t *AXTree) resolveURL(ref string) (string, bool) {
	return whatwgurl.Resolve(ref, t.documentBase())
}

// urlProperty gives the url property of a link (a or area with href) or an
// image with src.
func (t *AXTree) urlProperty(n onehtml.Node) (string, bool) {
	if n.Namespace() != onehtml.HTML {
		return "", false
	}
	switch n.Name() {
	case "a", "area":
		if h, ok := n.Get("href"); ok {
			return t.resolveURL(h)
		}
	case "img":
		if h, ok := n.Get("src"); ok {
			return t.resolveURL(h)
		}
	}
	return "", false
}
