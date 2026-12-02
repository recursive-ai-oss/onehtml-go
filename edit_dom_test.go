package onehtml

import (
	"errors"
	"strings"
	"testing"
)

// kindOf returns the kind of an edit refusal, or fails the test when err is
// not one.
func kindOf(t *testing.T, err error) EditKind {
	t.Helper()
	var ee *EditError
	if !errors.As(err, &ee) {
		t.Fatalf("err = %v, want an *EditError", err)
	}
	return ee.Kind
}

func TestEditErrorKinds(t *testing.T) {
	d := mustParse(t, `<!DOCTYPE html><p id=p>a</p><div id=d></div>`)
	other := mustParse(t, `<p>x</p>`)
	ed := d.Edit(WithEditorLimits(EditorLimits{MaxAttributes: 2, MaxValueLength: 4}))
	p, div := byID(t, d, "p"), byID(t, d, "d")
	txt := p.FirstChild()
	el, _ := ed.CreateElement("b", HTML)
	frag, _ := ed.CreateFragment()
	_ = ed.AppendChild(frag, el)
	el2, _ := ed.CreateElement("i", HTML)
	_ = ed.AppendChild(frag, el2)

	tests := []struct {
		name string
		err  error
		want EditKind
	}{
		{"into itself", ed.AppendChild(p, p), EditKindHierarchy},
		{"ancestor into descendant", ed.AppendChild(p, d.Body()), EditKindHierarchy},
		{"text under document", ed.AppendChild(d.Root(), txt), EditKindHierarchy},
		{"two elements via fragment", ed.AppendChild(d.Root(), frag), EditKindHierarchy},
		{"element before the doctype", ed.InsertBefore(d.Root(), el, d.Doctype()), EditKindHierarchy},
		{"children of text", ed.AppendChild(txt, el), EditKindHierarchy},
		{"ref not a child", ed.InsertBefore(p, el, div), EditKindNotFound},
		{"remove a non-child", ed.RemoveChild(p, div), EditKindNotFound},
		{"replace a non-child", ed.ReplaceChild(p, el, div), EditKindNotFound},
		{"foreign node", ed.Remove(other.Body().FirstChild()), EditKindWrongDocument},
		{"element name", func() error { _, err := ed.CreateElement("a b", HTML); return err }(), EditKindInvalidCharacter},
		{"attribute name", ed.SetAttribute(p, "1a", "x"), EditKindInvalidCharacter},
		{"class token", ed.AddClass(p, "a b"), EditKindInvalidCharacter},
		{"empty class token", ed.RemoveClass(p, ""), EditKindInvalidCharacter},
		{"value too long", ed.SetAttribute(p, "a", "12345"), EditKindLimit},
		{"text too long", func() error { _, err := ed.CreateText("12345"); return err }(), EditKindLimit},
		{"attribute on text", ed.SetAttribute(txt, "a", "v"), EditKindOther},
	}
	for _, c := range tests {
		if c.err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		if got := kindOf(t, c.err); got != c.want {
			t.Errorf("%s: kind %v, want %v (%v)", c.name, got, c.want, c.err)
		}
		if !errors.Is(c.err, ErrEdit) {
			t.Errorf("%s: not an ErrEdit", c.name)
		}
	}
	// A limit refusal also matches ErrLimit.
	if err := ed.SetAttribute(p, "a", "12345"); !errors.Is(err, ErrLimit) {
		t.Errorf("limit refusal does not match ErrLimit: %v", err)
	}
	// An element may only have two attributes here (id and a).
	if err := ed.SetAttribute(p, "a", "1"); err != nil {
		t.Fatal(err)
	}
	err := ed.SetAttribute(p, "b", "1")
	var le *LimitError
	if kindOf(t, err) != EditKindLimit || !errors.As(err, &le) || le.Limit != LimitAttributes {
		t.Errorf("second attribute: %v", err)
	}
	if err := ed.SetAttribute(p, "a", "2"); err != nil {
		t.Errorf("an existing attribute can still change: %v", err)
	}
}

func TestFragmentInsertionAndReplace(t *testing.T) {
	d := mustParse(t, `<ul id=u><li>1</li><li>2</li></ul>`)
	ed := d.Edit()
	u := byID(t, d, "u")
	f, err := ed.CreateFragment()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a", "b"} {
		e, _ := ed.CreateElement(n, HTML)
		if err := ed.AppendChild(f, e); err != nil {
			t.Fatal(err)
		}
	}
	if err := ed.InsertBefore(u, f, u.LastChild()); err != nil {
		t.Fatal(err)
	}
	if f.FirstChild().Valid() && ed.Pending().nodes[f.id].first >= 0 {
		t.Fatal("the fragment kept its children")
	}
	if got := ed.Pending().Root().InnerHTML(); !strings.Contains(got, `<ul id="u"><li>1</li><a></a><b></b><li>2</li></ul>`) {
		t.Fatalf("got %s", got)
	}
	// ReplaceChild with a fragment, and with a node that sits later in the list.
	g, _ := ed.CreateFragment()
	x, _ := ed.CreateElement("x", HTML)
	y, _ := ed.CreateElement("y", HTML)
	_ = ed.AppendChild(g, x)
	_ = ed.AppendChild(g, y)
	a := ed.Pending().NodeAt(u.Index()).FirstChild().NextSibling()
	if err := ed.ReplaceChild(u, g, a); err != nil {
		t.Fatal(err)
	}
	if got := ed.Pending().Root().InnerHTML(); !strings.Contains(got, `<li>1</li><x></x><y></y><b></b><li>2</li>`) {
		t.Fatalf("got %s", got)
	}
	// Replacing a node by the node after it keeps the order the DOM gives.
	if err := ed.ReplaceChild(u, Node{ed.Pending(), y.id}, Node{ed.Pending(), x.id}); err != nil {
		t.Fatal(err)
	}
	if got := ed.Pending().Root().InnerHTML(); !strings.Contains(got, `<li>1</li><y></y><b></b><li>2</li>`) {
		t.Fatalf("got %s", got)
	}
	checkArena(t, ed.Pending())
	cs := ed.Commit()
	checkChangeSet(t, cs)
}

func TestPrependAndInsertBeforeSelf(t *testing.T) {
	d := mustParse(t, `<ol id=o><li>1</li><li>2</li></ol>`)
	ed := d.Edit()
	o := byID(t, d, "o")
	first := o.FirstChild()
	if err := ed.PrependChild(o, first); err != nil {
		t.Fatalf("prepending the first child: %v", err)
	}
	if err := ed.InsertBefore(o, first, first); err != nil {
		t.Fatalf("inserting a node before itself: %v", err)
	}
	if err := ed.PrependChild(o, o.LastChild()); err != nil {
		t.Fatal(err)
	}
	if got := ed.Pending().Root().InnerHTML(); !strings.Contains(got, `<ol id="o"><li>2</li><li>1</li></ol>`) {
		t.Fatalf("got %s", got)
	}
}

func TestReplaceChildrenIsAtomic(t *testing.T) {
	d := mustParse(t, `<div id=a><p id=p>x</p><b>y</b></div>`)
	ed := d.Edit()
	a, p := byID(t, d, "a"), byID(t, d, "p")
	before := docHTML(ed.Pending())
	// The document element is an ancestor of the target: refused, and nothing moved.
	n, _ := ed.CreateElement("i", HTML)
	if err := ed.ReplaceChildren(a, n, d.DocumentElement()); kindOf(t, err) != EditKindHierarchy {
		t.Fatalf("err = %v", err)
	}
	if docHTML(ed.Pending()) != before {
		t.Fatalf("a refused ReplaceChildren changed the tree: %s", docHTML(ed.Pending()))
	}
	// Existing children may be reused, and a repeated node is placed once, last.
	t1, _ := ed.CreateText("t")
	if err := ed.ReplaceChildren(a, t1, p, t1); err != nil {
		t.Fatal(err)
	}
	if got := docHTML(ed.Pending()); !strings.Contains(got, `<div id="a"><p id="p">x</p>t</div>`) {
		t.Fatalf("got %s", got)
	}
	if err := ed.ReplaceChildren(a); err != nil {
		t.Fatal(err)
	}
	if got := docHTML(ed.Pending()); !strings.Contains(got, `<div id="a"></div>`) {
		t.Fatalf("got %s", got)
	}
	if err := ed.ReplaceChildren(d.Root()); kindOf(t, err) != EditKindHierarchy {
		t.Fatalf("document: %v", err)
	}
	checkArena(t, ed.Pending())
}

func TestSetInnerHTMLAndParseFragment(t *testing.T) {
	d := mustParse(t, `<div id=d><i>old</i></div><table id=t><tr></tr></table><template id=m><p>in</p></template>`)
	ed := d.Edit()
	if err := ed.SetInnerHTML(byID(t, d, "d"), `<b>x</b>y`); err != nil {
		t.Fatal(err)
	}
	if err := ed.SetInnerHTML(byID(t, d, "m"), `<td>c</td>`); err != nil {
		t.Fatal(err)
	}
	tr := byID(t, d, "t").FirstChild().FirstChild()
	frag, err := ed.ParseFragment(`<td>z`, tr)
	if err != nil {
		t.Fatal(err)
	}
	if err := ed.AppendChild(tr, frag); err != nil {
		t.Fatal(err)
	}
	want := `<div id="d"><b>x</b>y</div><table id="t"><tbody><tr><td>z</td></tr></tbody></table><template id="m"><td>c</td></template>`
	if got := docHTML(ed.Pending()); !strings.Contains(got, want) {
		t.Fatalf("got %s", got)
	}
	// A refused markup edit changes nothing more; emptying works.
	if err := ed.SetInnerHTML(byID(t, d, "d"), ``); err != nil {
		t.Fatal(err)
	}
	if got := docHTML(ed.Pending()); !strings.Contains(got, `<div id="d"></div>`) {
		t.Fatalf("got %s", got)
	}
	if _, err := ed.ParseFragment("x", d.Root()); err == nil {
		t.Fatal("a document is not a context element")
	}
	checkArena(t, ed.Pending())
	checkChangeSet(t, ed.Commit())
}

func TestCloneOfWorkingNodes(t *testing.T) {
	d := mustParse(t, `<div id=a class=k><p>x</p><template><b>t</b></template></div>`)
	ed := d.Edit()
	a := byID(t, d, "a")
	e, _ := ed.CreateElement("section", HTML)
	if err := ed.AppendChild(e, ed.Pending().NodeAt(a.Index())); err != nil {
		t.Fatal(err)
	}
	shallow, err := ed.Clone(e, false)
	if err != nil {
		t.Fatal(err)
	}
	deep, err := ed.Clone(e, true)
	if err != nil {
		t.Fatal(err)
	}
	if shallow.OuterHTML() != `<section></section>` {
		t.Fatalf("shallow = %s", shallow.OuterHTML())
	}
	if deep.OuterHTML() != e.OuterHTML() || deep.Index() == e.Index() {
		t.Fatalf("deep = %s", deep.OuterHTML())
	}
	if err := ed.SetAttribute(deep, "id", "z"); err != nil {
		t.Fatal(err)
	}
	if e.OuterHTML() == deep.OuterHTML() {
		t.Fatal("the clone is not independent")
	}
	if _, err := ed.Clone(d.Root(), true); err == nil {
		t.Fatal("cloned a document")
	}
}

func TestAttributeNamespacesAndToggle(t *testing.T) {
	d := mustParse(t, `<svg id=s><use/></svg><p id=p hidden=x>a</p>`)
	ed := d.Edit()
	use := byID(t, d, "s").FirstChild()
	if err := ed.SetAttributeNS(use, XLink, "xlink:href", "#a"); err != nil {
		t.Fatal(err)
	}
	if err := ed.SetAttributeNS(use, NoNamespace, "xlink:href", "#a"); kindOf(t, err) != EditKindOther {
		t.Fatalf("prefix without namespace: %v", err)
	}
	if err := ed.SetAttributeNS(use, XML, "xmlns:x", "u"); kindOf(t, err) != EditKindOther {
		t.Fatalf("xmlns prefix in the xml namespace: %v", err)
	}
	if err := ed.SetAttributeNS(use, NoNamespace, "a b", "u"); kindOf(t, err) != EditKindInvalidCharacter {
		t.Fatalf("bad name: %v", err)
	}
	if got := ed.Pending().NodeAt(use.Index()).OuterHTML(); got != `<use xlink:href="#a"></use>` {
		t.Fatalf("got %s", got)
	}
	p := byID(t, d, "p")
	cases := []struct {
		force []bool
		want  bool
	}{{nil, false}, {nil, true}, {[]bool{true}, true}, {[]bool{false}, false}, {[]bool{false}, false}}
	for i, c := range cases {
		got, err := ed.ToggleAttribute(p, "HIDDEN", c.force...)
		if err != nil || got != c.want {
			t.Fatalf("toggle %d = %v, %v; want %v", i, got, err, c.want)
		}
		if has := ed.Pending().NodeAt(p.Index()).Has("hidden"); has != c.want {
			t.Fatalf("toggle %d: has = %v", i, has)
		}
	}
	if _, err := ed.ToggleAttribute(p, "a b"); kindOf(t, err) != EditKindInvalidCharacter {
		t.Fatalf("toggle with a bad name: %v", err)
	}
}

func TestClassHelpers(t *testing.T) {
	d := mustParse(t, `<p id=p class=" a  b ">x</p><p id=q>y</p>`)
	ed := d.Edit()
	p, q := byID(t, d, "p"), byID(t, d, "q")
	class := func(n Node) string { v, _ := ed.Pending().NodeAt(n.Index()).Get("class"); return v }
	// Nothing changes, so nothing is rewritten.
	if err := ed.AddClass(p, "a", "b"); err != nil || ed.HasPending() {
		t.Fatalf("add present tokens: %v pending=%v", err, ed.HasPending())
	}
	if err := ed.RemoveClass(p, "zz"); err != nil || ed.HasPending() {
		t.Fatalf("remove absent token: %v pending=%v", err, ed.HasPending())
	}
	if err := ed.AddClass(q); err != nil || ed.HasPending() {
		t.Fatalf("add nothing: %v", err)
	}
	if err := ed.AddClass(p, "c", "a", "d"); err != nil || class(p) != "a b c d" {
		t.Fatalf("add: %q %v", class(p), err)
	}
	if err := ed.RemoveClass(p, "a", "d"); err != nil || class(p) != "b c" {
		t.Fatalf("remove: %q %v", class(p), err)
	}
	if err := ed.RemoveClass(p, "b", "c"); err != nil || class(p) != "" {
		t.Fatalf("remove all: %q %v", class(p), err)
	}
	if !ed.Pending().NodeAt(p.Index()).Has("class") {
		t.Fatal("the class attribute went with its last token")
	}
	for _, c := range []struct {
		force []bool
		want  bool
		class string
	}{{nil, true, "k"}, {nil, false, ""}, {[]bool{true}, true, "k"}, {[]bool{true}, true, "k"}, {[]bool{false}, false, ""}, {[]bool{false}, false, ""}} {
		got, err := ed.ToggleClass(q, "k", c.force...)
		if err != nil || got != c.want || class(q) != c.class {
			t.Fatalf("toggle(%v) = %v %q %v", c.force, got, class(q), err)
		}
	}
	if _, err := ed.ToggleClass(q, "\t"); kindOf(t, err) != EditKindInvalidCharacter {
		t.Fatalf("toggle with white space: %v", err)
	}
	// Style helpers match the Edit forms.
	if err := ed.SetStyle(q, "color", "red", true); err != nil {
		t.Fatal(err)
	}
	if err := ed.SetStyle(q, "margin", "0", false); err != nil {
		t.Fatal(err)
	}
	if err := ed.RemoveStyle(q, "color"); err != nil {
		t.Fatal(err)
	}
	if v, _ := ed.Pending().NodeAt(q.Index()).Get("style"); !strings.HasPrefix(v, "margin: 0") {
		t.Fatalf("style = %q", v)
	}
}

func TestEditorLimits(t *testing.T) {
	d := mustParse(t, `<p id=p>a</p>`)
	p := byID(t, d, "p")
	t.Run("nodes", func(t *testing.T) {
		ed := d.Edit(WithEditorLimits(EditorLimits{MaxNodes: d.Len() + 3}))
		var err error
		for i := 0; i < 10 && err == nil; i++ {
			_, err = ed.CreateComment("c")
		}
		var le *LimitError
		if !errors.As(err, &le) || le.Limit != LimitNodes {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("total attributes", func(t *testing.T) {
		ed := d.Edit(WithEditorLimits(EditorLimits{MaxTotalAttributes: 3}))
		// The page has one attribute already (id).
		if err := ed.SetAttribute(p, "a", "1"); err != nil {
			t.Fatal(err)
		}
		if err := ed.SetAttribute(d.Body(), "b", "1"); err != nil {
			t.Fatal(err)
		}
		err := ed.SetAttribute(d.Head(), "c", "1")
		var le *LimitError
		if !errors.As(err, &le) || le.Limit != LimitTotalAttributes {
			t.Fatalf("err = %v", err)
		}
		// Removing one makes room, and a discard forgets the count.
		if err := ed.RemoveAttribute(p, "a"); err != nil {
			t.Fatal(err)
		}
		if err := ed.SetAttribute(d.Head(), "c", "1"); err != nil {
			t.Fatal(err)
		}
		ed.Discard()
		if err := ed.SetAttribute(p, "a", "1"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("names", func(t *testing.T) {
		ed := d.Edit(WithEditorLimits(EditorLimits{MaxNames: 2}))
		var errs []error
		for _, n := range []string{"x-a", "x-b", "x-c", "x-a"} {
			_, err := ed.CreateElement(n, HTML)
			errs = append(errs, err)
		}
		if errs[0] != nil || errs[1] != nil || kindOf(t, errs[2]) != EditKindLimit || errs[3] != nil {
			t.Fatalf("errs = %v", errs)
		}
	})
	t.Run("depth", func(t *testing.T) {
		ed := d.Edit(WithEditorLimits(EditorLimits{MaxDepth: 6}))
		cur := p
		var err error
		for i := 0; i < 10 && err == nil; i++ {
			var e Node
			if e, err = ed.CreateElement("b", HTML); err == nil {
				if err = ed.AppendChild(cur, e); err == nil {
					cur = e
				}
			}
		}
		if kindOf(t, err) != EditKindLimit {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("negative removes a limit", func(t *testing.T) {
		ed := d.Edit(WithEditorLimits(EditorLimits{MaxValueLength: -1, MaxNames: -1}))
		if err := ed.SetAttribute(p, "x", strings.Repeat("v", 1<<20)); err != nil {
			t.Fatal(err)
		}
	})
}

func TestCommitKeepsDetachedNodes(t *testing.T) {
	d := mustParse(t, `<p id=p>a</p>`)
	ed := d.Edit()
	n, _ := ed.CreateElement("b", HTML)
	cs := ed.Commit()
	if !cs.Empty() {
		t.Fatalf("creating a detached node is a change: %s", describe(cs))
	}
	if cs.New != ed.Document() || cs.Old != d {
		t.Fatal("the snapshot with the new node was not published")
	}
	// The handle works in the next transaction.
	if err := ed.AppendChild(byID(t, ed.Document(), "p"), ed.Document().NodeAt(n.Index())); err != nil {
		t.Fatal(err)
	}
	cs = ed.Commit()
	checkChangeSet(t, cs)
	if len(cs.Changes) != 2 {
		t.Fatalf("got %s", describe(cs))
	}
	// With nothing made, no snapshot is published.
	cs = ed.Commit()
	if cs.Old != cs.New {
		t.Fatal("empty commit published")
	}
}

func TestChangeClassesAndInlineStyle(t *testing.T) {
	d := mustParse(t, `<p id=p class="a b" style="color: red; margin: 1px !important; width: 2px">x</p>`)
	ed := d.Edit()
	p := byID(t, d, "p")
	_ = ed.AddClass(p, "c")
	_ = ed.RemoveClass(p, "a")
	_ = ed.SetStyle(p, "color", "blue", false)
	_ = ed.RemoveStyle(p, "margin")
	_ = ed.SetStyle(p, "height", "3px", false)
	cs := ed.Commit()
	if len(cs.Changes) != 1 {
		t.Fatalf("got %s", describe(cs))
	}
	ch := cs.Changes[0]
	added, removed := ch.Classes()
	if strings.Join(added, ",") != "c" || strings.Join(removed, ",") != "a" {
		t.Fatalf("classes +%v -%v", added, removed)
	}
	var got []string
	for _, s := range ch.InlineStyle() {
		got = append(got, s.Property+":"+s.Old+">"+s.New)
	}
	want := "color:red>blue height:>3px margin:1px !important>"
	if strings.Join(got, " ") != want {
		t.Fatalf("inline styles %q, want %q", strings.Join(got, " "), want)
	}
	// A white-space change of class is no class change.
	ed2 := cs.New.Edit()
	_ = ed2.SetAttribute(cs.New.NodeAt(p.Index()), "class", "  b   c ")
	cs2 := ed2.Commit()
	if a, r := cs2.Changes[0].Classes(); len(a)+len(r) != 0 {
		t.Fatalf("classes +%v -%v", a, r)
	}
}

func TestImpact(t *testing.T) {
	page := `<!DOCTYPE html><html><head><style>a{}</style><link rel=stylesheet href=a.css></head><body><p id=p>x</p><template id=t><b>t</b></template></body></html>`
	d := mustParse(t, page)
	apply := func(f func(ed *Editor)) StyleImpact {
		ed := d.Edit()
		f(ed)
		return ed.Commit().Impact()
	}
	p := byID(t, d, "p")
	if got := apply(func(ed *Editor) { _ = ed.SetAttribute(p, "x", "1") }); got != ImpactAttributes {
		t.Errorf("attribute: %v", got)
	}
	if got := apply(func(ed *Editor) { _ = ed.ReplaceText(p.FirstChild(), "y") }); got != ImpactText {
		t.Errorf("text: %v", got)
	}
	if got := apply(func(ed *Editor) { _ = ed.Remove(p) }); got != ImpactStructure {
		t.Errorf("remove: %v", got)
	}
	style := d.Head().FirstChild()
	if got := apply(func(ed *Editor) { _ = ed.ReplaceText(style.FirstChild(), "b{}") }); got != ImpactText|ImpactStyleSheets {
		t.Errorf("style text: %v", got)
	}
	if got := apply(func(ed *Editor) { _ = ed.SetAttribute(style.NextSibling(), "href", "b.css") }); got != ImpactAttributes|ImpactStyleSheets {
		t.Errorf("link: %v", got)
	}
	if got := apply(func(ed *Editor) { _ = ed.Remove(style) }); got != ImpactStructure|ImpactStyleSheets {
		t.Errorf("style removed: %v", got)
	}
	if got := apply(func(ed *Editor) { _ = ed.Remove(d.Head()) }); !got.Has(ImpactStyleSheets) {
		t.Errorf("head removed: %v", got)
	}
	if got := apply(func(ed *Editor) { _ = ed.AppendHTML(byID(t, d, "t"), "<i>z</i>") }); got != 0 {
		t.Errorf("template contents: %v", got)
	}
	if (*ChangeSet)(nil).Impact() != 0 || StyleImpact(0).String() != "none" {
		t.Error("nil set or empty impact")
	}
	if s := (ImpactAttributes | ImpactStyleSheets).String(); s != "attributes|style-sheets" {
		t.Errorf("String = %q", s)
	}
}

func TestMergeEqualsOneBigCommit(t *testing.T) {
	page := `<div id=a class=x><p id=p1>one</p><p>two</p><template><b>t</b></template></div><ul><li>a<li>b</ul>`
	d := mustParse(t, page)
	ed := d.Edit()
	var sets []*ChangeSet
	commit := func() { sets = append(sets, ed.Commit()) }
	cur := func(n Node) Node { return ed.Pending().NodeAt(n.Index()) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	a, p1 := byID(t, d, "a"), byID(t, d, "p1")
	p2 := p1.NextSibling()
	n, err := ed.CreateElement("section", HTML)
	must(err)
	must(ed.AppendChild(cur(a), n))
	must(ed.SetAttribute(cur(p1), "title", "t1"))
	commit()
	must(ed.SetAttribute(cur(p1), "title", "t2"))
	must(ed.Remove(cur(n)))
	must(ed.ReplaceText(cur(p1).FirstChild(), "uno"))
	commit()
	must(ed.PrependChild(cur(a), cur(p2)))
	must(ed.AddClass(cur(a), "y"))
	commit()
	must(ed.SetAttribute(cur(p1), "title", "t2")) // no edit
	commit()
	must(ed.SetAttribute(cur(p1), "title", "t3"))
	must(ed.AppendChild(cur(a), cur(n)))
	commit()

	merged := sets[0]
	for _, s := range sets[1:] {
		var err error
		if merged, err = merged.Merge(s); err != nil {
			t.Fatal(err)
		}
	}
	if merged.Old != d || merged.New != ed.Document() {
		t.Fatal("merged set has the wrong ends")
	}
	checkChangeSet(t, merged)
	// Net: title changed once, the section ended up in the tree, the text
	// and the class changed, and p2 moved to the front.
	desc := describe(merged)
	for _, w := range []string{`title:"">"t3"`, "section[added]", "#uno[text]", `class:"x">"x y"`, "p[moved"} {
		if !strings.Contains(desc, w) {
			t.Errorf("merged set lacks %q: %s", w, desc)
		}
	}
	// Out-of-order sets are refused.
	if _, err := sets[1].Merge(sets[0]); !errors.Is(err, ErrStaleChanges) {
		t.Errorf("merge out of order: %v", err)
	}
	if m, err := (*ChangeSet)(nil).Merge(sets[0]); err != nil || m != sets[0] {
		t.Errorf("nil merge: %v", err)
	}
}

func TestMergeCancelsInsertThenRemove(t *testing.T) {
	d := mustParse(t, `<p>a</p>`)
	ed := d.Edit()
	n, _ := ed.CreateElement("b", HTML)
	_ = ed.AppendChild(d.Body(), n)
	c1 := ed.Commit()
	_ = ed.Remove(ed.Pending().NodeAt(n.Index()))
	c2 := ed.Commit()
	m, err := c1.Merge(c2)
	if err != nil || !m.Empty() {
		t.Fatalf("merged = %v, %v", describe(m), err)
	}
}

func TestTemplateChangesAreInTemplate(t *testing.T) {
	d := mustParse(t, `<template id=t></template><p id=p></p>`)
	ed := d.Edit()
	_ = ed.AppendHTML(byID(t, d, "t"), "<b></b>")
	_ = ed.SetAttribute(byID(t, d, "p"), "x", "1")
	cs := ed.Commit()
	var in, out int
	for _, c := range cs.Changes {
		if c.InTemplate() {
			in++
		} else {
			out++
		}
	}
	if in == 0 || out == 0 {
		t.Fatalf("in = %d out = %d: %s", in, out, describe(cs))
	}
}
