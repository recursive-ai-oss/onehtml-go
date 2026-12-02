package onehtml

import (
	"errors"
	"math/rand"
	"testing"
)

// reachable lists the indexes of every node reachable from d's root,
// template contents included, in an order that is stable for a given tree.
func reachable(d *Document) []int32 {
	var out []int32
	stack := []int32{0}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		out = append(out, id)
		var kids []int32
		if c := content(d, id); c != id {
			kids = append(kids, c)
		}
		for c := d.nodes[id].first; c >= 0; c = d.nodes[c].next {
			kids = append(kids, c)
		}
		for i := len(kids) - 1; i >= 0; i-- {
			stack = append(stack, kids[i])
		}
	}
	return out
}

func attrSig(d *Document, id int32) string {
	var b []byte
	r := &d.nodes[id]
	for i := int32(0); i < int32(r.nattr); i++ {
		a := &d.attrs[r.attr+i]
		b = append(b, byte(a.ns), '|')
		b = append(b, d.atomString(a.name)...)
		b = append(b, '=')
		b = append(b, d.strBytes(a.value)...)
		b = append(b, 0)
	}
	return string(b)
}

func childSig(d *Document, id int32) string {
	var b []byte
	for c := d.nodes[id].first; c >= 0; c = d.nodes[c].next {
		b = append(b, byte(c), byte(c>>8), byte(c>>16), byte(c>>24))
	}
	return string(b)
}

// checkChangeSet compares a change set with the two snapshots node by node:
// every difference between them must be reported, and nothing else.
func checkChangeSet(t testing.TB, cs *ChangeSet) {
	t.Helper()
	old, nw := cs.Old, cs.New
	inOld, inNew := map[int32]bool{}, map[int32]bool{}
	for _, id := range reachable(old) {
		inOld[id] = true
	}
	for _, id := range reachable(nw) {
		inNew[id] = true
	}
	by := map[int32]Change{}
	for _, c := range cs.Changes {
		by[int32(c.Node.Index())] = c
	}
	// Does an ancestor-or-self carry the bit? Climb with the owner jump.
	covered := func(d *Document, id int32, bit ChangeKind) bool {
		var own map[int32]int32
		for steps := len(d.nodes) + 1; id >= 0 && steps > 0; steps-- {
			if c, ok := by[id]; ok && c.Kind&bit != 0 && c.Node.Document() == d {
				return true
			}
			id = up(d, id, &own)
		}
		return false
	}
	for id := range inNew {
		if !inOld[id] && !covered(nw, id, ChangeAdded) {
			t.Fatalf("node %d is new but under no Added entry", id)
		}
	}
	for id := range inOld {
		if !inNew[id] && !covered(old, id, ChangeRemoved) {
			t.Fatalf("node %d was dropped but under no Removed entry", id)
		}
	}
	for id, c := range by {
		if c.Kind&ChangeAdded != 0 && (inOld[id] || !inNew[id] || c.Node.Document() != nw) {
			t.Fatalf("bad Added entry %d", id)
		}
		if c.Kind&ChangeRemoved != 0 && (inNew[id] || !inOld[id] || c.Node.Document() != old) {
			t.Fatalf("bad Removed entry %d", id)
		}
	}
	for id := range inNew {
		if !inOld[id] {
			continue
		}
		c := by[id]
		on, nn := &old.nodes[id], &nw.nodes[id]
		if on.parent != nn.parent && c.Kind&ChangeMoved == 0 {
			t.Fatalf("node %d changed parent without a Moved entry", id)
		}
		if (childSig(old, id) != childSig(nw, id)) != (c.Kind&ChangeChildren != 0) {
			t.Fatalf("node %d: children differ=%v, entry %v", id, childSig(old, id) != childSig(nw, id), c.Kind)
		}
		if nn.kind == ElementNode && (attrSig(old, id) != attrSig(nw, id)) != (c.Kind&ChangeAttributes != 0) {
			t.Fatalf("node %d: attributes differ=%v, entry %v", id, attrSig(old, id) != attrSig(nw, id), c.Kind)
		}
		if k := nn.kind; k == TextNode || k == CommentNode {
			if (old.str(on.data) != nw.str(nn.data)) != (c.Kind&ChangeText != 0) {
				t.Fatalf("node %d: text differs, entry %v", id, c.Kind)
			}
		}
		if c.Kind&ChangeAttributes != 0 && len(c.Attrs) == 0 {
			t.Fatalf("node %d: attribute entry without attributes", id)
		}
	}
	for i := 1; i < len(cs.Affected); i++ {
		if cs.Affected[i].Start <= cs.Affected[i-1].End {
			t.Fatalf("affected ranges not merged: %v", cs.Affected)
		}
	}
	for _, s := range cs.Affected {
		if s.Start < 0 || s.End > len(old.Source()) || s.Start > s.End {
			t.Fatalf("affected range %v outside the source", s)
		}
	}
}

var (
	fuzzNames   = []string{"id", "class", "style", "title", "x-y", "href", "ID"}
	fuzzClasses = []string{"a", "b", "a b", "", "x-y"}
	fuzzNS      = []string{"href", "xlink:href", "xml:lang", "xmlns:x", "xmlns", "a:b:c", ":a"}
	fuzzValues  = []string{"", "a", "b c", "\"q\"", "<&>", "\xff"}
	fuzzHTML    = []string{"<b>x</b>", "text", "<p>", "<td>c</td>", "<!--c-->", "</div>", "<template><i>t</i></template>",
		"<svg><circle/></svg>", "", "<div><div></div></div>", "<br>", "<table><tr>", "<a href=x>l</a><a>m</a>", "<i></i>"}
)

// runEditScript applies the byte script to the page through an Editor and
// checks everything the layer promises after each commit.
func runEditScript(t testing.TB, page string, script []byte) {
	d, err := ParseBytes([]byte(page), WithLimits(Limits{MaxDepth: 64, MaxNodes: 2000}))
	if err != nil {
		return
	}
	type snap struct {
		doc  *Document
		html string
	}
	hist := []snap{{d, docHTML(d)}}
	var sets []*ChangeSet
	ed := d.Edit()
	pickID := func(b byte) int32 {
		ids := reachable(ed.Pending())
		return ids[int(b)%len(ids)]
	}
	accept := func(err error) {
		if err != nil && !errors.Is(err, ErrEdit) && !errors.Is(err, ErrLimit) {
			t.Fatalf("unexpected error type %T: %v", err, err)
		}
	}
	for i := 0; i+2 < len(script); i += 3 {
		a := Node{ed.Pending(), pickID(script[i+1])}
		op := script[i] % 28
		sel := int(script[i+2])
		other := Node{ed.Pending(), pickID(script[i+2])}
		switch op {
		case 0:
			accept(ed.SetAttribute(a, fuzzNames[sel%len(fuzzNames)], fuzzValues[(sel/7)%len(fuzzValues)]))
		case 1:
			accept(ed.RemoveAttribute(a, fuzzNames[sel%len(fuzzNames)]))
		case 2:
			accept(ed.ReplaceText(a, fuzzValues[sel%len(fuzzValues)]))
		case 3:
			accept(ed.InsertHTMLBefore(a, fuzzHTML[sel%len(fuzzHTML)]))
		case 4:
			accept(ed.InsertHTMLAfter(a, fuzzHTML[sel%len(fuzzHTML)]))
		case 5:
			accept(ed.PrependHTML(a, fuzzHTML[sel%len(fuzzHTML)]))
		case 6:
			accept(ed.AppendHTML(a, fuzzHTML[sel%len(fuzzHTML)]))
		case 7:
			accept(ed.WrapHTML(a, 1+sel%3, "<"+[]string{"div", "section", "span", "br"}[sel%4]+">"))
		case 8:
			accept(ed.Unwrap(a))
		case 9:
			accept(ed.ReplaceWithHTML(a, fuzzHTML[sel%len(fuzzHTML)]))
		case 10:
			accept(ed.Remove(a))
		case 11:
			accept(ed.AppendChild(a, other))
		case 12:
			accept(ed.InsertBefore(a.Parent(), a, other))
		case 13:
			n, err := ed.CreateElement([]string{"div", "p", "x-el", "template", "svg"}[sel%5], []Namespace{HTML, HTML, HTML, HTML, SVG}[sel%5])
			accept(err)
			if err == nil {
				accept(ed.AppendChild(a, n))
			}
		case 14:
			if tx, err := ed.CreateText("t" + fuzzValues[sel%len(fuzzValues)]); err == nil {
				accept(ed.InsertBefore(a.Parent(), tx, a))
			}
		case 15:
			ed.Discard()
		case 16:
			cs := ed.Commit()
			checkChangeSet(t, cs)
			sets = append(sets, cs)
			if !cs.Empty() {
				hist = append(hist, snap{cs.New, docHTML(cs.New)})
			}
		case 17:
			accept(ed.PrependChild(a, other))
		case 18:
			accept(ed.ReplaceChild(a.Parent(), other, a))
		case 19:
			if tx, err := ed.CreateText("r"); err == nil {
				accept(ed.ReplaceChildren(a, other, tx, other))
			}
		case 20:
			accept(ed.SetInnerHTML(a, fuzzHTML[sel%len(fuzzHTML)]))
		case 21:
			if sel%2 == 0 {
				accept(ed.AddClass(a, fuzzClasses[sel%len(fuzzClasses)]))
			} else {
				_, err := ed.ToggleClass(a, fuzzClasses[sel%len(fuzzClasses)])
				accept(err)
			}
		case 22:
			_, err := ed.ToggleAttribute(a, fuzzNames[sel%len(fuzzNames)])
			accept(err)
		case 23:
			if f, err := ed.ParseFragment(fuzzHTML[sel%len(fuzzHTML)], a); err == nil {
				accept(ed.AppendChild(other, f))
			} else {
				accept(err)
			}
		case 24:
			if c, err := ed.Clone(a, sel%2 == 0); err == nil {
				accept(ed.InsertBefore(a.Parent(), c, a))
			} else {
				accept(err)
			}
		case 25:
			if f, err := ed.CreateFragment(); err == nil {
				for _, n := range []string{"em", "u"} {
					if e, err := ed.CreateElement(n, HTML); err == nil {
						accept(ed.AppendChild(f, e))
					}
				}
				accept(ed.AppendChild(a, f))
			}
		case 26:
			accept(ed.SetAttributeNS(a, []Namespace{NoNamespace, XLink, XML, XMLNS}[sel%4], fuzzNS[sel%len(fuzzNS)], "v"))
		case 27:
			if sel%2 == 0 {
				accept(ed.RemoveChild(a.Parent(), a))
			} else {
				accept(ed.SetStyle(a, "color", fuzzValues[sel%len(fuzzValues)], sel%3 == 0))
			}
		}
		checkArena(t, ed.Pending())
	}
	cs := ed.Commit()
	checkChangeSet(t, cs)
	sets = append(sets, cs)
	if !cs.Empty() {
		hist = append(hist, snap{cs.New, docHTML(cs.New)})
	}
	// The commits merged into one are the net effect over the whole run.
	var merged *ChangeSet
	for _, s := range sets {
		var err error
		if merged, err = merged.Merge(s); err != nil {
			t.Fatalf("merge: %v", err)
		}
	}
	if merged != nil {
		if merged.Old != d || merged.New != ed.Document() {
			t.Fatal("merged set has the wrong ends")
		}
		checkChangeSet(t, merged)
	}
	for i, h := range hist {
		checkArena(t, h.doc)
		if docHTML(h.doc) != h.html {
			t.Fatalf("snapshot %d changed after later edits", i)
		}
	}
	// The final tree must serialize and re-parse without trouble.
	html := docHTML(ed.Document())
	if _, err := ParseBytes([]byte(html), WithLimits(Limits{MaxDepth: -1, MaxNodes: -1})); err != nil {
		t.Fatalf("serialization does not re-parse: %v", err)
	}
}

func FuzzEdit(f *testing.F) {
	f.Add(`<div id=a class=x><p id=p1>one</p><p>two</p><template><b>t</b></template></div>`, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 3, 3})
	f.Add(`<table><tr><td>1<td>2</table><svg><g><a/></g></svg>`, []byte{7, 3, 1, 8, 2, 0, 9, 5, 5, 16, 1, 1, 6, 4, 4})
	f.Add(`<!DOCTYPE html><html><body><ul><li>a<li>b</ul>`, []byte{13, 2, 4, 11, 5, 9, 12, 3, 8, 16, 0, 0, 10, 4, 2})
	f.Fuzz(func(t *testing.T, page string, script []byte) {
		if len(page) > 4096 || len(script) > 600 {
			return
		}
		runEditScript(t, page, script)
	})
}

// TestEditRandom runs the same script checks over a fixed random sequence so
// the invariants are exercised on every test run.
func TestEditRandom(t *testing.T) {
	pages := []string{
		`<div id=a class=x><p id=p1>one</p><p>two</p><template><b>t</b></template><svg><g/></svg></div>`,
		`<table><tr><td>1<td>2</table><ul><li>a<li>b</ul>`,
		`<!DOCTYPE html><title>x</title><body><section><h1>h</h1><p>t<a href=x>l</a></section>`,
	}
	rng := rand.New(rand.NewSource(1))
	n := 300
	if testing.Short() {
		n = 60
	}
	for i := 0; i < n; i++ {
		script := make([]byte, 3*(10+rng.Intn(40)))
		rng.Read(script)
		runEditScript(t, pages[i%len(pages)], script)
	}
}
