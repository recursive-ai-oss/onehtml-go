package accessibility_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

func build(t testing.TB, html string, opts ...accessibility.Option) *accessibility.AXTree {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	tr, err := accessibility.Tree(doc, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func lookup(tr *accessibility.AXTree, id string) (accessibility.Node, bool) {
	for n := range tr.Document().Root().Descendants() {
		if v, ok := n.Get("id"); ok && v == id {
			return tr.NodeFor(n)
		}
	}
	return accessibility.Node{}, false
}

// byID finds the tree node of the element with the id.
func byID(t testing.TB, tr *accessibility.AXTree, id string) accessibility.Node {
	t.Helper()
	for n := range tr.Document().Root().Descendants() {
		if v, ok := n.Get("id"); ok && v == id {
			ax, ok := tr.NodeFor(n)
			if !ok {
				t.Fatalf("#%s has no tree node", id)
			}
			return ax
		}
	}
	t.Fatalf("no element #%s", id)
	return accessibility.Node{}
}

func TestRoles(t *testing.T) {
	cases := []struct{ html, id, role string }{
		{`<a id=x href=#>l</a>`, "x", "link"},
		{`<a id=x>l</a>`, "x", "generic"},
		{`<button id=x>b</button>`, "x", "button"},
		{`<input id=x>`, "x", "textbox"},
		{`<input id=x type=checkbox>`, "x", "checkbox"},
		{`<input id=x type=range>`, "x", "slider"},
		{`<input id=x type=search>`, "x", "searchbox"},
		{`<select id=x><option>a</select>`, "x", "combobox"},
		{`<select id=x size=3><option>a</select>`, "x", "listbox"},
		{`<h3 id=x>h</h3>`, "x", "heading"},
		{`<nav id=x></nav>`, "x", "navigation"},
		{`<main id=x></main>`, "x", "main"},
		{`<ul id=x><li>a</ul>`, "x", "list"},
		{`<img id=x alt=a src=a.png>`, "x", "image"},
		{`<img id=x alt="" src=a.png>`, "x", "none"},
		{`<div id=x role=button>b</div>`, "x", "button"},
		{`<div id=x role="bogus button">b</div>`, "x", "button"},
		{`<div id=x role=bogus>b</div>`, "x", "generic"},
		{`<table><tr><td id=x>c</table>`, "x", "cell"},
		{`<table><tr><th id=x>c</table>`, "x", "columnheader"},
		{`<table role=presentation id=t><tr><td id=x>c</table>`, "t", "none"},
		{`<header id=x></header>`, "x", "banner"},
		{`<section><header id=x></header></section>`, "x", "generic"},
		{`<section id=x aria-label=s></section>`, "x", "region"},
		{`<ul><li id=x>a</ul>`, "x", "listitem"},
		{`<ul role=none><li id=x>a</ul>`, "x", "none"},
		{`<button id=x role=presentation>b</button>`, "x", "button"}, // focusable: the conflict resolution keeps the native role
		{`<h1 id=x role=none>h</h1>`, "x", "none"},
		{`<details><summary id=x>s</summary></details>`, "x", "DisclosureTriangle"},
	}
	for _, c := range cases {
		tr := build(t, c.html)
		n := byID(t, tr, c.id)
		got := n.Role()
		if c.role == "DisclosureTriangle" {
			got = n.ChromeRole()
		}
		if got != c.role {
			t.Errorf("%s: role %q, want %q", c.html, got, c.role)
		}
	}
}

func TestNames(t *testing.T) {
	cases := []struct{ html, want string }{
		{`<button id=x aria-label="Close">x</button>`, "Close"},
		{`<button id=x>Save <b>now</b></button>`, "Save now"},
		{`<span id=a>One</span><span id=b>Two</span><div id=x role=group aria-labelledby="a b"></div>`, "One Two"},
		{`<label for=x>Email</label><input id=x>`, "Email"},
		{`<label>Wrap <input id=x></label>`, "Wrap"},
		{`<input id=x title=tip>`, "tip"},
		{`<input id=x placeholder=ph>`, "ph"},
		{`<img id=x alt="Logo" src=a.png>`, "Logo"},
		{`<fieldset id=x><legend>Legend</legend></fieldset>`, "Legend"},
		{`<table id=x><caption>Cap</caption><tr><td>c</table>`, "Cap"},
		{`<a id=x href=#><img alt="inner" src=a.png></a>`, "inner"},
		{`<div hidden id=h>Hidden</div><div id=x role=group aria-labelledby=h></div>`, "Hidden"},
		{`<div id=x role=group aria-labelledby=x aria-label=self></div>`, "self"},
		{`<button id=x>a<span style="display:none">b</span>c</button>`, "ac"},
		{`<style>#x::before{content:"pre "}</style><button id=x>go</button>`, "pre go"},
		{`<input id=x type=button value=V>`, "V"},
		{`<input id=x type=submit>`, "Submit"},
	}
	for _, c := range cases {
		tr := build(t, c.html)
		if got := byID(t, tr, "x").Name(); got != c.want {
			t.Errorf("%s: name %q, want %q", c.html, got, c.want)
		}
	}
}

func TestDescription(t *testing.T) {
	tr := build(t, `<span id=d>Help text</span><input id=x aria-describedby=d><button id=y title=t>b</button>`)
	if got := byID(t, tr, "x").Description(); got != "Help text" {
		t.Errorf("describedby: %q", got)
	}
	if got := byID(t, tr, "y").Description(); got != "t" {
		t.Errorf("title as description: %q", got)
	}
}

func TestIgnored(t *testing.T) {
	cases := []struct {
		html    string
		ignored bool
	}{
		{`<div id=x hidden>a</div>`, true},
		{`<div id=x aria-hidden=true>a</div>`, true},
		{`<div id=x style="display:none">a</div>`, true},
		{`<div id=x style="visibility:hidden">a</div>`, true},
		{`<div id=x inert>a</div>`, true},
		{`<p id=x>a</p>`, false},
		{`<button id=x>a</button>`, false},
		{`<div id=x aria-hidden=true><button id=y>b</button></div>`, true},
	}
	for _, c := range cases {
		tr := build(t, c.html)
		n, ok := lookup(tr, "x")
		if !ok {
			// A box-less element has no node at all, which counts as ignored.
			if !c.ignored {
				t.Errorf("%s: no node, want exposed", c.html)
			}
			continue
		}
		if n.Ignored() != c.ignored {
			t.Errorf("%s: ignored %v, want %v (%v)", c.html, n.Ignored(), c.ignored, n.IgnoredReasons())
		}
	}
	tr := build(t, `<div aria-hidden=true><button id=y>b</button></div>`)
	if y, ok := lookup(tr, "y"); ok && !y.Ignored() {
		t.Error("a button inside aria-hidden content must be ignored")
	}
}

func TestProperties(t *testing.T) {
	tr := build(t, `<input id=a type=checkbox checked><input id=b required disabled><button id=c aria-expanded=false>x</button><h2 id=d>h</h2><div id=e role=slider aria-valuenow=5 aria-valuemin=0 aria-valuemax=10></div>`)
	check := func(id, name, want string) {
		t.Helper()
		p, ok := byID(t, tr, id).Property(name)
		if !ok || p.String() != want {
			t.Errorf("#%s %s = %q (present %v), want %q", id, name, p.String(), ok, want)
		}
	}
	check("a", "checked", "true")
	check("b", "required", "true")
	check("b", "disabled", "true")
	check("c", "expanded", "false")
	check("d", "level", "2")
	if _, ok := byID(t, tr, "c").Property("nonesuch"); ok {
		t.Error("unknown property reported")
	}
}

func TestPosition(t *testing.T) {
	tr := build(t, `<ul><li id=a>1<li id=b>2<li id=c>3</ul>`)
	pos, size, ok := byID(t, tr, "b").Position()
	if !ok || pos != 2 || size != 3 {
		t.Errorf("position %d of %d (%v)", pos, size, ok)
	}
}

func TestAriaOwns(t *testing.T) {
	tr := build(t, `<div id=o role=list aria-owns="b"></div><div id=p role=list><div id=b role=listitem>x</div></div>`)
	b := byID(t, tr, "b")
	if got := b.Parent().DOM(); got.Index() != byID(t, tr, "o").DOM().Index() {
		t.Errorf("owned item's parent is %v, want the owner", got.Name())
	}
	// Two owners: the first in document order wins.
	tr = build(t, `<div id=o1 role=list aria-owns="b"></div><div id=o2 role=list aria-owns="b"></div><div id=b role=listitem>x</div>`)
	if p := byID(t, tr, "b").Parent(); p.DOM().Index() != byID(t, tr, "o1").DOM().Index() {
		t.Error("first owner must win")
	}
	// A cycle must not hang.
	tr = build(t, `<div id=a aria-owns=b><div id=b aria-owns=a>x</div></div>`)
	if tr.Len() == 0 {
		t.Error("empty tree")
	}
}

func TestTreeStructure(t *testing.T) {
	tr := build(t, `<title>Doc</title><main><p>hi</p></main>`)
	root := tr.Root()
	if root.Role() != "RootWebArea" || root.Name() != "Doc" {
		t.Errorf("root: %q %q", root.Role(), root.Name())
	}
	var exposed []string
	for n := range root.Exposed() {
		exposed = append(exposed, n.Role())
	}
	if got := strings.Join(exposed, " "); got != "main" {
		t.Errorf("exposed: %s", got)
	}
	if _, ok := tr.NodeFor(tr.Document().Root()); !ok {
		t.Error("document node has no tree node")
	}
}

func TestReadingView(t *testing.T) {
	tr := build(t, `<header><h1>Hi</h1></header><main lang=fr><p>Some <b>bold</b> text</p><ul><li>a<li>b</ul><button>OK</button></main><div aria-hidden=true>no</div>`)
	want := strings.Join([]string{
		"> banner landmark",
		"  E heading level 1: Hi",
		"< end of banner landmark",
		"> main landmark  [fr]",
		"  T Some bold text  [fr]",
		"  > list with 2 items  [fr]",
		"    E item 1 of 2  [fr]",
		"    T a  [fr]",
		"    E item 2 of 2  [fr]",
		"    T b  [fr]",
		"  < end of list  [fr]",
		"  E button: OK  [fr]",
		"< end of main landmark  [fr]",
	}, "\n")
	rv := tr.ReadingView()
	if got := rv.String(); got != want {
		t.Errorf("reading view:\n%s\nwant:\n%s", got, want)
	}
	n := 0
	for range rv.Items() {
		n++
	}
	if n != rv.Len() {
		t.Errorf("Items yielded %d, Len %d", n, rv.Len())
	}
}

func TestNavigationLists(t *testing.T) {
	tr := build(t, `<nav aria-label=Main><a href="#top">Top</a><a href="/x">X</a></nav><main><h1>A</h1><h2 lang=de>B</h2>
<input id=i required value=v aria-label=Field><button>go</button><table><caption>Cap</caption><tr><th>H<td>d</table><table role=presentation><tr><td>x</table></main>`)
	nl := tr.NavigationLists()
	if len(nl.Headings) != 2 || nl.Headings[1].Level != 2 || nl.Headings[1].Lang != "de" {
		t.Errorf("headings: %+v", nl.Headings)
	}
	if len(nl.Landmarks) != 2 || nl.Landmarks[0].Role != "navigation" || nl.Landmarks[0].Name != "Main" {
		t.Errorf("landmarks: %+v", nl.Landmarks)
	}
	if len(nl.Links) != 2 || !nl.Links[0].SamePage || nl.Links[1].SamePage || nl.Links[1].Href != "/x" {
		t.Errorf("links: %+v", nl.Links)
	}
	if len(nl.FormFields) != 1 || !nl.FormFields[0].Required || nl.FormFields[0].Label != "Field" || nl.FormFields[0].Value != "v" {
		t.Errorf("form fields: %+v", nl.FormFields)
	}
	if len(nl.Tables) != 1 || nl.Tables[0].Caption != "Cap" || nl.Tables[0].Rows != 1 || nl.Tables[0].Columns != 2 {
		t.Errorf("tables: %+v", nl.Tables)
	}
}

func TestNilDocument(t *testing.T) {
	if _, err := accessibility.Tree(nil); err != accessibility.ErrNoDocument {
		t.Errorf("Tree(nil) error = %v", err)
	}
}

func TestFactsMismatch(t *testing.T) {
	if _, err := accessibility.ParseFacts([]byte(`not json`), nil); err == nil {
		t.Error("malformed facts accepted")
	}
	snap := `{"documents":[{"nodes":{"parentIndex":[-1,0],"nodeType":[9,1],"nodeName":[0,1],"nodeValue":[],"backendNodeId":[]},"layout":{"nodeIndex":[],"styles":[],"bounds":[],"text":[]},"textBoxes":{"layoutIndex":[]}}],"strings":["#document","DIV"]}`
	f, err := accessibility.ParseFacts([]byte(snap), nil)
	if err != nil {
		t.Skipf("minimal snapshot not accepted: %v", err)
	}
	doc, _ := onehtml.ParseBytes([]byte(`<p>x</p>`))
	if _, err := accessibility.Tree(doc, accessibility.WithFacts(f)); err == nil {
		t.Error("a snapshot of another document must be an error")
	} else if !strings.Contains(err.Error(), "snapshot") && !strings.Contains(err.Error(), "match") {
		t.Errorf("unexpected error text: %v", err)
	}
}

// Crafted inputs that would be quadratic or unbounded without the caches and
// work budgets: each must finish quickly.
func TestLimits(t *testing.T) {
	if testing.Short() {
		t.Skip("stress")
	}
	gens := map[string]func(n int) string{
		"labelledby chain": func(n int) string {
			var sb strings.Builder
			for i := 0; i < n; i++ {
				fmt.Fprintf(&sb, `<div id=a%d aria-labelledby=a%d>x%d</div>`, i, i+1, i)
			}
			return sb.String()
		},
		"radios": func(n int) string {
			return `<form>` + strings.Repeat(`<input type=radio name=r required>`, n)
		},
		"selected options": func(n int) string {
			return `<select>` + strings.Repeat(`<option selected>o`, n)
		},
		"labels": func(n int) string {
			var sb strings.Builder
			for i := 0; i < n; i++ {
				fmt.Fprintf(&sb, `<label for=i%d>l</label><input id=i%d>`, i, i)
			}
			return sb.String()
		},
		"owns cycle": func(n int) string {
			var sb strings.Builder
			for i := 0; i < n; i++ {
				fmt.Fprintf(&sb, `<div id=d%d aria-owns="d%d d%d">x</div>`, i, (i+1)%n, (i+2)%n)
			}
			return sb.String()
		},
	}
	for name, g := range gens {
		doc, err := onehtml.ParseBytes([]byte(g(20000)))
		if err != nil {
			t.Fatal(name, err)
		}
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		tr, err := accessibility.Tree(doc)
		if err != nil {
			t.Fatal(name, err)
		}
		tr.ReadingView()
		tr.NavigationLists()
		// Bounds on work, not on time: a clock also fails on a busy machine.
		runtime.ReadMemStats(&after)
		if got, limit := after.TotalAlloc-before.TotalAlloc, uint64(256<<20+4096*doc.Len()); got > limit || accessibility.Work(tr) > 4<<20+doc.Len() {
			t.Errorf("%s: %d bytes allocated, name work %d, for %d nodes", name, got, accessibility.Work(tr), doc.Len())
		}
	}
}

// The zero Node, which NodeFor returns for an element that has no node in
// the tree, answers every question with an empty value.
func TestZeroNode(t *testing.T) {
	tr := build(t, `<div id=gone style="display:none"><p>x</p></div><p>y</p>`)
	var gone onehtml.Node
	for n := range tr.Document().Root().Descendants() {
		if v, _ := n.Get("id"); v == "gone" {
			gone = n
		}
	}
	z, ok := tr.NodeFor(gone)
	if ok || z.Valid() {
		t.Fatalf("hidden element has a node: %v %v", z, ok)
	}
	if z.Role() != "" || z.ChromeRole() != "" || z.Name() != "" || z.Description() != "" ||
		z.Ignored() || z.IgnoredReasons() != nil || z.IsText() || z.IsGenerated() ||
		z.Depth() != 0 || z.Index() != -1 || z.Parent().Valid() || z.DOM().Valid() {
		t.Error("zero Node answered a non-empty value")
	}
	if v, has := z.Value(); v != "" || has {
		t.Error("zero Node has a value")
	}
	if z.Properties() != nil {
		t.Error("zero Node has properties")
	}
	if _, ok := z.Property("checked"); ok {
		t.Error("zero Node has a property")
	}
	if _, _, ok := z.Position(); ok {
		t.Error("zero Node has a position")
	}
	for range z.Children() {
		t.Error("zero Node has children")
	}
	for range z.Exposed() {
		t.Error("zero Node has exposed children")
	}
}
