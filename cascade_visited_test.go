package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

const visitedPage = `<style>a:link { color: blue } a:visited { color: purple; background-color: yellow } a:visited span { color: red }</style>
<a id=v href="/v">seen <span id=s>inner</span></a><a id=u href="/u">new</a><a id=n>none</a>`

// The ordinary style never shows that a link was visited; the visited style
// does, and the elements inside the link inherit from it.
func TestVisitedStyle(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(visitedPage))
	v, u, s := byID(t, doc, "v"), byID(t, doc, "u"), byID(t, doc, "s")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Visited: []onehtml.Node{v}}}))
	if got := st.ComputedStyle(v).Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("ComputedStyle of a visited link: color %q, want blue", got)
	}
	if got := st.ComputedStyle(v).Get("background-color"); got != "rgba(0, 0, 0, 0)" {
		t.Errorf("ComputedStyle of a visited link: background %q", got)
	}
	if got := st.VisitedStyle(v).Get("color"); got != "rgb(128, 0, 128)" {
		t.Errorf("VisitedStyle color %q, want purple", got)
	}
	if got := st.VisitedStyle(v).Get("background-color"); got != "rgb(255, 255, 0)" {
		t.Errorf("VisitedStyle background %q, want yellow", got)
	}
	if got := st.VisitedStyle(u).Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("an unvisited link is still :link: color %q", got)
	}
	if got := st.VisitedStyle(s).Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("a descendant of a visited link: color %q, want red", got)
	}
}

// No selector API sees a visited link, and without visited links the two
// styles are the same.
func TestVisitedHiddenFromQueries(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(visitedPage))
	v := byID(t, doc, "v")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Visited: []onehtml.Node{v}}}))
	visited, err := doc.Select(":visited")
	if err != nil || len(visited) != 0 {
		t.Errorf("Select(:visited) = %d nodes, %v; want none", len(visited), err)
	}
	links, _ := doc.Select("a:link")
	if len(links) != 2 {
		t.Errorf("Select(a:link) = %d nodes, want the 2 links", len(links))
	}
	plain := doc.Style()
	if a, b := plain.VisitedStyle(v).Get("color"), plain.ComputedStyle(v).Get("color"); a != b {
		t.Errorf("without visited links VisitedStyle %q != ComputedStyle %q", a, b)
	}
	if got := st.VisitedStyle(onehtml.Node{}); got != nil {
		t.Error("VisitedStyle of the zero Node is not nil")
	}
}

// Under forced colors a visited link takes VisitedText, which the forced
// palettes may give the same colour as LinkText.
func TestVisitedForcedColors(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<a id=v href=x>a</a><b id=ref style="color: VisitedText">b</b>`))
	v := byID(t, doc, "v")
	ctx := onehtml.StyleContext{ForcedColors: true, ApplyForcedColors: true, Lists: &onehtml.ContextLists{Visited: []onehtml.Node{v}, SystemColors: map[string]string{"VisitedText": "#123456"}}}
	st := doc.Style(onehtml.WithStyleContext(ctx))
	if got, want := st.VisitedStyle(v).Get("color"), "rgb(18, 52, 86)"; got != want {
		t.Errorf("forced visited link color %q, want %q", got, want)
	}
	if got := st.ComputedStyle(v).Get("color"); got == "rgb(18, 52, 86)" {
		t.Errorf("the ordinary style of a link shows VisitedText")
	}
}

// The visited links follow an edit, and the restyled styles equal a fresh
// computation.
func TestVisitedRestyle(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(visitedPage))
	v := byID(t, doc, "v")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Visited: []onehtml.Node{v}}}))
	if got := st.VisitedStyle(v).Get("color"); got != "rgb(128, 0, 128)" {
		t.Fatalf("before: %q", got)
	}
	nd, cs, err := doc.Apply(onehtml.SetAttribute(byID(t, doc, "n"), "class", "z"))
	if err != nil {
		t.Fatal(err)
	}
	inc, err := st.Restyle(cs)
	if err != nil {
		t.Fatal(err)
	}
	nv, _ := nd.SelectFirst("#v")
	full := nd.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Visited: []onehtml.Node{nv}}}))
	for _, id := range []string{"v", "s", "u", "n"} {
		n, _ := nd.SelectFirst("#" + id)
		for _, p := range onehtml.VisitedColorProperties {
			if a, b := inc.VisitedStyle(n).Get(p), full.VisitedStyle(n).Get(p); a != b {
				t.Errorf("#%s %s: restyled %q, fresh %q", id, p, a, b)
			}
		}
	}
	if got := inc.VisitedStyle(nv).Get("color"); got != "rgb(128, 0, 128)" {
		t.Errorf("after restyle: %q", got)
	}
}

// A visited link's generated content takes the :visited rules written for its
// pseudo-elements and inherits from the visited style of the link.
func TestVisitedPseudoStyle(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
a:link { color: blue }
a:visited { color: purple }
a:link::before { content: "L" }
a:visited::before { color: green }
a::after { content: "A" }
li { display: list-item }
</style><a id=v href="/v">x</a><a id=u href="/u">y</a><ul><li id=m>z</li></ul>`))
	v, u := byID(t, doc, "v"), byID(t, doc, "u")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Visited: []onehtml.Node{v}}}))
	if got := st.PseudoStyle(v, "before").Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("PseudoStyle before of a visited link: %q, want blue", got)
	}
	if got := st.VisitedPseudoStyle(v, "before").Get("color"); got != "rgb(0, 128, 0)" {
		t.Errorf("VisitedPseudoStyle before: %q, want green", got)
	}
	if got := st.VisitedPseudoStyle(v, "::after").Get("color"); got != "rgb(128, 0, 128)" {
		t.Errorf("VisitedPseudoStyle after inherits the visited link colour: %q, want purple", got)
	}
	if got := st.VisitedPseudoStyle(u, "before").Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("an unvisited link's ::before: %q, want blue", got)
	}
	if st.VisitedPseudoStyle(byID(t, doc, "m"), "before") != nil {
		t.Error("VisitedPseudoStyle of a ::before no rule styles is not nil")
	}
	if st.VisitedPseudoStyle(onehtml.Node{}, "before") != nil {
		t.Error("VisitedPseudoStyle of the zero Node is not nil")
	}
	plain := doc.Style()
	if a, b := plain.VisitedPseudoStyle(v, "before").Get("color"), plain.PseudoStyle(v, "before").Get("color"); a != b {
		t.Errorf("without visited links %q != %q", a, b)
	}
}
