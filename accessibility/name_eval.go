package accessibility

import (
	"strings"

	"recursiveai.org/go/onehtml"
)

// The name computation is a small machine with its own stack of frames. A
// page can nest elements, aria-labelledby references and aria-owns chains far
// deeper than the Go stack should follow, so no step calls another: a step
// either finishes with a string or asks the driver to evaluate a child frame
// and resume with its result.

const (
	fNode     uint8 = iota // one node's contribution (steps 2A to 2I)
	fContents              // ::before, children and ::after (step 2F)
)

// Phases of a node frame: where to resume after a child frame returns.
const (
	nStart    uint8 = iota
	nRefs           // collecting aria-labelledby results
	nNative         // collecting a native label's contents
	nContents       // the node's own contents (2F)
	nTail           // the result is the child's result
	nCaption        // an image's figcaption
)

// subTarget is a native label-like element read as part of another name: a
// label, legend, caption or figcaption.
type subTarget struct {
	el   onehtml.Node
	bits uint8 // the hidden bits the name root has for this read
	lb   bool
}

type nframe struct {
	kind   uint8
	phase  uint8
	wait   bool // a child frame is running; its result arrives on resume
	active bool // the node is marked active until the frame ends
	own    bool // contents of a label read: the element is marked active

	n    onehtml.Node
	fl   nameFlags
	bits uint8 // hidden bits of the name root for this frame

	idx      int32
	role     string
	embedded bool

	// aria-labelledby
	refs  []int32
	ri    int
	parts []string

	// native label reads
	targets []subTarget
	ti      int
	single  bool

	// contents
	kids []onehtml.Node
	ki   int
	buf  []byte
	one  string // the only piece so far, held without copying it; buf is then empty

	// memo
	start, hit int // the work done and the memo hits when the frame began
}

// nameRun is one name or description computation.
type nameRun struct {
	t       *AXTree
	root    int32
	used    map[int32]bool // allocated on first use: most names have no references
	gen     uint32         // the run's mark in AXTree.actStamp: marked nodes are active
	title   bool           // the name came from title
	content bool           // the name is the root's own contents
	src     nameSource     // which step gave the root its name
	stack   []nframe
	hi      int // most frames used, to clear on release

	// impure says the run has left the plain walk down the tree (a reference,
	// a label, a node already in use, a limit), so that what a node
	// contributes may no longer be what it contributes to another name.
	impure bool
	jumps  int // references, labels and repeated nodes met
	hits   int // memo answers used
	// shared says the last result is a string that was already held, the
	// document's or a lower level's, not one made for it.
	shared bool
}

func (t *AXTree) newNameRun(root onehtml.Node) *nameRun {
	r := &nameRun{t: t, root: int32(root.Index()), stack: t.nameStack[:0]}
	r.newGen()
	return r
}

// release hands the frame stack back for the next run to reuse.
func (r *nameRun) release() {
	clear(r.stack[:r.hi]) // only what this run used
	r.t.nameStack = r.stack[:0]
}

// newGen starts a fresh set of active nodes.
func (r *nameRun) newGen() {
	t := r.t
	if t.actStamp == nil {
		t.actStamp = make([]uint32, t.doc.Len())
	}
	t.actGen++
	if t.actGen == 0 { // wrapped: stale marks could match
		clear(t.actStamp)
		t.actGen = 1
	}
	r.gen = t.actGen
}

func (r *nameRun) isActive(i int32) bool { return r.t.actStamp[i] == r.gen }
func (r *nameRun) setActive(i int32, on bool) {
	if on {
		r.t.actStamp[i] = r.gen
	} else {
		r.t.actStamp[i] = 0
	}
}

func (r *nameRun) markUsed(i int32) {
	r.impure = true
	if r.used == nil {
		r.used = map[int32]bool{}
	}
	r.used[i] = true
}

// from records where the root's name came from and returns it as the result
// of the frame.
func (r *nameRun) from(f *nframe, kind nameSourceKind, attr, s string) step {
	if f.idx == r.root {
		r.src = nameSource{kind: kind, attr: attr}
	}
	return finish(s)
}

// cut limits a name to the configured number of UTF-16 code units.
func (t *AXTree) cut(s string) string {
	limit := t.cfg.maxNameLen
	if len(s) <= limit {
		return s
	}
	units := 0
	for i, r := range s {
		w := 1
		if r >= 0x10000 {
			w = 2
		}
		if units+w > limit {
			t.limitHit = true
			return s[:i]
		}
		units += w
	}
	return s
}

// computeName gives the accessible name of an element, whether or not it has
// a node in the tree.
func (t *AXTree) computeName(el onehtml.Node) nameResult {
	r := t.newNameRun(el)
	s := r.eval(el, nameFlags{direct: true}, t.hid[el.Index()])
	r.release()
	return nameResult{text: t.cut(t.collapsed(s)), fromTitle: r.title, fromContents: r.content, src: r.src}
}

// computeDescription gives the accessible description (section 4.3.3 of
// AccName, with aria-description and title as the fallbacks).
func (t *AXTree) computeDescription(el onehtml.Node, name nameResult) string {
	if v, ok := el.Get("aria-describedby"); ok {
		c := t.newNameRun(el)
		var parts []string
		seen := map[int32]bool{}
		var refs []int32
		for i, id := range fields(v) {
			if i >= t.cfg.maxIDRefs {
				t.limitHit = true
				break
			}
			if ref, ok := t.idOf(id); ok && !seen[ref] {
				seen[ref] = true
				refs = append(refs, ref)
			}
		}
		shared := len(refs) == 1 && !t.inside(el, int(refs[0]))
		for _, ref := range refs {
			k := memoKey{ref, refFlags, t.hid[ref]}
			if shared {
				if s, ok := t.memo[k]; ok {
					parts = append(parts, s)
					continue
				}
			}
			c.markUsed(ref)
			c.newGen()
			before := c.jumps
			s := c.eval(t.doc.NodeAt(int(ref)), refFlags, t.hid[ref])
			if shared && c.jumps == before {
				t.keep(k, t.collapsed(s), c.shared)
			}
			parts = append(parts, s)
		}
		c.release()
		if d := t.collapsed(strings.Join(nonEmpty(parts), " ")); d != "" {
			return t.cut(d)
		}
	}
	if d := collapse(attrOr(el, "aria-description")); d != "" {
		return d
	}
	// SVG-AAM: an svg element's desc child describes it.
	if el.Namespace() == onehtml.SVG {
		for ch := range flatKids(el) {
			if ch.Namespace() == onehtml.SVG && ch.Name() == "desc" {
				if d := collapse(ch.TextContent()); d != "" {
					return d
				}
				break
			}
		}
	}
	// A summary named by something other than its text (an aria-label, say)
	// is described by that text, as Chrome reports it.
	if el.Is("summary") && !name.fromContents {
		if d := collapse(el.TextContent()); d != "" && d != name.text {
			return d
		}
	}
	if title, ok := el.Get("title"); ok && !name.fromTitle {
		if d := collapse(title); d != "" && d != name.text {
			return d
		}
	}
	return ""
}

// over counts one node visit against the work budget of the tree.
func (r *nameRun) over() bool {
	r.t.poll()
	r.t.work++
	return r.spent()
}

// spent reports whether the work limit is used up.
func (r *nameRun) spent() bool {
	if r.t.spentBefore+r.t.work > r.t.cfg.maxNameWork {
		r.t.limitHit = true
		r.impure = true
		return true
	}
	return false
}

// text returns a text node's contribution.
func (r *nameRun) text(n onehtml.Node, bits uint8) string {
	if r.t.hid[n.Index()]&^bits != 0 {
		return ""
	}
	r.t.work += len(n.Data()) >> 6
	return r.t.transformed(n)
}

// step is what a frame asks of the driver.
type step struct {
	done  bool
	res   string
	child nframe // evaluated next when !done
}

func finish(s string) step   { return step{done: true, res: s} }
func call(child nframe) step { return step{child: child} }
func (r *nameRun) nodeFrame(n onehtml.Node, fl nameFlags, bits uint8) nframe {
	return nframe{kind: fNode, n: n, fl: fl, bits: bits}
}
func (r *nameRun) contentsFrame(n onehtml.Node, fl nameFlags, bits uint8) nframe {
	return nframe{kind: fContents, n: n, fl: fl, bits: bits}
}

// eval computes the contribution of an element node.
func (r *nameRun) eval(n onehtml.Node, fl nameFlags, bits uint8) string {
	base := len(r.stack)
	r.stack = append(r.stack, r.nodeFrame(n, fl, bits))
	r.hi = max(r.hi, len(r.stack))
	ret := ""
	for len(r.stack) > base {
		f := &r.stack[len(r.stack)-1]
		var st step
		if f.kind == fNode {
			st = r.stepNode(f, ret)
		} else {
			st = r.stepContents(f, ret)
		}
		if st.done {
			if f.kind == fNode && f.active {
				r.remember(f, st.res)
			}
			if f.active {
				r.setActive(f.idx, false)
			}
			if f.own {
				r.setActive(int32(f.n.Index()), false)
			}
			r.stack = r.stack[:len(r.stack)-1]
			ret = st.res
			continue
		}
		f.wait = true
		if len(r.stack) >= maxNameStack {
			// Too deep to follow: the child contributes nothing.
			r.t.limitHit = true
			r.impure = true
			ret = ""
			continue
		}
		r.stack = append(r.stack, st.child)
		r.hi = max(r.hi, len(r.stack))
	}
	return ret
}

// stepNode runs a node frame until it finishes or needs a child.
func (r *nameRun) stepNode(f *nframe, ret string) step {
	t := r.t
	n := f.n
	fl := f.fl
	switch f.phase {
	case nStart:
		if r.over() {
			return finish("")
		}
		idx := int32(n.Index())
		f.idx = idx
		if !r.impure && fl.traversed && !fl.direct && len(t.memo) != 0 {
			if s, ok := t.memo[memoKey{idx, fl, f.bits}]; ok {
				r.hits++
				r.shared = true
				return finish(s)
			}
		}
		f.start, f.hit = t.work, r.hits
		// 2A: hidden nodes contribute nothing unless hidden only for reasons
		// the root has too (profile: name-hidden-referenced).
		onlyVis := false
		if d := t.hid[idx] &^ f.bits; !fl.direct && d != 0 {
			if d != hVis {
				return finish("")
			}
			onlyVis = true
		}
		if !fl.direct && r.used[idx] { // a nil map reads as empty
			r.jumps++
			return finish("")
		}
		if r.isActive(idx) {
			r.impure = true
			r.jumps++
			return finish("")
		}
		r.setActive(idx, true)
		f.active = true
		if n.Is("wbr") {
			return finish("")
		}
		if onlyVis {
			// Hidden by visibility only: its visible descendants still count.
			f.phase = nTail
			return call(r.contentsFrame(n, fl, f.bits))
		}
		f.role = t.roleOf(n)
		f.embedded = (fl.traversed || fl.direct) && idx != r.root && t.isEmbeddedControl(n, f.role)
		// 2B: aria-labelledby.
		if !fl.lb {
			if v, ok := n.Get("aria-labelledby"); ok {
				seen := map[int32]bool{}
				for i, id := range fields(v) {
					if i >= t.cfg.maxIDRefs {
						t.limitHit = true
						break
					}
					if ref, ok := t.idOf(id); ok && !seen[ref] {
						seen[ref] = true
						f.refs = append(f.refs, ref)
					}
				}
				if len(f.refs) > 0 {
					for _, ref := range f.refs {
						r.markUsed(ref)
					}
					f.phase = nRefs
					return r.stepRefs(f, "")
				}
			}
		}
		return r.afterRefs(f)
	case nRefs:
		return r.stepRefs(f, ret)
	case nNative:
		return r.stepNative(f, ret)
	case nContents:
		// 2F: contents.
		if f.embedded && trimSpace(ret) == "" {
			if s := trimSpace(attrOr(f.n, "aria-label")); s != "" {
				return r.from(f, srcAttribute, "aria-label", s) // see afterContents
			}
		}
		// Contents that are blank fall through to the tooltip (2I); a traversed
		// node with no title still returns its blank contents, which set the
		// spacing around it.
		if trimSpace(ret) != "" || fl.traversed && trimSpace(attrOr(f.n, "title")) == "" {
			if f.idx == r.root {
				r.content = true
				r.src = nameSource{kind: srcContents}
			}
			return finish(ret)
		}
		return r.afterContents(f)
	case nTail:
		return finish(ret)
	case nCaption:
		if trimSpace(ret) != "" {
			return finish(ret)
		}
		return r.placeholders(f)
	}
	return finish("")
}

// stepRefs reads the aria-labelledby references one at a time.
func (r *nameRun) stepRefs(f *nframe, ret string) step {
	t := r.t
	n := f.n
	if f.wait {
		f.wait = false
		f.parts = append(f.parts, ret)
		if f.idx == r.root && len(f.refs) == 1 && r.jumps == f.hit && !t.inside(n, int(f.refs[0])) {
			t.keep(memoKey{f.refs[0], refFlags, t.hid[f.refs[0]]}, t.collapsed(ret), r.shared)
		}
	}
	for f.ri < len(f.refs) {
		ref := f.refs[f.ri]
		f.ri++
		if ref == f.idx {
			// Naming itself: its own label counts, the rest does not loop.
			if s := trimSpace(attrOr(n, "aria-label")); s != "" {
				f.parts = append(f.parts, s)
			} else if s := trimSpace(attrOr(n, "title")); s != "" {
				f.parts = append(f.parts, s)
			}
			continue
		}
		shared := f.idx == r.root && len(f.refs) == 1 && !t.inside(n, int(ref))
		if shared {
			if s, ok := t.memo[memoKey{ref, refFlags, t.hid[ref]}]; ok {
				f.parts = append(f.parts, s)
				continue
			}
			f.hit = r.jumps
		}
		return call(r.nodeFrame(t.doc.NodeAt(int(ref)), refFlags, t.hid[ref]))
	}
	if s := strings.Join(nonEmpty(f.parts), " "); s != "" {
		return r.from(f, srcRelated, "", s)
	}
	return r.afterRefs(f)
}

// afterRefs continues with aria-label (2C), an embedded control's value (2E)
// and the native sources (2D).
func (r *nameRun) afterRefs(f *nframe) step {
	n := f.n
	if !f.embedded {
		if s := trimSpace(attrOr(n, "aria-label")); s != "" {
			return r.from(f, srcAttribute, "aria-label", s)
		}
	} else if s := r.t.embeddedValue(n, f.role); s != "" {
		return finish(s)
	}
	return r.nativeStart(f)
}

// nativeStart applies the host language's text alternatives (step 2D).
func (r *nameRun) nativeStart(f *nframe) step {
	t := r.t
	n := f.n
	fl := f.fl
	switch n.Namespace() {
	case onehtml.SVG:
		for ch := range flatKids(n) {
			if ch.Namespace() == onehtml.SVG && ch.Name() == "title" {
				if s := collapse(ch.TextContent()); s != "" {
					return r.from(f, srcRelated, "", s)
				}
				break
			}
		}
		return r.afterNative(f)
	case onehtml.HTML:
	default:
		return r.afterNative(f)
	}
	name := n.Name()
	if strings.Contains(name, "-") && t.labelable(n) {
		// A form-associated custom element takes its labels like a native control.
		name = "button"
	}
	switch name {
	case "input", "select", "textarea", "meter", "output", "progress", "button":
		if fl.direct {
			if name == "input" && asciiLower(trimSpace(attrOr(n, "type"))) == "hidden" {
				return r.afterNative(f)
			}
			// The labels of a control, each read on its own terms.
			for _, l := range t.labelsOf(f.idx) {
				if t.hid[l]&hDisplay != 0 {
					continue
				}
				f.targets = append(f.targets, subTarget{el: t.doc.NodeAt(int(l)), bits: t.hid[l]})
			}
			if len(f.targets) > 0 {
				f.phase = nNative
				return r.stepNative(f, "")
			}
			return r.nativeValues(f)
		}
	case "img", "area":
		// A presentational image is not exposed, so inside another name it
		// says nothing: its alt text is not read (HTML-AAM 4.1.1 note; ACT
		// ffd0e9).
		if name == "img" && f.role == "none" && !fl.direct {
			return finish("")
		}
		if alt, ok := n.Get("alt"); ok {
			if a := trimSpace(alt); a != "" {
				return r.from(f, srcAttribute, "alt", a)
			}
			// An empty alt text is the name; neither title nor contents follow.
			return finish("")
		}
	case "fieldset", "table", "figure":
		want := "figcaption"
		switch name {
		case "fieldset":
			want = "legend"
		case "table":
			want = "caption"
		}
		for ch := range flatKids(n) {
			if ch.Is(want) {
				if t.hid[ch.Index()]&hDisplay != 0 {
					continue
				}
				f.single = true
				f.targets = append(f.targets, subTarget{el: ch, bits: f.bits, lb: fl.lb})
				f.phase = nNative
				return r.stepNative(f, "")
			}
		}
	case "optgroup", "option", "track":
		if l := trimSpace(attrOr(n, "label")); l != "" {
			return r.from(f, srcAttribute, "label", l)
		}
	}
	return r.afterNative(f)
}

// stepNative reads the label-like targets of a node one at a time.
func (r *nameRun) stepNative(f *nframe, ret string) step {
	t := r.t
	if f.wait {
		f.wait = false
		f.parts = append(f.parts, ret)
	}
	for f.ti < len(f.targets) {
		g := f.targets[f.ti]
		f.ti++
		idx := int32(g.el.Index())
		if r.isActive(idx) {
			r.impure = true
			r.jumps++
		}
		if t.hid[idx]&^g.bits != 0 || r.isActive(idx) {
			f.parts = append(f.parts, "")
			continue
		}
		r.setActive(idx, true)
		r.impure = true
		r.jumps++
		c := r.contentsFrame(g.el, nameFlags{traversed: true, lb: g.lb, label: true}, g.bits)
		c.own = true
		return call(c)
	}
	var s string
	if f.single {
		s = f.parts[0]
		if trimSpace(s) == "" {
			s = ""
		}
	} else {
		s = strings.Join(nonEmpty(f.parts), " ")
	}
	if s != "" {
		return r.from(f, srcRelated, "", s)
	}
	if f.single {
		return r.afterNative(f)
	}
	return r.nativeValues(f)
}

// nativeValues names a control from its value attribute after its labels.
func (r *nameRun) nativeValues(f *nframe) step {
	n := f.n
	if n.Is("input") {
		switch asciiLower(trimSpace(attrOr(n, "type"))) {
		case "button", "submit", "reset":
			if v := trimSpace(attrOr(n, "value")); v != "" {
				return r.from(f, srcAttribute, "value", v)
			}
		case "image":
			if v := trimSpace(attrOr(n, "alt")); v != "" {
				return r.from(f, srcAttribute, "alt", v)
			}
		}
	}
	return r.afterNative(f)
}

// afterNative continues with the node's own contents (2F).
func (r *nameRun) afterNative(f *nframe) step {
	if r.allowsContents(f.n, f.role, f.fl) {
		f.phase = nContents
		return call(r.contentsFrame(f.n, f.fl, f.bits))
	}
	return r.afterContents(f)
}

// afterContents applies the tooltip (2I) and the last-resort names.
func (r *nameRun) afterContents(f *nframe) step {
	n := f.n
	fl := f.fl
	// An embedded control with no value and nothing else to name it is named
	// by its aria-label, as Chrome does, though the algorithm says to skip
	// aria-label for an embedded control.
	if f.embedded {
		if s := trimSpace(attrOr(n, "aria-label")); s != "" {
			return finish(s)
		}
	}
	if title := trimSpace(attrOr(n, "title")); title != "" && !((f.role == "generic" || f.role == "paragraph") && !fl.traversed) {
		if n.Has("title") {
			r.title = f.idx == r.root
			return r.from(f, srcAttribute, "title", title)
		}
	}
	// An img with no alt that fills its figure is named by the figcaption.
	if n.Is("img") && !n.Has("alt") {
		if fc := figureCaption(n); fc.Valid() {
			idx := int32(fc.Index())
			bits := r.t.hid[idx]
			if r.isActive(idx) {
				r.impure = true
				r.jumps++
			} else {
				r.setActive(idx, true)
				r.impure = true
				r.jumps++
				c := r.contentsFrame(fc, nameFlags{traversed: true, lb: fl.lb, label: true}, bits)
				c.own = true
				f.phase = nCaption
				return call(c)
			}
		}
	}
	return r.placeholders(f)
}

func (r *nameRun) placeholders(f *nframe) step {
	n := f.n
	if n.Is("input") || n.Is("textarea") {
		if p := trimSpace(attrOr(n, "placeholder")); p != "" {
			return r.from(f, srcPlaceholder, "placeholder", p)
		}
		if p := trimSpace(attrOr(n, "aria-placeholder")); p != "" {
			return r.from(f, srcPlaceholder, "aria-placeholder", p)
		}
	}
	if n.Is("input") {
		switch asciiLower(trimSpace(attrOr(n, "type"))) {
		case "submit":
			return r.from(f, srcContents, "", "Submit")
		case "reset":
			return r.from(f, srcContents, "", "Reset")
		case "image":
			return r.from(f, srcContents, "", "Submit")
		}
	}
	return finish("")
}

func (r *nameRun) allowsContents(n onehtml.Node, role string, fl nameFlags) bool {
	if n.Is("select") {
		return false
	}
	if fl.traversed {
		return true
	}
	if fl.direct {
		// The root: its role decides.
		if role == "" && r.t.chromeRoleOf(n) == "DisclosureTriangle" {
			return true
		}
		if n.Namespace() == onehtml.HTML && isEditingHost(n) {
			return false
		}
		// A row is named from its cells only inside a grid or tree grid; a
		// row of a table, or one outside both, has no name of its own.
		if role == "row" && !r.t.inGridRole(n) {
			return false
		}
		return roleNameFrom(role) == nameContents
	}
	return false
}

// stepContents assembles ::before, the children and ::after (step 2F).
func (r *nameRun) stepContents(f *nframe, ret string) step {
	t := r.t
	n := f.n
	// A block child is set off by spaces. A space is not added next to one
	// that is already there: the name is collapsed at the end anyway, and
	// without this a chain of nested blocks makes each level's string longer
	// than the last.
	add := func(s string, block bool) {
		// Past the work limit nothing more is copied: every level of a deep
		// page would otherwise copy the text of the levels below it.
		if r.spent() {
			return
		}
		// A first piece that needs nothing around it is passed up as it is.
		if f.one == "" && len(f.buf) == 0 && s != "" && (!block || isSpace(s[0]) && isSpace(s[len(s)-1])) {
			f.one = s
			return
		}
		r.flush(f)
		t.work += len(s) >> 6
		if !block {
			f.buf = append(f.buf, s...)
			return
		}
		if len(s) == 0 || !isSpace(s[0]) {
			r.space(f)
		}
		f.buf = append(f.buf, s...)
		if len(s) == 0 || !isSpace(s[len(s)-1]) {
			f.buf = append(f.buf, ' ')
		}
	}
	if f.phase == 0 {
		f.phase = 1
		if p := t.pseudo(n, "before"); p.ok {
			add(p.text, p.block || p.alt)
		}
		if n.Is("br") {
			r.flush(f)
			f.buf = append(f.buf, ' ')
		}
		// Elements with no child nodes in the tree (textarea, option, SVG
		// title, desc and metadata) are read through their text.
		f.kids = t.childrenForName(n)
		// Owned elements are read from elsewhere in the page: a reference
		// that reaches them may meet the element that names it.
		if len(t.owned[int32(n.Index())]) != 0 {
			r.jumps++
		}
	} else if f.wait {
		f.wait = false
		ch := f.kids[f.ki-1]
		if ret == "" {
			if ch.Is("br") || t.hid[ch.Index()]&hDisplay == 0 && t.isBlockForName(ch) {
				r.flush(f)
				f.buf = append(f.buf, ' ')
			}
		} else {
			add(ret, t.isBlockForName(ch))
		}
	}
	for f.ki < len(f.kids) {
		ch := f.kids[f.ki]
		f.ki++
		switch ch.Kind() {
		case onehtml.TextNode:
			if v := r.text(ch, f.bits); v != "" {
				add(v, false)
			}
		case onehtml.ElementNode:
			return call(r.nodeFrame(ch, nameFlags{traversed: true, lb: f.fl.lb, label: f.fl.label}, f.bits))
		}
	}
	if p := t.pseudo(n, "after"); p.ok {
		add(p.text, p.block || p.alt)
	}
	if r.shared = f.one != ""; r.shared {
		return finish(f.one)
	}
	return finish(string(f.buf))
}

// flush moves a piece held by reference into the buffer.
func (r *nameRun) flush(f *nframe) {
	if f.one != "" {
		r.t.work += len(f.one) >> 6
		f.buf = append(f.buf, f.one...)
		f.one = ""
	}
}

// space appends a space unless the text already ends with one.
func (r *nameRun) space(f *nframe) {
	if n := len(f.buf); n == 0 || !isSpace(f.buf[n-1]) {
		f.buf = append(f.buf, ' ')
	}
}
