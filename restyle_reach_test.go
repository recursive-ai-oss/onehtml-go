package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

const reachPage = `<style>.a{color:red} .a + p{color:blue} ul li{margin:1px}</style>
<div id=d><p id=p1 class=a>one</p><p id=p2>two</p><ul><li id=l1>x</li></ul></div><section><span id=s>s</span></section>`

func indexes(ns []onehtml.Node) map[int]bool {
	m := map[int]bool{}
	for _, n := range ns {
		m[n.Index()] = true
	}
	return m
}

func TestStyleReach(t *testing.T) {
	doc, _ := onehtml.Parse(strings.NewReader(reachPage))
	prev := doc.Style()
	if _, ok := prev.ReachSince(prev); ok {
		t.Error("a snapshot reaches itself through no restyle")
	}
	if _, ok := doc.Style().ReachSince(prev); ok {
		t.Error("an unrelated style set answered a reach")
	}
	p1, _ := doc.SelectFirst("#p1")
	p2, _ := doc.SelectFirst("#p2")
	span, _ := doc.SelectFirst("#s")
	next, cs, err := doc.Apply(onehtml.SetAttribute(p1, "class", ""))
	if err != nil {
		t.Fatal(err)
	}
	cur, err := prev.Restyle(cs)
	if err != nil {
		t.Fatal(err)
	}
	reach, ok := cur.ReachSince(prev)
	if !ok {
		t.Fatal("no reach after a restyle")
	}
	all := indexes(reach.Elements)
	for _, s := range reach.Subtrees {
		all[s.Index()] = true
	}
	if !all[p1.Index()] || !all[p2.Index()] {
		t.Errorf("the edited element and its adjacent sibling must be reached: %v", all)
	}
	if all[span.Index()] {
		t.Errorf("an element no selector links to the edit was reached: %v", all)
	}
	// Elements outside the reach are the very same style; those inside may not be.
	n1, n2 := next.NodeAt(p1.Index()), next.NodeAt(p2.Index())
	if prev.ComputedStyle(p1).Same(cur.ComputedStyle(n1)) {
		t.Error("the edited element came out the same style")
	}
	_ = n2
	sp := next.NodeAt(span.Index())
	if !prev.ComputedStyle(span).Same(cur.ComputedStyle(sp)) {
		t.Error("an unreached element has another style object")
	}
	// A restyle of the restyle is not a restyle from prev.
	if _, ok := cur.ReachSince(doc.Style()); ok {
		t.Error("reach answered for a style set that is not the predecessor")
	}
}

func TestComputedStyleSame(t *testing.T) {
	doc, _ := onehtml.Parse(strings.NewReader(reachPage))
	st := doc.Style()
	p1, _ := doc.SelectFirst("#p1")
	p2, _ := doc.SelectFirst("#p2")
	a, b := st.ComputedStyle(p1), st.ComputedStyle(p2)
	if !a.Same(a) {
		t.Error("a style differs from itself")
	}
	if a.Same(b) {
		t.Error("red and blue paragraphs share a style")
	}
	var nilStyle *onehtml.ComputedStyle
	if nilStyle.Same(nilStyle) || a.Same(nil) || nilStyle.Same(a) || (&onehtml.ComputedStyle{}).Same(&onehtml.ComputedStyle{}) {
		t.Error("a nil or empty style is the same as something")
	}
}
