package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestLightDarkImages: CSS Color 5, light-dark(): the draft extends it to
// <image>; the used colour scheme picks the first (light) or second (dark).
func TestLightDarkImages(t *testing.T) {
	dark := onehtml.StyleContext{DarkScheme: true}
	light := onehtml.StyleContext{}
	for _, c := range []struct {
		name, css, prop, want string
		ctx                   onehtml.StyleContext
	}{
		{"light", `background-image: light-dark(url(a), url(b))`, "background-image", `url("a")`, light},
		{"dark", `background-image: light-dark(url(a), url(b))`, "background-image", `url("b")`, dark},
		{"none in dark", `background-image: light-dark(url(a), none)`, "background-image", `none`, dark},
		{"in a list", `background-image: url(z), light-dark(url(a), url(b))`, "background-image", `url("z"), url("b")`, dark},
		{"shorthand", `background: light-dark(url(a), url(b)) no-repeat`, "background-image", `url("b")`, dark},
		{"mask", `mask-image: light-dark(url(a), url(b))`, "mask-image", `url("b")`, dark},
		{"list-style", `list-style-image: light-dark(url(a), url(b))`, "list-style-image", `url("b")`, dark},
		{"nested", `background-image: light-dark(url(a), light-dark(url(b), url(c)))`, "background-image", `url("c")`, dark},
		{"colour pair is no image", `background-image: light-dark(red, blue)`, "background-image", `none`, dark},
		{"colour pair still a colour", `background: light-dark(red, blue)`, "background-color", `rgb(0, 0, 255)`, dark},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, `<div id=x style="color-scheme: light dark; `+c.css+`">`, c.ctx)
			if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

// TestContainerQueryUnitsInConditions: Containment 3 "Container Relative
// Lengths" and Conditional 5 "Container Queries": a container query unit in a
// condition measures the nearest container above the queried one, not the
// queried container itself, and the small viewport when there is none.
func TestContainerQueryUnitsInConditions(t *testing.T) {
	sz := onehtml.StyleContext{Containers: sizes(map[string][2]float64{"o": {1000, 500}, "i": {200, 100}})}
	const base = `<style>.c{container-type:inline-size}</style>`
	for _, c := range []struct {
		name, css string
		want      string
	}{
		{"30cqw of the outer 1000 is 300: fails for 200", `@container (min-width: 30cqw)`, "0px"},
		{"15cqw is 150: holds for 200", `@container (min-width: 15cqw)`, "1px"},
		{"in calc", `@container (min-width: calc(10cqw + 50px))`, "1px"},
		{"range syntax", `@container (100px < width < 30cqi)`, "1px"},
		{"cqmax", `@container (min-width: 25cqmax)`, "0px"},
		{"em still the container's", `@container (min-width: 10em)`, "1px"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, base+`<style>`+c.css+`{.q{text-indent:1px}}</style><div class=c id=o><div class=c id=i><p class=q id=x>`, sz)
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("text-indent"); got != c.want {
				t.Errorf("text-indent = %q, want %q", got, c.want)
			}
		})
	}
	// With no container above the queried one the small viewport (1280 x 720
	// by default) stands in: 10cqw = 128px, so min-width: 10cqw fails for 100.
	t.Run("no outer container: small viewport", func(t *testing.T) {
		one := onehtml.StyleContext{Containers: sizes(map[string][2]float64{"i": {100, 100}})}
		doc, st := styled(t, base+`<style>@container (min-width: 10cqw){.q{text-indent:1px}}</style><div class=c id=i><p class=q id=x>`, one)
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("text-indent"); got != "0px" {
			t.Errorf("text-indent = %q, want 0px", got)
		}
		doc, st = styled(t, base+`<style>@container (min-width: 5cqw){.q{text-indent:1px}}</style><div class=c id=i><p class=q id=x>`, one)
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("text-indent"); got != "1px" {
			t.Errorf("5cqw: text-indent = %q, want 1px", got)
		}
	})
}

// TestScrollButtonPseudo: CSS Overflow 5, "Scroll Buttons": the four
// ::scroll-button() pseudo-elements are selected by '*' or a
// <scroll-button-direction>.
func TestScrollButtonPseudo(t *testing.T) {
	const sheet = `<style>
.s::scroll-button(*){color:red; content:"x"}
.s::scroll-button(block-end){color:blue}
.s::scroll-button(left){width:5px}
.t::scroll-button(prev){color:green}
</style>`
	for _, c := range []struct {
		name, html, id, dir, prop, want string
	}{
		{"star", sheet + `<div class=s id=x>`, "x", "scroll-button(inline-end)", "color", "rgb(255, 0, 0)"},
		{"direction beats star by order", sheet + `<div class=s id=x>`, "x", "scroll-button(block-end)", "color", "rgb(0, 0, 255)"},
		{"physical name reaches the logical rule", sheet + `<div class=s id=x>`, "x", "scroll-button(down)", "color", "rgb(0, 0, 255)"},
		{"logical name reaches the physical rule (ltr)", sheet + `<div class=s id=x>`, "x", "scroll-button(inline-start)", "width", "5px"},
		{"rtl flips inline", sheet + `<div class=s id=x style="direction:rtl">`, "x", "scroll-button(inline-end)", "width", "5px"},
		{"vertical writing mode", sheet + `<div class=s id=x style="writing-mode:vertical-rl">`, "x", "scroll-button(left)", "color", "rgb(0, 0, 255)"},
		{"content is kept", sheet + `<div class=s id=x>`, "x", "scroll-button(up)", "content", `"x"`},
		{"prev only by its keyword", sheet + `<div class=t id=x>`, "x", "scroll-button(prev)", "color", "rgb(0, 128, 0)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, onehtml.StyleContext{})
			cs := st.PseudoStyle(byID(t, doc, c.id), c.dir)
			if cs == nil {
				t.Fatalf("no style for %s", c.dir)
			}
			if got := cs.Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
	doc, st := styled(t, sheet+`<div class=t id=x>`, onehtml.StyleContext{})
	if st.PseudoStyle(byID(t, doc, "x"), "scroll-button(up)") != nil {
		t.Error("rules for prev must not style up")
	}
	if st.PseudoStyle(byID(t, doc, "x"), "scroll-button(sideways)") != nil {
		t.Error("unknown direction has a style")
	}
	if _, err := onehtml.CompileSelector("div::scroll-button(sideways)"); err == nil {
		t.Error("::scroll-button(sideways) parsed")
	}
	for _, ok := range []string{"div::scroll-button(*)", "div::scroll-button(Block-Start)", "::scroll-button(next)"} {
		if _, err := onehtml.CompileSelector(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
}

// TestCalcMixedDimensions: Values 4 §10.9, "Type Checking": a product or
// quotient of different dimensions has a type of its own, which a division can
// bring back to a length.
func TestCalcMixedDimensions(t *testing.T) {
	for _, c := range []struct{ decl, prop, want string }{
		{"width: calc(1px * atan2(1, 1) / 1rad)", "width", "0.785398px"},
		{"width: calc(2px * 3deg / 1deg)", "width", "6px"},
		{"width: calc((1px * 1rad) / 1rad + 4px)", "width", "5px"},
		{"width: calc(10px / 2px * 3px)", "width", "15px"},
		{"width: calc(6px * 1s / 2s)", "width", "3px"},
		{"width: calc(1px * 1deg)", "width", "0px"},
		{"width: calc(1px * 1deg + 1px)", "width", "0px"},
		{"width: calc(1px * 1s / 1deg + 1px)", "width", "0px"},
	} {
		t.Run(c.decl, func(t *testing.T) {
			doc, st := styled(t, `<div id=x style="width: 0px; `+c.decl+`">`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.decl, got, c.want)
			}
		})
	}
}

// TestGridLanesShorthand: CSS Grid 3 drafts, the grid-lanes shorthand as the
// WPT grid-lanes-shorthand tests pin it down: area string, track list and
// orientation in any order; the track list goes to the orientation's axis.
func TestGridLanesShorthand(t *testing.T) {
	type want struct{ cols, rows, areas, dir, short string }
	for _, c := range []struct {
		in string
		w  want
	}{
		{`none`, want{"none", "none", "none", "column", "column"}},
		{`10px`, want{"10px", "none", "none", "column", "10px column"}},
		{`"b a" 20% 40% column`, want{"20% 40%", "none", `"b a"`, "column", `"b a" 20% 40% column`}},
		{`"b b a" 1fr 2fr 3fr row`, want{"none", "1fr 2fr 3fr", `"b" "b" "a"`, "row", `"b b a" 1fr 2fr 3fr row`}},
		{`repeat(2, auto) row track-reverse fill-reverse`, want{"none", "repeat(2, auto)", "none", "row fill-reverse track-reverse", "repeat(2, auto) row fill-reverse track-reverse"}},
		{`"b a" 20% 40% normal`, want{"20% 40%", "none", `"b a"`, "normal", `"b a" 20% 40% normal`}},
		{`row fill-reverse 20% 40% "b a"`, want{"none", "20% 40%", `"b" "a"`, "row fill-reverse", `"b a" 20% 40% row fill-reverse`}},
		{`column track-reverse repeat(5, auto)`, want{"repeat(5, auto)", "none", "none", "column track-reverse", "repeat(5, auto) column track-reverse"}},
		{`"a b c" row track-reverse 1fr 2fr 3fr`, want{"none", "1fr 2fr 3fr", `"a" "b" "c"`, "row track-reverse", `"a b c" 1fr 2fr 3fr row track-reverse`}},
		{`minmax(calc(30% + 5px), 200px)`, want{"minmax(calc(30% + 5px), 200px)", "none", "none", "column", "minmax(calc(30% + 5px), 200px) column"}},
		{`column "a b" [line1] 1fr [line2] 2fr`, want{"[line1] 1fr [line2] 2fr", "none", `"a b"`, "column", `"a b" [line1] 1fr [line2] 2fr column`}},
		{`fit-content(200px) "area" column`, want{"fit-content(200px)", "none", `"area"`, "column", `"area" fit-content(200px) column`}},
		{`row repeat(auto-fill, 100px)`, want{"none", "repeat(auto-fill, 100px)", "none", "row", "repeat(auto-fill, 100px) row"}},
	} {
		t.Run(c.in, func(t *testing.T) {
			doc, st := styled(t, `<div id=x style='grid-lanes: `+c.in+`'>`, onehtml.StyleContext{})
			cs := st.ComputedStyle(byID(t, doc, "x"))
			got := want{cs.Get("grid-template-columns"), cs.Get("grid-template-rows"), cs.Get("grid-template-areas"), cs.Get("grid-lanes-direction"), cs.Get("grid-lanes")}
			if got != c.w {
				t.Errorf("got  %+v\nwant %+v", got, c.w)
			}
		})
	}
	for _, in := range []string{
		`"a a" 1fr row normal extra`, `"a a a" "b b b" 1fr 1fr 1fr column normal`, `row normal "a a" 1fr`,
		`"a a" 1fr invalid normal`, `10px reverse invalid`, `fit-content(-10px)`, `[] normal`,
		`[one] 10px [two] [three]`, `[auto] 1px`, `20% 40% column, reverse`, `none auto column-reverse reverse`,
		`"a a" 1fr row normal fill-reverse`, `"a a" 1fr normal track-reverse`, `repeat(auto-fill, 10px) row-reverse`,
		`100px 100px column-reverse`, `10px 20px "a a" "b b" row`, `"a" "b" track-reverse fill-reverse row`,
	} {
		t.Run("invalid "+in, func(t *testing.T) {
			doc, st := styled(t, `<div id=x style='grid-template-columns: 7px; grid-lanes: `+in+`'>`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("grid-template-columns"); got != "7px" {
				t.Errorf("an invalid grid-lanes took effect: columns = %q", got)
			}
		})
	}
	// A later longhand overrides what the shorthand set.
	doc, st := styled(t, `<div id=x style='grid-lanes: normal 100px; grid-template-rows: 200px'>`, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("grid-lanes"); got != "100px normal" {
		t.Errorf("rows ignored for normal: %q", got)
	}
}

// TestXMLAttributeCase: CSS Values 5, attr(): in an XML document (XHTML)
// attribute names are case-sensitive, so attr(data-W px) does not read
// data-w. WithXML tells the HTML-algorithm parser the input is such a document.
func TestXMLAttributeCase(t *testing.T) {
	const page = `<style>#x{width: attr(data-W px, 1px)} [data-w]{height:2px} [data-W]{margin-top:3px}</style><div id=x data-w="10">`
	for _, c := range []struct {
		name string
		opts []onehtml.ParseOption
		w    [4]string // width, height, margin-top, data-w present
	}{
		{"html: names fold", nil, [4]string{"10px", "2px", "3px", "true"}},
		{"xml: exact", []onehtml.ParseOption{onehtml.WithXML(true)}, [4]string{"1px", "2px", "0px", "true"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, err := onehtml.Parse(strings.NewReader(page), c.opts...)
			if err != nil {
				t.Fatal(err)
			}
			st := doc.Style()
			x := doc.ElementByID("x")
			cs := st.ComputedStyle(x)
			if cs.Get("width") != c.w[0] || cs.Get("height") != c.w[1] || cs.Get("margin-top") != c.w[2] {
				t.Errorf("width, height, margin-top = %q, %q, %q; want %q, %q, %q", cs.Get("width"), cs.Get("height"), cs.Get("margin-top"), c.w[0], c.w[1], c.w[2])
			}
			if doc.XML() != (c.opts != nil) {
				t.Errorf("XML() = %v", doc.XML())
			}
		})
	}
	// Exact lookup and case kept: only in the XML document does data-W differ
	// from data-w, and in the HTML one the duplicate is dropped.
	xdoc, _ := onehtml.Parse(strings.NewReader(`<div id=x data-W="1" data-w="2"></div>`), onehtml.WithXML(true))
	x := xdoc.ElementByID("x")
	if v, _ := x.Get("data-W"); v != "1" {
		t.Errorf("xml data-W = %q", v)
	}
	if v, _ := x.Get("data-w"); v != "2" {
		t.Errorf("xml data-w = %q", v)
	}
	if x.AttrCount() != 3 {
		t.Errorf("xml attributes = %d, want 3", x.AttrCount())
	}
	hdoc, _ := onehtml.Parse(strings.NewReader(`<div id=x data-W="1" data-w="2"></div>`))
	h := hdoc.ElementByID("x")
	if v, _ := h.Get("DATA-W"); v != "1" || h.AttrCount() != 2 {
		t.Errorf("html DATA-W = %q, attributes %d", v, h.AttrCount())
	}
}

// TestColumnCountValidity: Multi-column 1 §3.2: a column-count that is not a
// positive integer (or auto) is invalid and the earlier declaration stays.
func TestColumnCountValidity(t *testing.T) {
	for _, c := range []struct{ decl, want string }{
		{"column-count: 4; column-count: -1", "4"},
		{"column-count: 4; column-count: 0", "4"},
		{"column-count: 4; column-count: 2.1", "4"},
		{"column-count: 4; column-count: 1.0", "4"},
		{"column-count: 4; columns: 8 normal", "4"},
		{"column-count: 4; column-count: 3", "3"},
		{"column-count: 4; column-count: auto", "auto"},
	} {
		t.Run(c.decl, func(t *testing.T) {
			doc, st := styled(t, `<div id=x style="`+c.decl+`">`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("column-count"); got != c.want {
				t.Errorf("column-count = %q, want %q", got, c.want)
			}
		})
	}
}

// TestColumnsColumnHeight: Multi-column 2, columns:
// [ <'column-width'> || <'column-count'> ] [ / <'column-height'> ]?
func TestColumnsColumnHeight(t *testing.T) {
	for _, c := range []struct{ decl, width, count, height string }{
		{"columns: 2 / 0", "auto", "2", "0px"},
		{"columns: 2 / 30px", "auto", "2", "30px"},
		{"columns: 10px 3 / auto", "10px", "3", "auto"},
		{"columns: 12em / 5px", "192px", "auto", "5px"},
		{"columns: 2", "auto", "2", "auto"},
		{"column-height: 9px; columns: 2", "auto", "2", "auto"},
		{"columns: 2 / -1px; column-height: 7px", "auto", "auto", "7px"},
		{"columns: 2 /", "auto", "auto", "auto"},
		{"columns: / 5px", "auto", "auto", "auto"},
		{"columns: 2 / 5px 6px", "auto", "auto", "auto"},
	} {
		t.Run(c.decl, func(t *testing.T) {
			doc, st := styled(t, `<div id=x style="`+c.decl+`">`, onehtml.StyleContext{})
			cs := st.ComputedStyle(byID(t, doc, "x"))
			if g := [3]string{cs.Get("column-width"), cs.Get("column-count"), cs.Get("column-height")}; g != [3]string{c.width, c.count, c.height} {
				t.Errorf("width, count, height = %q, want %q", g, [3]string{c.width, c.count, c.height})
			}
		})
	}
}
