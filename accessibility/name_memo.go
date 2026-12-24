package accessibility

import "recursiveai.org/go/onehtml"

// Names taken from contents nest: each level of a deep page reads all the
// levels below it, and many references may name one large element. What an
// element contributes is therefore kept when it was costly to work out and
// the walk that found it was a plain walk down the tree.

type memoKey struct {
	idx  int32
	fl   nameFlags
	bits uint8
}

// memoMinWork is the work below which a contribution is cheaper to work out
// again than to keep. Tests lower it to keep everything.
var memoMinWork = 32

// keepNames is off in tests that compare kept names with fresh ones.
var keepNames = true

func (r *nameRun) remember(f *nframe, s string) {
	t := r.t
	if r.impure || !t.memoOn || !f.fl.traversed || f.fl.direct || t.work-f.start < memoMinWork && r.hits == f.hit {
		return
	}
	t.keep(memoKey{f.idx, f.fl, f.bits}, s, r.shared)
}

// maxMemoBytes bounds the text the kept contributions add up to.
const maxMemoBytes = 64 << 20

func (t *AXTree) keep(k memoKey, s string, shared bool) {
	if !t.memoOn || t.spentBefore+t.work > t.cfg.maxNameWork || t.memoBytes >= maxMemoBytes {
		return
	}
	if t.memo == nil {
		t.memo = map[memoKey]string{}
	}
	t.memo[k] = s
	if !shared {
		t.memoBytes += len(s)
	}
}

// hold counts the name and description a node is about to hold against the
// total a tree may hold, and drops them from the first that would pass it.
func (t *AXTree) hold(ax *axNode) {
	n := len(ax.name) + len(ax.desc)
	if !t.textFull && n <= t.cfg.maxTotalName-t.textTotal {
		t.textTotal += n
		return
	}
	if n > 0 {
		t.textFull, t.limitHit = true, true
		ax.name, ax.desc, ax.nameSrc.text = "", "", ""
	}
}

// refFlags are those of an element read through a reference. the contribution of an element read through a reference.
var refFlags = nameFlags{lb: true, direct: true, traversed: true}

// inside reports whether n is target or one of its descendants.
func (t *AXTree) inside(n onehtml.Node, target int) bool {
	steps := 0
	for ; n.Valid(); n = parentOf(n) {
		if n.Index() == target {
			return true
		}
		steps++
	}
	t.work += steps >> 6
	return false
}

// collapsed is collapse, remembering the last long text: the names of nested
// elements and of many references to one element are one string, asked for
// over and over. Comparing a string with itself reads none of it.
func (t *AXTree) collapsed(s string) string {
	if len(s) < 1024 {
		return collapse(s)
	}
	for i := range t.long {
		if p := &t.long[i]; len(p.in) == len(s) && p.in == s {
			return p.out
		}
	}
	c := collapse(s)
	t.long[t.longNext] = struct{ in, out string }{s, c}
	t.longNext = (t.longNext + 1) % len(t.long)
	return c
}

// keptRef is what the element ref adds to the name or description of el, if
// kept. It does not serve an element inside ref, which the walk would have
// found in use.
func (t *AXTree) keptRef(el onehtml.Node, ref int32) (string, bool) {
	if len(t.memo) == 0 {
		return "", false
	}
	s, ok := t.memo[memoKey{ref, refFlags, t.hid[ref]}]
	return s, ok && !t.inside(el, int(ref))
}

// keepRef keeps what ref added to the name of el, if it cost enough to read
// since the work stood at start.
func (t *AXTree) keepRef(el onehtml.Node, ref int32, start int, s string, shared bool) {
	if t.memoOn && t.work-start >= memoMinWork && !t.inside(el, int(ref)) {
		t.keep(memoKey{ref, refFlags, t.hid[ref]}, t.collapsed(s), shared)
	}
}
