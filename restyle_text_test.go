package onehtml

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// textEditRules read text through :empty, :has() and :dir(), the only ways a
// style can follow the character data of a text node.
var textEditRules = []string{
	"p:empty { height: 9px }",
	"div:has(> p:empty) { padding-left: 2px }",
	"div:has(p:empty) .c { color: teal }",
	"section:has(+ section p:empty) { margin-top: 3px }",
	"span:dir(rtl) { text-align: right; color: red }",
	"[dir=auto]:dir(rtl) { padding-left: 4px }",
	"bdi:dir(rtl) { margin-left: 5px }",
	"div:dir(rtl) p { border-top-width: 1px; border-top-style: solid }",
	"p { color: blue }",
	"li:empty + li { color: green }",
}

const textEditBody = `<section><div dir=auto><p>abc</p><span>x</span></div><div><p class=c>two</p><p></p></div></section>
<section><div dir=auto><span>text</span><bdi>b</bdi></div><ul><li></li><li>l</li></ul><p class=c>tail</p></section>
<div><span dir=auto>hello</span><p>q</p></div>`

// TestRestyleTextEditsMatchFresh changes the character data of random text
// nodes (to empty, to whitespace, to right-to-left text, back) and compares
// the restyled styles with a fresh cascade after each edit.
func TestRestyleTextEditsMatchFresh(t *testing.T) {
	seeds := 30
	if testing.Short() {
		seeds = 10
	}
	texts := []string{"", " ", "abc", "\u05e9\u05dc\u05d5\u05dd", "x y", "\u0627\u0644"}
	for seed := 0; seed < seeds; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		var sb strings.Builder
		sb.WriteString("<!DOCTYPE html><style>")
		for _, rule := range textEditRules {
			if r.Intn(4) != 0 {
				sb.WriteString(rule + "\n")
			}
		}
		sb.WriteString("</style><body>" + textEditBody)
		d, err := ParseBytes([]byte(sb.String()))
		if err != nil {
			t.Fatal(err)
		}
		st := d.Style()
		for step := 0; step < 12; step++ {
			for _, n := range elementList(st.doc) {
				st.ComputedStyle(n).Get("color")
			}
			var texts0 []Node
			for _, n := range allNodes(d) {
				if n.Kind() == TextNode {
					texts0 = append(texts0, n)
				}
			}
			var edits []Edit
			for k := r.Intn(2) + 1; k > 0 && len(texts0) > 0; k-- {
				edits = append(edits, ReplaceText(texts0[r.Intn(len(texts0))], texts[r.Intn(len(texts))]))
			}
			nd, cs, err := d.Apply(edits...)
			if err != nil {
				continue
			}
			inc, err := st.Restyle(cs)
			if err != nil {
				t.Fatal(err)
			}
			compareStyles(t, inc, nd.Style(), fmt.Sprintf("seed %d step %d", seed, step))
			d, st = nd, inc
		}
	}
}

// TestWithContextSameStateReturnsReceiver checks that asking for the context
// the styles already have costs nothing and keeps every computed style, and
// that a changed hover state still gives fresh styles.
func TestWithContextSameStateReturnsReceiver(t *testing.T) {
	d, err := ParseBytes([]byte(`<style>a:hover { color: red } p { color: blue }</style><a id=x>l</a><p>t</p>`))
	if err != nil {
		t.Fatal(err)
	}
	ctx := StyleContext{ViewportWidth: 800, ViewportHeight: 600}
	st := d.Style(WithStyleContext(ctx))
	if got := st.WithContext(ctx); got != st {
		t.Fatal("same context gave new styles")
	}
	x, _ := d.Root().SelectFirst("#x")
	hot := ctx
	hot.Hover = x
	h := st.WithContext(hot)
	if h == st || h.ComputedStyle(x).Get("color") == st.ComputedStyle(x).Get("color") {
		t.Fatal("hover did not restyle")
	}
	if got := h.WithContext(hot); got != h {
		t.Fatal("same hover context gave new styles")
	}
}

// BenchmarkRestyleTextEdit follows a change of one text node among 8,000
// paragraphs under a sheet of 300 rules, then reads every element's style as
// a renderer does.
func BenchmarkRestyleTextEdit(b *testing.B) {
	var css strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&css, ".c%d p, div.k%d > p:not(.x%d) { color: #%06x; margin: %dpx }\n", i, i, i, i*977, i%9)
	}
	css.WriteString("p:empty { display: none }\n")
	var page strings.Builder
	page.WriteString("<!doctype html><style>" + css.String() + "</style><body><div id=host>")
	for i := 0; i < 8000; i++ {
		fmt.Fprintf(&page, "<p class=c%d>paragraph %d</p>", i%300, i)
	}
	page.WriteString("</div>")
	d, err := ParseBytes([]byte(page.String()))
	if err != nil {
		b.Fatal(err)
	}
	st := d.Style()
	for _, n := range elementList(d) {
		st.ComputedStyle(n)
	}
	p := firstMatch(b, d, "p.c7")
	nd, cs, err := d.Apply(ReplaceText(p.FirstChild(), "edited"))
	if err != nil {
		b.Fatal(err)
	}
	inc, err := st.Restyle(cs)
	if err != nil {
		b.Fatal(err)
	}
	compareStyles(b, inc, nd.Style(), "text edit")
	els := elementList(nd)
	b.ReportAllocs()
	for b.Loop() {
		r, err := st.Restyle(cs)
		if err != nil {
			b.Fatal(err)
		}
		for _, n := range els {
			r.ComputedStyle(n)
		}
	}
}

// BenchmarkWithContextSame is the cost of asking for the context the styles
// already have, as a host does after every key press, on 8,000 paragraphs.
func BenchmarkWithContextSame(b *testing.B) {
	var page strings.Builder
	page.WriteString("<!doctype html><body><div id=host>")
	for i := 0; i < 8000; i++ {
		fmt.Fprintf(&page, "<p class=c%d>paragraph %d</p>", i%300, i)
	}
	d, err := ParseBytes([]byte(page.String()))
	if err != nil {
		b.Fatal(err)
	}
	ctx := StyleContext{ViewportWidth: 800, ViewportHeight: 600}
	st := d.Style(WithStyleContext(ctx))
	els := elementList(d)
	b.ReportAllocs()
	for b.Loop() {
		s := st.WithContext(ctx)
		for _, n := range els {
			s.ComputedStyle(n)
		}
	}
}
