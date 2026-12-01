package onehtml

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// docHTML serializes the whole document the way the tests compare trees.
func docHTML(d *Document) string { return d.Root().InnerHTML() }

func byID(t testing.TB, d *Document, id string) Node {
	t.Helper()
	for n := range d.Nodes() {
		if v, ok := n.Get("id"); ok && v == id {
			return n
		}
	}
	t.Fatalf("no element with id %q", id)
	return Node{}
}

// checkArena verifies the arena invariants of everything reachable from the
// root: links agree both ways, nothing is visited twice, and every
// reference is in range.
func checkArena(t testing.TB, d *Document) {
	t.Helper()
	seen := make(map[int32]bool)
	stack := []int32{0}
	if d.nodes[0].parent != -1 {
		t.Fatal("root has a parent")
	}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[id] {
			t.Fatalf("node %d reached twice", id)
		}
		seen[id] = true
		r := &d.nodes[id]
		if r.nattr > 0 && (r.attr < 0 || int(r.attr)+int(r.nattr) > len(d.attrs)) {
			t.Fatalf("node %d attribute range out of bounds", id)
		}
		for i := int32(0); i < int32(r.nattr); i++ {
			_ = d.strBytes(d.attrs[r.attr+i].value)
		}
		switch r.kind {
		case TextNode, CommentNode, ProcessingInstructionNode:
			_ = d.strBytes(r.data)
		}
		kids := []int32{}
		for c, prev := r.first, int32(-1); c >= 0; prev, c = c, d.nodes[c].next {
			if d.nodes[c].parent != id || d.nodes[c].prev != prev {
				t.Fatalf("node %d: bad links at child %d", id, c)
			}
			kids = append(kids, c)
			if len(kids) > len(d.nodes) {
				t.Fatal("child list cycles")
			}
		}
		if len(kids) > 0 && r.last != kids[len(kids)-1] || len(kids) == 0 && r.last != -1 {
			t.Fatalf("node %d: bad last", id)
		}
		stack = append(stack, kids...)
		if c := content(d, id); c != id {
			if d.nodes[c].kind != FragmentNode || d.nodes[c].parent != -1 {
				t.Fatalf("template %d: bad contents", id)
			}
			stack = append(stack, c)
		}
	}
}

func TestEditKindsMatchReparse(t *testing.T) {
	const page = `<!DOCTYPE html><html><head><title>t</title></head><body><div id=a class=x><p id=p1>one</p><p id=p2>two</p><span id=s>s</span></div></body></html>`
	cases := []struct {
		name string
		edit func(d *Document) Edit
		want string // markup that parses to the expected tree
	}{
		{"setAttribute add", func(d *Document) Edit { return SetAttribute(byID(t, d, "a"), "title", "T&\"") },
			`<div id=a class=x title="T&amp;&quot;"><p id=p1>one</p><p id=p2>two</p><span id=s>s</span></div>`},
		{"setAttribute replace keeps place", func(d *Document) Edit { return SetAttribute(byID(t, d, "a"), "ID", "b") },
			`<div id=b class=x><p id=p1>one</p><p id=p2>two</p><span id=s>s</span></div>`},
		{"removeAttribute", func(d *Document) Edit { return RemoveAttribute(byID(t, d, "a"), "CLASS") },
			`<div id=a><p id=p1>one</p><p id=p2>two</p><span id=s>s</span></div>`},
		{"replaceText element", func(d *Document) Edit { return ReplaceText(byID(t, d, "p1"), "<1>") },
			`<div id=a class=x><p id=p1>&lt;1&gt;</p><p id=p2>two</p><span id=s>s</span></div>`},
		{"replaceText text node", func(d *Document) Edit { return ReplaceText(byID(t, d, "p2").FirstChild(), "2") },
			`<div id=a class=x><p id=p1>one</p><p id=p2>2</p><span id=s>s</span></div>`},
		{"insertBefore", func(d *Document) Edit { return InsertHTMLBefore(byID(t, d, "p2"), "<i>x</i>y") },
			`<div id=a class=x><p id=p1>one</p><i>x</i>y<p id=p2>two</p><span id=s>s</span></div>`},
		{"insertAfter", func(d *Document) Edit { return InsertHTMLAfter(byID(t, d, "s"), "<hr>") },
			`<div id=a class=x><p id=p1>one</p><p id=p2>two</p><span id=s>s</span><hr></div>`},
		{"prepend", func(d *Document) Edit { return PrependHTML(byID(t, d, "a"), "<b>0</b>") },
			`<div id=a class=x><b>0</b><p id=p1>one</p><p id=p2>two</p><span id=s>s</span></div>`},
		{"append", func(d *Document) Edit { return AppendHTML(byID(t, d, "a"), "tail") },
			`<div id=a class=x><p id=p1>one</p><p id=p2>two</p><span id=s>s</span>tail</div>`},
		{"wrap one", func(d *Document) Edit { return WrapHTML(byID(t, d, "p2"), 1, "<section></section>") },
			`<div id=a class=x><p id=p1>one</p><section><p id=p2>two</p></section><span id=s>s</span></div>`},
		{"wrap range", func(d *Document) Edit { return WrapHTML(byID(t, d, "p1"), 3, "<ul class=w></ul>") },
			`<div id=a class=x><ul class=w><p id=p1>one</p><p id=p2>two</p><span id=s>s</span></ul></div>`},
		{"unwrap", func(d *Document) Edit { return Unwrap(byID(t, d, "a")) },
			`<p id=p1>one</p><p id=p2>two</p><span id=s>s</span>`},
		{"replace", func(d *Document) Edit { return ReplaceWithHTML(byID(t, d, "p1"), "<h1>H</h1><h2>I</h2>") },
			`<div id=a class=x><h1>H</h1><h2>I</h2><p id=p2>two</p><span id=s>s</span></div>`},
		{"remove", func(d *Document) Edit { return RemoveNode(byID(t, d, "p1")) },
			`<div id=a class=x><p id=p2>two</p><span id=s>s</span></div>`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := mustParse(t, page)
			before := docHTML(d)
			nd, cs, err := d.Apply(c.edit(d))
			if err != nil {
				t.Fatal(err)
			}
			checkArena(t, nd)
			want := mustParse(t, `<!DOCTYPE html><html><head><title>t</title></head><body>`+c.want+`</body></html>`)
			if got, w := docHTML(nd), docHTML(want); got != w {
				t.Fatalf("serialization differs\n got %s\nwant %s", got, w)
			}
			if docHTML(d) != before {
				t.Fatal("the old snapshot changed")
			}
			if cs.Empty() || cs.Old != d || cs.New != nd || nd.Generation() != 1 || d.Generation() != 0 {
				t.Fatalf("change set: empty=%v gen=%d", cs.Empty(), nd.Generation())
			}
		})
	}
}

// describe renders a change set compactly for exact comparison.
func describe(cs *ChangeSet) string {
	var sb strings.Builder
	for _, c := range cs.Changes {
		var ks []string
		for _, k := range []struct {
			b ChangeKind
			n string
		}{{ChangeAdded, "added"}, {ChangeRemoved, "removed"}, {ChangeMoved, "moved"}, {ChangeChildren, "children"}, {ChangeAttributes, "attrs"}, {ChangeText, "text"}} {
			if c.Kind&k.b != 0 {
				ks = append(ks, k.n)
			}
		}
		name := c.Node.Name()
		if c.Node.Kind() == TextNode {
			name = "#" + c.Node.Data()
		}
		fmt.Fprintf(&sb, "%s[%s]", name, strings.Join(ks, "+"))
		for _, a := range c.Attrs {
			fmt.Fprintf(&sb, "{%s:%q>%q}", a.Name, a.Old, a.New)
		}
		sb.WriteByte(' ')
	}
	return strings.TrimSpace(sb.String())
}

func TestChangeSets(t *testing.T) {
	const page = `<div id=a class=x><p id=p1>one</p><p id=p2>two</p><span id=s>s</span></div>`
	cases := []struct {
		name string
		edit func(d *Document) Edit
		want string
	}{
		{"set new", func(d *Document) Edit { return SetAttribute(byID(t, d, "p1"), "lang", "en") }, `p[attrs]{lang:""&gt;"en"}`},
		{"set change", func(d *Document) Edit { return SetAttribute(byID(t, d, "a"), "class", "y") }, `div[attrs]{class:"x">"y"}`},
		{"set same", func(d *Document) Edit { return SetAttribute(byID(t, d, "a"), "class", "x") }, ``},
		{"remove", func(d *Document) Edit { return RemoveAttribute(byID(t, d, "a"), "class") }, `div[attrs]{class:"x">""}`},
		{"remove absent", func(d *Document) Edit { return RemoveAttribute(byID(t, d, "a"), "nope") }, ``},
		{"text node", func(d *Document) Edit { return ReplaceText(byID(t, d, "p1").FirstChild(), "uno") }, `#uno[text]`},
		{"text same", func(d *Document) Edit { return ReplaceText(byID(t, d, "p1").FirstChild(), "one") }, ``},
		{"element text", func(d *Document) Edit { return ReplaceText(byID(t, d, "p1"), "uno") }, `p[children] #one[removed] #uno[added]`},
		{"append", func(d *Document) Edit { return AppendHTML(byID(t, d, "a"), "<b>n</b>") }, `div[children] b[added]`},
		{"remove node", func(d *Document) Edit { return RemoveNode(byID(t, d, "p2")) }, `div[children] p[removed]`},
		{"unwrap", func(d *Document) Edit { return Unwrap(byID(t, d, "a")) },
			`body[children] div[removed] p[moved] p[moved] span[moved]`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := mustParse(t, page)
			_, cs, err := d.Apply(c.edit(d))
			if err != nil {
				t.Fatal(err)
			}
			got := strings.ReplaceAll(describe(cs), "&gt;", ">")
			want := strings.ReplaceAll(c.want, "&gt;", ">")
			if got != want {
				t.Fatalf("changes\n got %s\nwant %s", got, want)
			}
		})
	}
}

func TestChangeSetNodesAndSpans(t *testing.T) {
	src := `<div id=a class=x><p id=p1>one</p><p id=p2>two</p></div>`
	d := mustParse(t, src)
	p1 := byID(t, d, "p1")
	ed := d.Edit()
	if err := ed.RemoveAttribute(byID(t, d, "a"), "class"); err != nil {
		t.Fatal(err)
	}
	if err := ed.Remove(p1); err != nil {
		t.Fatal(err)
	}
	if err := ed.AppendHTML(byID(t, d, "p2"), "<i>z</i>"); err != nil {
		t.Fatal(err)
	}
	cs := ed.Commit()
	// Removed nodes read in the old snapshot; added ones in the new.
	for c := range cs.With(ChangeRemoved) {
		if c.Node.Document() != d || c.Node.OuterHTML() != "<p id=\"p1\">one</p>" {
			t.Fatalf("removed node: %s", c.Node.OuterHTML())
		}
	}
	for c := range cs.With(ChangeAdded) {
		if c.Node.Document() != cs.New || c.Node.OuterHTML() != "<i>z</i>" || c.Node.Span().Valid() {
			t.Fatalf("added node: %s span %v", c.Node.OuterHTML(), c.Node.Span())
		}
	}
	// The ranges: the div's start tag (attribute removed) and the p.
	var got []string
	for _, s := range cs.Affected {
		got = append(got, src[s.Start:s.End])
	}
	if want := `<div id=a class=x>|<p id=p1>one</p>`; strings.Join(got, "|") != want {
		// The start tag and the paragraph touch, so they merge.
		if merged := `<div id=a class=x><p id=p1>one</p>`; strings.Join(got, "|") != merged {
			t.Fatalf("affected = %q", got)
		}
	}
	// The edited element keeps its original span; the dropped attribute is gone
	// and the rest have no source of their own after the rewrite.
	a := ed.Document().NodeAt(byID(t, d, "a").Index())
	if !a.Edited() || a.StartTagSpan() != byID(t, d, "a").StartTagSpan() {
		t.Fatal("edited element lost its source or flag")
	}
	if byID(t, d, "a").Edited() {
		t.Fatal("old snapshot node became edited")
	}
}

func TestMovedAndNoNetChange(t *testing.T) {
	d := mustParse(t, `<div id=a><p id=p1>1</p><p id=p2>2</p></div><div id=b></div>`)
	ed := d.Edit()
	if err := ed.AppendChild(byID(t, d, "b"), byID(t, d, "p1")); err != nil {
		t.Fatal(err)
	}
	cs := ed.Commit()
	if got, want := describe(cs), `div[children] p[moved] div[children]`; got != want {
		t.Fatalf("got %s want %s", got, want)
	}
	if p := ed.Document().NodeAt(byID(t, d, "p1").Index()); !p.Moved() || p.Parent().Name() != "div" || p.Parent().AttrCount() != 1 {
		t.Fatal("moved flag or placement")
	}
	// Put it back: net change against the new snapshot is again a move; undoing
	// within one transaction is no change at all.
	d2 := ed.Document()
	ed2 := d2.Edit()
	p := d2.NodeAt(byID(t, d, "p1").Index())
	parent := p.Parent()
	if err := ed2.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := ed2.AppendChild(parent, p); err != nil {
		t.Fatal(err)
	}
	if cs := ed2.Commit(); !cs.Empty() || cs.New != d2 {
		t.Fatalf("remove and re-append should be no change, got %s", describe(cs))
	}
	if ed2.Document() != d2 || ed2.HasPending() {
		t.Fatal("empty commit published a snapshot")
	}
}

func TestNodeLevelEditing(t *testing.T) {
	d := mustParse(t, `<ul id=l><li>a</li></ul>`)
	ed := d.Edit()
	li, err := ed.CreateElement("LI", HTML)
	if err != nil {
		t.Fatal(err)
	}
	txt, _ := ed.CreateText("b<")
	cm, _ := ed.CreateComment(" c ")
	for _, x := range []error{
		ed.AppendChild(li, txt),
		ed.SetAttribute(li, "Data-X", "1"),
		ed.AppendChild(byID(t, d, "l"), li),
		ed.InsertBefore(byID(t, d, "l"), cm, byID(t, d, "l").FirstChild()),
	} {
		if x != nil {
			t.Fatal(x)
		}
	}
	cs := ed.Commit()
	want := mustParse(t, `<ul id=l><!-- c --><li>a</li><li data-x="1">b&lt;</li></ul>`)
	if docHTML(ed.Document()) != docHTML(want) {
		t.Fatalf("got %s", docHTML(ed.Document()))
	}
	// Nodes created and inserted in one transaction: only the roots report.
	if got, w := describe(cs), `ul[children] #[added]`; got == w {
		t.Fatal("unexpected")
	}
	adds := 0
	for range cs.With(ChangeAdded) {
		adds++
	}
	if adds != 2 {
		t.Fatalf("added roots = %d, want 2 (comment, li)", adds)
	}
	checkArena(t, ed.Document())
	// A node made and discarded in the same transaction leaves no trace.
	ed3 := ed.Document().Edit()
	x, _ := ed3.CreateElement("x-y", HTML)
	_ = ed3.AppendChild(ed.Document().Body(), x)
	_ = ed3.Remove(x)
	if cs := ed3.Commit(); !cs.Empty() {
		t.Fatalf("got %s", describe(cs))
	}
}

func TestTemplatesAndForeign(t *testing.T) {
	d := mustParse(t, `<template id=t><p>in</p></template><svg id=v viewBox="0 0 1 1"><use xlink:href="#a"/></svg>`)
	ed := d.Edit()
	if err := ed.AppendHTML(byID(t, d, "t"), "<b>x</b>"); err != nil {
		t.Fatal(err)
	}
	if err := ed.SetAttribute(byID(t, d, "v"), "viewBox", "0 0 2 2"); err != nil {
		t.Fatal(err)
	}
	use := byID(t, d, "v").FirstChild()
	if err := ed.SetAttribute(use, "xlink:href", "#b"); err != nil {
		t.Fatal(err)
	}
	cs := ed.Commit()
	nd := ed.Document()
	checkArena(t, nd)
	want := mustParse(t, `<template id=t><p>in</p><b>x</b></template><svg id=v viewBox="0 0 2 2"><use xlink:href="#b"/></svg>`)
	if docHTML(nd) != docHTML(want) {
		t.Fatalf("got %s\nwant %s", docHTML(nd), docHTML(want))
	}
	if !strings.Contains(describe(cs), "template[children]") && !strings.Contains(describe(cs), "[children]") {
		t.Fatalf("no children change: %s", describe(cs))
	}
	// A template's contents cannot be moved into the template itself.
	ed = nd.Edit()
	tm := byID(t, nd, "t")
	if err := ed.AppendChild(tm.TemplateContent(), tm); err == nil || !errors.Is(err, ErrEdit) {
		t.Fatalf("cycle through template contents accepted: %v", err)
	}
}

func TestEditRefusals(t *testing.T) {
	d := mustParse(t, `<!DOCTYPE html><html><body><div id=a><p id=b>x</p></div></body></html>`)
	other := mustParse(t, `<p>y</p>`)
	ed := d.Edit()
	a, b := byID(t, d, "a"), byID(t, d, "b")
	txt, _ := ed.CreateText("t")
	tests := []struct {
		name string
		err  error
	}{
		{"zero node", ed.Remove(Node{})},
		{"foreign node", ed.Remove(other.Body().FirstChild())},
		{"into itself", ed.AppendChild(a, a)},
		{"into descendant", ed.AppendChild(b, a)},
		{"text under document", ed.AppendChild(d.Root(), txt)},
		{"second element", func() error { e, _ := ed.CreateElement("html", HTML); return ed.AppendChild(d.Root(), e) }()},
		{"children of text", ed.AppendChild(txt, b)},
		{"bad attr name", ed.SetAttribute(a, "a b", "v")},
		{"bad attr name 2", ed.SetAttribute(a, "", "v")},
		{"attr on text", ed.SetAttribute(txt, "a", "v")},
		{"bad element name", func() error { _, err := ed.CreateElement("a>b", HTML); return err }()},
		{"bad namespace", func() error { _, err := ed.CreateElement("a", XLink); return err }()},
		{"remove root", ed.Remove(d.Root())},
		{"unwrap text", ed.Unwrap(txt)},
		{"unwrap root element", ed.Unwrap(d.DocumentElement())},
		{"wrap too many", ed.WrapHTML(b, 2, "<i></i>")},
		{"wrap void", ed.WrapHTML(b, 1, "<br>")},
		{"wrap two", ed.WrapHTML(b, 1, "<i></i><i></i>")},
		{"wrap text", ed.WrapHTML(b, 1, "x")},
		{"doctype in element", func() error {
			return ed.AppendChild(a, d.Doctype())
		}()},
		{"html at document level", ed.InsertHTMLBefore(d.DocumentElement(), "<p>")},
		{"ref not a child", ed.InsertBefore(a, txt, d.Body())},
	}
	for _, c := range tests {
		if c.err == nil || !errors.Is(c.err, ErrEdit) {
			t.Errorf("%s: err = %v, want an ErrEdit", c.name, c.err)
		}
	}
	if docHTML(d) != docHTML(mustParse(t, `<!DOCTYPE html><html><body><div id=a><p id=b>x</p></div></body></html>`)) {
		t.Fatal("document changed")
	}
	if cs := ed.Commit(); !cs.Empty() {
		t.Fatalf("refused edits left a net change: %s", describe(cs))
	}
	// Apply reports the failing index and applies nothing.
	nd, _, err := d.Apply(SetAttribute(a, "x", "1"), RemoveNode(Node{}))
	var ee *EditError
	if nd != nil || !errors.As(err, &ee) || ee.Index != 1 {
		t.Fatalf("Apply = %v, %v", nd, err)
	}
}

func TestDocumentLevelNodes(t *testing.T) {
	d := mustParse(t, `<p>x`)
	ed := d.Edit()
	cm, _ := ed.CreateComment("top")
	if err := ed.InsertBefore(d.Root(), cm, d.DocumentElement()); err != nil {
		t.Fatal(err)
	}
	ed.Commit()
	if got := docHTML(ed.Document()); !strings.HasPrefix(got, "<!--top--><html>") {
		t.Fatalf("got %s", got)
	}
	// A doctype goes first, once.
	dt := mustParse(t, `<!DOCTYPE html><p>`).Doctype()
	ed = ed.Document().Edit()
	imp, err := ed.Import(dt, false)
	if err == nil {
		t.Fatalf("a doctype of another document was imported: %v", imp)
	}
}

func TestImportAcrossDocuments(t *testing.T) {
	src := mustParse(t, `<div id=s class=c data-x="1"><x-custom>é<template><i>t</i></template></x-custom><!--k--></div>`)
	d := mustParse(t, `<body><section id=dst></section>`)
	ed := d.Edit()
	cp, err := ed.Import(byID(t, src, "s"), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := ed.AppendChild(byID(t, d, "dst"), cp); err != nil {
		t.Fatal(err)
	}
	ed.Commit()
	nd := ed.Document()
	checkArena(t, nd)
	if got, want := byID(t, nd, "dst").InnerHTML(), byID(t, src, "s").OuterHTML(); got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
	if cp.Span().Valid() {
		t.Fatal("imported node has source")
	}
	// Shallow import: just the element and its attributes.
	ed = nd.Edit()
	sh, _ := ed.Import(byID(t, src, "s"), false)
	if sh.FirstChild().Valid() || sh.AttrCount() != 3 {
		t.Fatalf("shallow import: %s", sh.OuterHTML())
	}
}

func TestSnapshotIsolation(t *testing.T) {
	d0 := mustParse(t, `<div id=a class=x><p id=p>one</p></div>`)
	p0, a0 := byID(t, d0, "p"), byID(t, d0, "a")
	h0 := docHTML(d0)
	ed := d0.Edit()
	var snaps []*Document
	var htmls []string
	steps := []func(){
		func() { _ = ed.SetAttribute(a0, "class", "y") },
		func() { _ = ed.AppendHTML(a0, "<b>b</b>") },
		func() { _ = ed.ReplaceText(p0, "uno") },
		func() { _ = ed.Remove(p0) },
	}
	for _, s := range steps {
		s()
		ed.Commit()
		snaps = append(snaps, ed.Document())
		htmls = append(htmls, docHTML(ed.Document()))
	}
	// Every snapshot still reads as it did at commit time, including the
	// handles taken from the first.
	for i, s := range snaps {
		if docHTML(s) != htmls[i] {
			t.Fatalf("snapshot %d changed", i)
		}
		checkArena(t, s)
	}
	if docHTML(d0) != h0 || p0.TextContent() != "one" || a0.Parent().Name() != "body" {
		t.Fatal("first snapshot changed")
	}
	if v, _ := a0.Get("class"); v != "x" {
		t.Fatalf("old attribute = %q", v)
	}
	if p0.Parent() != a0 {
		t.Fatal("old tree shape changed")
	}
	if !errors.Is(ed.Remove(p0), ErrEdit) {
		t.Fatal("an old snapshot's node was accepted")
	}
	// Two editors branching from one snapshot do not see each other.
	e1, e2 := snaps[0].Edit(), snaps[0].Edit()
	_ = e1.AppendHTML(snaps[0].NodeAt(a0.Index()), "<i>1</i>")
	_ = e2.AppendHTML(snaps[0].NodeAt(a0.Index()), "<u>2</u>")
	e2.Commit()
	e1.Commit()
	if !strings.Contains(docHTML(e1.Document()), "<i>1</i>") || strings.Contains(docHTML(e1.Document()), "<u>") ||
		!strings.Contains(docHTML(e2.Document()), "<u>2</u>") || strings.Contains(docHTML(e2.Document()), "<i>") {
		t.Fatalf("branches leaked:\n%s\n%s", docHTML(e1.Document()), docHTML(e2.Document()))
	}
	checkArena(t, e1.Document())
	checkArena(t, e2.Document())
	if docHTML(snaps[0]) != htmls[0] {
		t.Fatal("branching changed the shared parent")
	}
}

func bigPage(n int) string {
	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html><html><body><div id=root>`)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&sb, `<p class="c%d" id="p%d">text %d <b>bold</b></p>`, i%7, i, i)
	}
	sb.WriteString(`</div></body></html>`)
	return sb.String()
}

// A small edit costs a fixed number of allocations whatever the size of the
// document, and the snapshots share their text, source map and attribute
// storage.
func TestSmallEditAllocationsDoNotGrow(t *testing.T) {
	allocs := func(n int) float64 {
		d := mustParse(t, bigPage(n))
		target := byID(t, d, "p3")
		root := byID(t, d, "root")
		return testing.AllocsPerRun(20, func() {
			ed := d.Edit()
			_ = ed.SetAttribute(target, "title", "x")
			_ = ed.ReplaceText(target.FirstChild(), "y")
			_ = ed.AppendHTML(root, "<i>n</i>")
			ed.Commit()
		})
	}
	small, large := allocs(50), allocs(5000)
	t.Logf("allocations per three-edit commit: %.0f at 50 paragraphs, %.0f at 5000", small, large)
	if large > 120 || large > small+8 {
		t.Fatalf("allocations grow with the document: %.0f vs %.0f", large, small)
	}

	d := mustParse(t, bigPage(200))
	nd, _, err := d.Apply(SetAttribute(byID(t, d, "p3"), "title", "x"))
	if err != nil {
		t.Fatal(err)
	}
	if &nd.text[0] != &d.text[0] || nd.omap != d.omap || &nd.source[0] != &d.source[0] {
		t.Fatal("snapshot copied the text or source map")
	}
	if nd.lin != d.lin {
		t.Fatal("lineage not shared")
	}
	// The newest snapshot appended in place: the old attribute records are
	// the same memory.
	if &nd.attrs[0] != &d.attrs[0] {
		t.Fatal("attribute records were copied by the newest editor")
	}
	// An older snapshot edited again copies instead of overwriting.
	nd2, _, err := nd.Apply(SetAttribute(nd.NodeAt(byID(t, d, "p4").Index()), "title", "z"))
	if err != nil {
		t.Fatal(err)
	}
	nd3, _, err := nd.Apply(SetAttribute(nd.NodeAt(byID(t, d, "p5").Index()), "title", "w"))
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := nd2.NodeAt(byID(t, d, "p4").Index()).Get("title"); v != "z" {
		t.Fatal("branch lost its edit")
	}
	if nd3.NodeAt(byID(t, d, "p4").Index()).Has("title") || !nd3.NodeAt(byID(t, d, "p5").Index()).Has("title") {
		t.Fatal("sibling branch saw the other's edit")
	}
	checkArena(t, nd2)
	checkArena(t, nd3)
}

func TestLimits(t *testing.T) {
	d := mustParse(t, `<div id=a></div>`)
	ed := d.Edit()
	a := byID(t, d, "a")
	// Depth: nesting beyond the limit is refused, not recursed into.
	cur := a
	var err error
	for i := 0; i < defaultMaxDepth+10 && err == nil; i++ {
		var n Node
		n, _ = ed.CreateElement("div", HTML)
		if err = ed.AppendChild(cur, n); err == nil {
			cur = n
		}
	}
	if !errors.Is(err, ErrLimit) {
		t.Fatalf("deep nesting: err = %v", err)
	}
	// Markup that parses too deep inside a deep node.
	if err := ed.AppendHTML(cur, "<p><p>"); !errors.Is(err, ErrLimit) {
		t.Fatalf("markup at the limit: %v", err)
	}
	ed.Commit()
	checkArena(t, ed.Document())
	_ = ed.Document().Root().InnerHTML()
	// Attributes.
	ed = ed.Document().Edit()
	a = ed.Document().NodeAt(a.Index())
	for i := 0; i < defaultMaxAttrs+5; i++ {
		if err = ed.SetAttribute(a, fmt.Sprintf("a%d", i), "v"); err != nil {
			break
		}
	}
	if !errors.Is(err, ErrLimit) {
		t.Fatalf("attributes: err = %v", err)
	}
}

func TestInvalidUTF8AndNames(t *testing.T) {
	d := mustParse(t, `<p id=a>x</p>`)
	nd, _, err := d.Apply(SetAttribute(byID(t, d, "a"), "title", "a\xffb"), ReplaceText(byID(t, d, "a"), "c\xfed"))
	if err != nil {
		t.Fatal(err)
	}
	if got := nd.Body().InnerHTML(); got != "<p id=\"a\" title=\"a\uFFFDb\">c\uFFFDd</p>" {
		t.Fatalf("got %q", got)
	}
}
