package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func parseStr(t *testing.T, s string, opts ...onehtml.ParseOption) *onehtml.Document {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(s), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func names(seq func(func(onehtml.Node) bool)) string {
	var out []string
	seq(func(n onehtml.Node) bool {
		switch n.Kind() {
		case onehtml.ElementNode:
			s := n.Name()
			if id, ok := n.Get("id"); ok {
				s += "#" + id
			}
			out = append(out, s)
		case onehtml.TextNode:
			if tx := strings.TrimSpace(n.Data()); tx != "" {
				out = append(out, "'"+tx+"'")
			}
		}
		return true
	})
	return strings.Join(out, " ")
}

const shadowPage = `<!doctype html><body><div id=h><template shadowrootmode=open shadowrootdelegatesfocus>
<p id=p1>x</p><slot name=a id=sa><i id=fb>fallback</i></slot><slot id=sd></slot></template>
<b id=l1 slot=a>one</b><u id=l2>two</u><b id=l3 slot=a>three</b>tail</div></body>`

func TestDeclarativeShadowRoot(t *testing.T) {
	doc := parseStr(t, shadowPage)
	h := doc.ElementByID("h")
	root := h.ShadowRoot()
	if !root.Valid() || root.Kind() != onehtml.ShadowRootNode {
		t.Fatalf("no shadow root: %v", root.Kind())
	}
	info, _ := root.ShadowRootInfo()
	if info.Mode != onehtml.ShadowOpen || !info.DelegatesFocus || info.Clonable {
		t.Errorf("info %+v", info)
	}
	if root.Host() != h || root.Parent().Valid() {
		t.Errorf("host link wrong")
	}
	// The template is not a child of the host: only the light children are.
	if got := names(h.Children()); got != "b#l1 u#l2 b#l3 'tail'" {
		t.Errorf("host children %q", got)
	}
	if got := names(root.Children()); got != "p#p1 slot#sa slot#sd" {
		t.Errorf("root children %q", got)
	}
	if p := doc.ElementByID("p1"); p.Valid() {
		t.Errorf("document-wide lookup entered the shadow tree")
	}
	if !h.TemplateContent().Valid() == false {
		t.Errorf("host has template content")
	}
	if r := root.FirstChild().ContainingShadowRoot(); r != root {
		t.Errorf("ContainingShadowRoot %v", r)
	}
	if !doc.HasShadowRoots() {
		t.Errorf("HasShadowRoots")
	}
}

func byIDIn(root onehtml.Node, id string) onehtml.Node {
	for n := range root.Descendants() {
		if v, _ := n.Get("id"); v == id && n.Kind() == onehtml.ElementNode {
			return n
		}
	}
	return onehtml.Node{}
}

func TestSlotAssignmentAndFlatTree(t *testing.T) {
	doc := parseStr(t, shadowPage)
	h := doc.ElementByID("h")
	root := h.ShadowRoot()
	sa, sd := byIDIn(root, "sa"), byIDIn(root, "sd")
	if !sa.IsSlot() || !sd.IsSlot() {
		t.Fatal("slots not recognised")
	}
	l1 := doc.ElementByID("l1")
	if l1.AssignedSlot() != sa || doc.ElementByID("l2").AssignedSlot() != sd {
		t.Errorf("assignment wrong")
	}
	if got := names(sa.AssignedNodes(false)); got != "b#l1 b#l3" {
		t.Errorf("sa assigned %q", got)
	}
	// "tail" is a text node: slottable, goes to the default slot with l2.
	if got := names(sd.AssignedNodes(false)); got != "u#l2 'tail'" {
		t.Errorf("sd assigned %q", got)
	}
	if got := names(h.FlatChildren()); got != "p#p1 slot#sa slot#sd" {
		t.Errorf("host flat children %q", got)
	}
	if got := names(sa.FlatChildren()); got != "b#l1 b#l3" {
		t.Errorf("slot flat children %q", got)
	}
	if l1.FlatParent() != sa || h.FlatParent() != doc.Body() || root.FirstChild().FlatParent() != h {
		t.Errorf("flat parents wrong")
	}
	if got := names(h.FlatDescendants()); !strings.HasPrefix(got, "p#p1 'x' slot#sa b#l1 'one' b#l3 'three' slot#sd u#l2") {
		t.Errorf("flat descendants %q", got)
	}
}

func TestFallbackAndNestedSlots(t *testing.T) {
	doc := parseStr(t, `<div id=outer><template shadowrootmode=open><span id=inner><template shadowrootmode=closed><slot id=s2><em id=fb2>f</em></slot></template><slot id=s1 slot=x><b id=fb1>g</b></slot></span></template></div>`)
	outer := doc.ElementByID("outer")
	or := outer.ShadowRoot()
	inner := byIDIn(or, "inner")
	if info, _ := inner.ShadowRoot().ShadowRootInfo(); info.Mode != onehtml.ShadowClosed {
		t.Fatalf("inner mode %v", info.Mode)
	}
	s1 := byIDIn(or, "s1")
	s2 := byIDIn(inner.ShadowRoot(), "s2")
	// s1 has slot=x, is a light child of inner: no slot named x, so unassigned;
	// the unnamed slot s2 does not take it.
	if s1.AssignedSlot().Valid() {
		t.Errorf("s1 should be unassigned")
	}
	// An empty slot flattens to its fallback.
	if got := names(s2.AssignedNodes(true)); got != "em#fb2" {
		t.Errorf("fallback %q", got)
	}
	if got := names(s2.FlatChildren()); got != "em#fb2" {
		t.Errorf("flat fallback %q", got)
	}
}

func TestInvalidShadowTemplatesStayOrdinary(t *testing.T) {
	for name, src := range map[string]string{
		"bad mode":     `<div id=h><template shadowrootmode=bogus><p>x</p></template></div>`,
		"bad host":     `<table id=h><template shadowrootmode=open><p>x</p></template></table>`,
		"flag off":     `<div id=h><template shadowrootmode=open><p>x</p></template></div>`,
		"no custom el": `<foo id=h><template shadowrootmode=open><p>x</p></template></foo>`,
	} {
		var opts []onehtml.ParseOption
		if name == "flag off" {
			opts = append(opts, onehtml.WithDeclarativeShadowRoots(false))
		}
		doc := parseStr(t, src, opts...)
		h := doc.ElementByID("h")
		if h.ShadowRoot().Valid() || doc.HasShadowRoots() {
			t.Errorf("%s: attached", name)
		}
		if h.FirstChild().Name() != "template" {
			t.Errorf("%s: template missing, child %q", name, h.FirstChild().Name())
		}
	}
	// A second template on one host stays an ordinary template.
	doc := parseStr(t, `<div id=h><template shadowrootmode=open>a</template><template shadowrootmode=open>b</template></div>`)
	h := doc.ElementByID("h")
	if h.ShadowRoot().TextContent() != "a" || h.FirstChild().Name() != "template" || h.FirstChild().TemplateContent().TextContent() != "b" {
		t.Errorf("second template: root %q", h.ShadowRoot().TextContent())
	}
	// Custom element hosts are allowed.
	doc = parseStr(t, `<x-foo id=h><template shadowrootmode=OPEN><p>x</p></template></x-foo>`)
	if !doc.ElementByID("h").ShadowRoot().Valid() {
		t.Errorf("custom element host refused")
	}
}

func TestShadowRootSourceExtent(t *testing.T) {
	src := `<div id=h><template shadowrootmode=open><p>x</p></template></div>`
	doc := parseStr(t, src)
	sp := doc.ElementByID("h").ShadowRoot().Span()
	if got := src[sp.Start:sp.End]; got != `<template shadowrootmode=open><p>x</p></template>` {
		t.Errorf("root span %q", got)
	}
}

func TestShadowDepthLimit(t *testing.T) {
	src := strings.Repeat(`<div><template shadowrootmode=open>`, 50)
	if _, err := onehtml.ParseBytes([]byte(src), onehtml.WithLimits(onehtml.Limits{MaxDepth: 20})); err == nil {
		t.Errorf("depth limit not applied to nested shadow roots")
	}
}

// Stepping by flat siblings visits exactly what FlatChildren lists, through
// slots, hosts and fallback content.
func TestFlatSiblingsMatchFlatChildren(t *testing.T) {
	doc := parseStr(t, shadowPage+`<b slot=a>1</b><u>2</u><i slot=a>3</i></div>`)
	count := 0
	for n := range doc.Root().FlatDescendants() {
		var want []onehtml.Node
		for c := range n.FlatChildren() {
			want = append(want, c)
		}
		var got []onehtml.Node
		for c := firstOf(n); c.Valid(); c = c.FlatNextSibling() {
			got = append(got, c)
			if p := c.FlatPrevSibling(); len(got) > 1 && p != got[len(got)-2] {
				t.Fatalf("prev of %s disagrees", c.Name())
			}
		}
		if len(got) != len(want) {
			t.Fatalf("%s: %d by sibling, %d by children", n.Name(), len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s child %d differs", n.Name(), i)
			}
		}
		count++
	}
	if count == 0 {
		t.Fatal("no nodes")
	}
}

func firstOf(n onehtml.Node) onehtml.Node {
	for c := range n.FlatChildren() {
		return c
	}
	return onehtml.Node{}
}
