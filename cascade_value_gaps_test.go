package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/css"
)

// CSS Ruby 1 section 4.2: ruby-overhang is auto | none.
func TestRubyOverhangNone(t *testing.T) {
	for _, v := range []string{"auto", "none"} {
		doc, st := styled(t, `<p id=x style="ruby-overhang: `+v+`">`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("ruby-overhang"); got != v {
			t.Errorf("ruby-overhang: %s computes to %q", v, got)
		}
	}
	if css.DeclarationSupported("ruby-overhang", "sideways") {
		t.Error("an unknown keyword should be invalid")
	}
}

// CSS Flexbox 2: flex-wrap takes balance, alone and in flex-flow.
func TestFlexWrapBalance(t *testing.T) {
	doc, st := styled(t, `<div id=x style="flex-wrap: balance"></div><div id=y style="flex-flow: column balance"></div>`, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("flex-wrap"); got != "balance" {
		t.Errorf("flex-wrap: balance computes to %q", got)
	}
	cs := st.ComputedStyle(byID(t, doc, "y"))
	if cs.Get("flex-wrap") != "balance" || cs.Get("flex-direction") != "column" {
		t.Errorf("flex-flow: column balance gives %q and %q", cs.Get("flex-direction"), cs.Get("flex-wrap"))
	}
	if css.DeclarationSupported("flex-wrap", "sideways") {
		t.Error("an unknown keyword should be invalid")
	}
}

// CSS Color 5 section 3: currentcolor inside color-mix() is the element's
// color, which for a link the user has visited is the visited color.
func TestColorMixCurrentcolorVisited(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(`<style>a:link{color:red}a:visited{color:green}
span{background-color: color-mix(in srgb, currentcolor, white 75%)}</style><a id=l href="x"><span id=s>x</span></a>`))
	if err != nil {
		t.Fatal(err)
	}
	link, span := byID(t, doc, "l"), byID(t, doc, "s")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{Visited: []onehtml.Node{link}}}))
	if got := st.ComputedStyle(span).Get("background-color"); got != "color(srgb 1 0.75 0.75)" {
		t.Errorf("unvisited mix = %q", got)
	}
	if got := st.VisitedStyle(span).Get("background-color"); got != "color(srgb 0.75 0.87549 0.75)" {
		t.Errorf("visited mix = %q", got)
	}
}

// The color of an element that mixes currentcolor into its own color is the
// inherited color mixed, and its children inherit the result.
func TestColorMixCurrentcolorInherited(t *testing.T) {
	doc, st := styled(t, `<style>body{color:green} div{color:color-mix(in srgb, currentColor 50%, white)} div>div{color:inherit}</style>
<div id=a><div id=b></div></div>`, onehtml.StyleContext{})
	want := st.ComputedStyle(byID(t, doc, "a")).Get("color")
	if want != "color(srgb 0.5 0.751 0.5)" && want != "color(srgb 0.5 0.75098 0.5)" {
		t.Errorf("mixed color = %q", want)
	}
	if got := st.ComputedStyle(byID(t, doc, "b")).Get("color"); got != want {
		t.Errorf("child color = %q, want %q", got, want)
	}
}

// CSS Images 4 section 2.4: a negative resolution makes image-set() invalid,
// so the declaration is dropped and the earlier one stays.
func TestImageSetNegativeResolution(t *testing.T) {
	for _, c := range []struct {
		v     string
		valid bool
	}{
		{`image-set(url(a.png) 1x, url(b.png) 2x)`, true},
		{`image-set("a.png" 96dpi type("image/png"))`, true},
		{`image-set(url(a.png) type("image/png") 2x)`, true},
		{`image-set(url(a.png) 0x)`, true},
		{`image-set(url(a.png) -1x)`, false},
		{`image-set(url(a.png) 1x, url(b.png) -2dppx)`, false},
		{`image-set(url(a.png) 1x 2x)`, false},
		{`image-set(red)`, false},
		{`image-set()`, false},
		{`image-set(image-set(url(a.png) 1x) 1x)`, false},
		{`-webkit-image-set(url(a.png) -1x)`, false},
	} {
		if got := css.DeclarationSupported("background-image", c.v); got != c.valid {
			t.Errorf("background-image: %s valid = %v, want %v", c.v, got, c.valid)
		}
	}
	doc, st := styled(t, `<div id=x style="background-image: url(g.png); background-image: image-set(url(r.png) -1x)"></div>`, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("background-image"); !strings.Contains(got, "g.png") {
		t.Errorf("background-image = %q, want the earlier valid declaration", got)
	}
}

// CSS Values 5 section 7: sibling-index() and sibling-count() are integers
// counting the element among its parent's element children, evaluated per
// element, inside calc() too, and again when siblings come and go.
func TestSiblingIndexAndCount(t *testing.T) {
	doc, st := styled(t, `<style>b{width:calc(10px * sibling-index()); height:calc(1px * sibling-count()); z-index: sibling-index()}</style>
<div>text<i></i><b id=b1></b> text <b id=b2></b><!-- c --><b id=b3></b></div><b id=lone></b>`, onehtml.StyleContext{})
	for _, c := range []struct{ id, w, h, z string }{
		{"b1", "20px", "4px", "2"}, {"b2", "30px", "4px", "3"}, {"b3", "40px", "4px", "4"}, {"lone", "20px", "2px", "2"},
	} {
		cs := st.ComputedStyle(byID(t, doc, c.id))
		if cs.Get("width") != c.w || cs.Get("height") != c.h || cs.Get("z-index") != c.z {
			t.Errorf("#%s: width %q height %q z-index %q, want %s %s %s", c.id, cs.Get("width"), cs.Get("height"), cs.Get("z-index"), c.w, c.h, c.z)
		}
	}
	// An argument is not part of the grammar: the value is invalid at
	// computed-value time and the property is unset.
	doc2, st2 := styled(t, `<b id=x style="width: 5px; width: calc(1px * sibling-index(1))"></b>`, onehtml.StyleContext{})
	if got := st2.ComputedStyle(byID(t, doc2, "x")).Get("width"); got != "auto" {
		t.Errorf("sibling-index(1) computes to %q, want auto", got)
	}
}

// After a sibling is inserted or removed the restyled counting functions
// equal a fresh computation for every element.
func TestSiblingIndexRestyle(t *testing.T) {
	doc, err := onehtml.Parse(strings.NewReader(`<style>li{width:calc(1px * sibling-index()); height:calc(1px * sibling-count())}</style><ul id=u><li id=a></li><li id=b></li><li id=c></li></ul>`))
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style()
	check := func(d *onehtml.Document, st *onehtml.Styles, what string) {
		fresh := d.Style()
		for n := range d.Root().DescendantElements() {
			for _, p := range []string{"width", "height"} {
				if got, want := st.ComputedStyle(n).Get(p), fresh.ComputedStyle(n).Get(p); got != want {
					t.Errorf("%s: <%s> %s = %q, fresh %q", what, n.Name(), p, got, want)
				}
			}
		}
	}
	for n := range doc.Root().DescendantElements() { // warm every style
		st.ComputedStyle(n).Get("width")
	}
	b, _ := doc.SelectFirst("#b")
	d2, ch, err := doc.Apply(onehtml.InsertHTMLBefore(b, "<li></li><li></li>"))
	if err != nil {
		t.Fatal(err)
	}
	st, err = st.Restyle(ch)
	if err != nil {
		t.Fatal(err)
	}
	check(d2, st, "insert")
	for n := range d2.Root().DescendantElements() {
		st.ComputedStyle(n).Get("width")
	}
	a, _ := d2.SelectFirst("#a")
	d3, ch, err := d2.Apply(onehtml.RemoveNode(a))
	if err != nil {
		t.Fatal(err)
	}
	st, err = st.Restyle(ch)
	if err != nil {
		t.Fatal(err)
	}
	check(d3, st, "remove")
}

// CSS Images 4 section 2.4 and Values 4 section 10.9: a calculated resolution
// is range-checked when computed. A calculation that is not positive keeps
// the declaration and the image becomes none; a positive one computes to dppx.
func TestImageSetCalculatedResolution(t *testing.T) {
	for _, c := range []struct{ decl, want string }{
		{`background-image: url(g.png); background-image: image-set(url(r.png) calc(-1 * 1x))`, "none"},
		{`background-image: url(g.png); background-image: image-set(url(r.png) calc(0dppx * -1))`, "none"},
		{`background-image: url(g.png); background-image: image-set(url(r.png) 0x)`, "none"},
		{`background-image: image-set(url(g.png) calc(0.5x * 2))`, `image-set(url("g.png") 1dppx)`},
		{`background-image: image-set(url(a.png) calc(0.5x * 2), url(b.png) 2x)`, `image-set(url("a.png") 1dppx, url("b.png") 2x)`},
		{`background-image: image-set(url(a.png) calc(1x - 3x)), url(b.png)`, `none, url("b.png")`},
	} {
		doc, st := styled(t, `<div id=x style="`+c.decl+`"></div>`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("background-image"); got != c.want {
			t.Errorf("%s: computed %q, want %q", c.decl, got, c.want)
		}
	}
	if css.DeclarationSupported("background-image", `image-set(url(a.png) calc(2))`) {
		t.Error("a number is not a resolution")
	}
}
