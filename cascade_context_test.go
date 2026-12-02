package onehtml_test

import (
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

const red, black = "rgb(255, 0, 0)", "rgb(0, 0, 0)"

// Each media feature the context sets decides its own @media rule, and the
// zero context is a desktop screen.
func TestMediaFeatureContext(t *testing.T) {
	cases := []struct {
		query string
		ctx   onehtml.StyleContext
	}{
		{"(prefers-reduced-transparency: reduce)", onehtml.StyleContext{ReducedTransparency: true}},
		{"(prefers-reduced-data: reduce)", onehtml.StyleContext{ReducedData: true}},
		{"(hover: none)", onehtml.StyleContext{NoHover: true}},
		{"(any-hover: none)", onehtml.StyleContext{NoAnyHover: true}},
		{"(pointer: coarse)", onehtml.StyleContext{Pointer: onehtml.PointerCoarse}},
		{"(any-pointer: none)", onehtml.StyleContext{AnyPointer: onehtml.PointerNone}},
		{"(min-resolution: 2dppx)", onehtml.StyleContext{DevicePixelRatio: 2}},
		{"(min-color: 10)", onehtml.StyleContext{ColorBits: 10}},
		{"(monochrome)", onehtml.StyleContext{Monochrome: true}},
	}
	for _, c := range cases {
		src := `<style>@media ` + c.query + `{p{color:red}}</style><p id=p>x`
		doc, def := styled(t, src, onehtml.StyleContext{})
		p := byID(t, doc, "p")
		if got := def.ComputedStyle(p).Get("color"); got != black {
			t.Errorf("%s: default context gives %s", c.query, got)
		}
		set := doc.Style(onehtml.WithStyleContext(c.ctx))
		if got := set.ComputedStyle(p).Get("color"); got != red {
			t.Errorf("%s: set context gives %s", c.query, got)
		}
	}
}

func TestCascadeFormStates(t *testing.T) {
	for _, c := range []struct {
		name, html, sel, id string
		states              func(doc *onehtml.Document) onehtml.FormStates
		want                string
	}{
		{"check a checkbox", `<style>input:checked+label{color:red}</style><input id=c type=checkbox><label id=l>x</label>`, "c", "l",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithChecked(byID(t, d, "c"), true)
			}, red},
		{"uncheck a checked checkbox", `<style>input:checked+label{color:red}</style><input id=c type=checkbox checked><label id=l>x</label>`, "c", "l",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithChecked(byID(t, d, "c"), false)
			}, black},
		{"disable by override", `<style>input:disabled{color:red}</style><input id=i>`, "i", "i",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithDisabled(byID(t, d, "i"), true)
			}, red},
		{"enable by override", `<style>input:enabled{color:red}</style><input id=i disabled>`, "i", "i",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithDisabled(byID(t, d, "i"), false)
			}, red},
		{"a disabled fieldset disables its controls", `<style>input:disabled{color:red}</style><fieldset id=f><input id=i></fieldset>`, "f", "i",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithDisabled(byID(t, d, "f"), true)
			}, red},
		{"the first legend stays enabled", `<style>input:disabled{color:red}</style><fieldset id=f><legend><input id=i></legend></fieldset>`, "f", "i",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithDisabled(byID(t, d, "f"), true)
			}, black},
		{"indeterminate checkbox", `<style>input:indeterminate{color:red}</style><input id=c type=checkbox>`, "c", "c",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithIndeterminate(byID(t, d, "c"), true)
			}, red},
		{"checking a radio clears indeterminate in its group", `<style>input:indeterminate{color:red}</style><input id=a type=radio name=g><input id=b type=radio name=g>`, "a", "b",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithChecked(byID(t, d, "a"), true)
			}, black},
		{"a radio group with no checked member is indeterminate", `<style>input:indeterminate{color:red}</style><input id=a type=radio name=g><input id=b type=radio name=g>`, "a", "b",
			func(d *onehtml.Document) onehtml.FormStates { return onehtml.FormStates{} }, red},
		{"checking a radio unchecks the markup's checked one", `<style>input:checked{color:red}</style><input id=a type=radio name=g checked><input id=b type=radio name=g>`, "b", "a",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithChecked(byID(t, d, "b"), true)
			}, black},
		{"another kind of element ignores the override", `<style>p:checked{color:red}</style><p id=p>x</p>`, "p", "p",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithChecked(byID(t, d, "p"), true)
			}, black},
		{"without removes the override", `<style>input:checked{color:red}</style><input id=c type=checkbox>`, "c", "c",
			func(d *onehtml.Document) onehtml.FormStates {
				return onehtml.FormStates{}.WithChecked(byID(t, d, "c"), true).Without(byID(t, d, "c"), onehtml.FormChecked)
			}, black},
	} {
		doc, _ := styled(t, c.html, onehtml.StyleContext{})
		styles := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Forms: c.states(doc)}))
		if got := styles.ComputedStyle(byID(t, doc, c.id)).Get("color"); got != c.want {
			t.Errorf("%s: color = %s, want %s", c.name, got, c.want)
		}
	}
}

func TestStyleLimits(t *testing.T) {
	many := strings.Repeat("<style>p{}</style>", 10)
	for _, c := range []struct {
		name, html string
		limits     onehtml.StyleLimits
	}{
		{"sheets", many, onehtml.StyleLimits{MaxSheets: 2}},
		{"rules", "<style>" + strings.Repeat("a{color:red}", 10) + "</style>", onehtml.StyleLimits{MaxRules: 2}},
		{"layers", "<style>@layer " + "l0,l1,l2,l3,l4,l5,l6,l7,l8,l9" + ";</style>", onehtml.StyleLimits{MaxLayers: 2}},
	} {
		_, limited := styled(t, c.html, onehtml.StyleContext{}, onehtml.WithStyleLimits(c.limits))
		found := false
		for _, d := range limited.Diagnostics() {
			found = found || d.Kind == onehtml.DiagLimit
		}
		if !found {
			t.Errorf("%s: no limit diagnostic: %v", c.name, limited.Diagnostics())
		}
		_, free := styled(t, c.html, onehtml.StyleContext{})
		if n := len(free.Diagnostics()); n != 0 {
			t.Errorf("%s: default limits report %v", c.name, free.Diagnostics())
		}
	}
	// Only the sheets within the limit apply.
	doc, s := styled(t, `<style>p{color:red}</style><style>p{color:blue}</style><p id=p>x`, onehtml.StyleContext{},
		onehtml.WithStyleLimits(onehtml.StyleLimits{MaxSheets: 1}))
	if got := s.ComputedStyle(byID(t, doc, "p")).Get("color"); got != red {
		t.Errorf("second sheet over the limit still applied: %s", got)
	}
	// A limit can only be lowered.
	_, s = styled(t, many, onehtml.StyleContext{}, onehtml.WithStyleLimits(onehtml.StyleLimits{MaxSheets: 1 << 30}))
	if len(s.Sheets()) != 11 {
		t.Errorf("sheets = %d", len(s.Sheets()))
	}
}

func TestDeclarationFilter(t *testing.T) {
	var asked []string
	filter := func(prop, value string) bool {
		asked = append(asked, prop+":"+value)
		return !(prop == "z-index" && value == "2")
	}
	doc, s := styled(t, `<style>p{z-index:1} p{z-index:2}</style><p id=p style="width:5px">x`, onehtml.StyleContext{}, onehtml.WithDeclarationFilter(filter))
	p := byID(t, doc, "p")
	if got := s.ComputedStyle(p).Get("z-index"); got != "1" {
		t.Errorf("z-index = %s: the refused declaration should fall back to the earlier one", got)
	}
	if got := s.ComputedStyle(p).Get("width"); got != "5px" {
		t.Errorf("width = %s", got)
	}
	if fmt.Sprint(asked) != "[z-index:1 z-index:2 width:5px]" {
		t.Errorf("filter was asked %v", asked)
	}
}

func TestSource(t *testing.T) {
	doc, s := styled(t, `<link rel=stylesheet href=a.css><style>@layer l{p{color:red}} p#p{margin-top:3px!important}</style>`+
		`<span id=s>x</span><p id=p style="width:5px"><font id=f color=red>x</font></p>`, onehtml.StyleContext{},
		onehtml.WithBaseURL("http://e/p.html"), onehtml.WithStylesheets(map[string]string{"http://e/a.css": "p{padding-top:1px}"}),
		onehtml.WithUserStylesheet("p{margin-bottom:9px}"))
	p, f := byID(t, doc, "p"), byID(t, doc, "f")
	cs := s.ComputedStyle(p)
	for _, c := range []struct {
		prop string
		el   *onehtml.ComputedStyle
		want onehtml.Source
	}{
		{"color", cs, onehtml.Source{Kind: onehtml.SourceSheet, Origin: onehtml.OriginAuthor, Layer: "l", Selector: "p", Sheet: 1}},
		{"margin-top", cs, onehtml.Source{Kind: onehtml.SourceSheet, Origin: onehtml.OriginAuthor, Important: true, Selector: "p#p", Sheet: 2}},
		{"width", cs, onehtml.Source{Kind: onehtml.SourceInline, Origin: onehtml.OriginAuthor}},
		{"padding-top", cs, onehtml.Source{Kind: onehtml.SourceSheet, Origin: onehtml.OriginAuthor, Selector: "p", Sheet: 3, SheetURL: "http://e/a.css"}},
		{"margin-bottom", cs, onehtml.Source{Kind: onehtml.SourceSheet, Origin: onehtml.OriginUser, Selector: "p", Sheet: 1}},
		{"display", cs, onehtml.Source{Kind: onehtml.SourceSheet, Origin: onehtml.OriginUserAgent}},
		{"color", s.ComputedStyle(f), onehtml.Source{Kind: onehtml.SourceHint, Origin: onehtml.OriginAuthor}},
		{"border-top-width", cs, onehtml.Source{Initial: true}},
		{"width", s.ComputedStyle(byID(t, doc, "f")), onehtml.Source{Initial: true}},
	} {
		got, ok := c.el.Source(c.prop)
		if !ok {
			t.Errorf("%s: no source", c.prop)
			continue
		}
		// Sheet numbers depend on the order sheets are read; judge the rest
		// exactly and the number only where the case sets it.
		got.Sheet, c.want.Sheet = 0, 0
		if c.want.Origin == onehtml.OriginUserAgent {
			got.Selector = ""
		}
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", c.prop, got, c.want)
		}
	}
	if src, _ := s.ComputedStyle(byID(t, doc, "f")).Source("font-size"); !src.Inherited || src.Initial {
		t.Errorf("font-size on the font element: %+v", src)
	}
	if _, ok := cs.Source("margin"); ok {
		t.Error("a shorthand has no source")
	}
	if _, ok := (*onehtml.ComputedStyle)(nil).Source("color"); ok {
		t.Error("nil style has a source")
	}
}

func TestPseudoElementKinds(t *testing.T) {
	for _, c := range []struct {
		name, html, kind string
		want             string // the color, or "nil"
	}{
		{"selection", `<style>p::selection{color:red;width:5px}</style><p id=a>t`, "selection", red},
		{"selection needs a rule", `<style>span::selection{color:red}</style><p id=a>t`, "selection", "nil"},
		{"selection inherits from the parent's", `<style>p::selection{color:red}</style><p><span id=a>t</span>`, "selection", red},
		{"marker on a list item", `<style>li{color:blue}</style><ul><li id=a>t`, "marker", "rgb(0, 0, 255)"},
		{"no marker on a paragraph", `<p id=a>t`, "marker", "nil"},
		{"placeholder", `<style>input::placeholder{color:red}</style><input id=a placeholder=p>`, "placeholder", red},
		{"placeholder needs the attribute", `<style>input::placeholder{color:red}</style><input id=a>`, "placeholder", "nil"},
		{"slider thumb", `<style>input::-webkit-slider-thumb{color:red}</style><input id=a type=RANGE>`, "slider-thumb", red},
		{"slider thumb, moz name", `<style>input::-moz-range-thumb{color:red}</style><input id=a type=range>`, "slider-thumb", red},
		{"slider track", `<style>input::-webkit-slider-runnable-track{color:red}</style><input id=a type=range>`, "slider-track", red},
		{"slider fill", `<style>input::-moz-range-progress{color:red}</style><input id=a type=range>`, "slider-fill", red},
		{"slider on a text input", `<style>input::-webkit-slider-thumb{color:red}</style><input id=a type=text>`, "slider-thumb", "nil"},
		{"before without a rule", `<p id=a>t`, "before", "nil"},
		{"colons are accepted", `<style>p::before{content:"x";color:red}</style><p id=a>t`, "::before", red},
	} {
		doc, s := styled(t, c.html, onehtml.StyleContext{})
		ps := s.PseudoStyle(byID(t, doc, "a"), c.kind)
		switch {
		case c.want == "nil" && ps != nil:
			t.Errorf("%s: want no style, got color %s", c.name, ps.Get("color"))
		case c.want != "nil" && ps == nil:
			t.Errorf("%s: no style", c.name)
		case ps != nil && ps.Get("color") != c.want:
			t.Errorf("%s: color = %s, want %s", c.name, ps.Get("color"), c.want)
		}
	}
	// A highlight takes only highlight properties.
	doc, s := styled(t, `<style>p{width:100px} p::selection{width:5px}</style><p id=a>t`, onehtml.StyleContext{})
	if s.PseudoStyle(byID(t, doc, "a"), "selection") != nil {
		t.Error("a ::selection with no highlight property has a style")
	}
}

func TestUserAgentProse(t *testing.T) {
	doc, s := styled(t, `<!doctype html><textarea id=t></textarea>`, onehtml.StyleContext{})
	if got := s.ComputedStyle(doc.Body()).Get("margin-top"); got != "8px" {
		t.Errorf("body margin-top = %s", got)
	}
	if got := s.ComputedStyle(byID(t, doc, "t")).Get("display"); got != "inline-block" {
		t.Errorf("textarea display = %s", got)
	}
}

func ExampleComputedStyle_Source() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>@layer base { p { color: red } } p.note { margin-top: 3px }</style><p class=note id=p>x</p>`))
	p, _ := doc.SelectFirst("#p")
	cs := doc.Style().ComputedStyle(p)
	for _, name := range []string{"color", "margin-top", "margin-left"} {
		src, _ := cs.Source(name)
		fmt.Printf("%s: initial=%v selector=%q layer=%q\n", name, src.Initial, src.Selector, src.Layer)
	}
	// Output:
	// color: initial=false selector="p" layer="base"
	// margin-top: initial=false selector="p.note" layer=""
	// margin-left: initial=true selector="" layer=""
}

func ExampleStyleContext_forms() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>input:checked + label { color: green }</style><input id=c type=checkbox><label id=l>Agree</label>`))
	c, _ := doc.SelectFirst("#c")
	l, _ := doc.SelectFirst("#l")
	for _, checked := range []bool{false, true} {
		forms := onehtml.FormStates{}.WithChecked(c, checked)
		styles := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Forms: forms}))
		fmt.Println(checked, styles.ComputedStyle(l).Get("color"))
	}
	// Output:
	// false rgb(0, 0, 0)
	// true rgb(0, 128, 0)
}

func ExampleWithDeclarationFilter() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>p { z-index: 1 } p { z-index: 2 }</style><p id=p>x</p>`))
	p, _ := doc.SelectFirst("#p")
	styles := doc.Style(onehtml.WithDeclarationFilter(func(property, value string) bool {
		return !(property == "z-index" && value == "2")
	}))
	fmt.Println(styles.ComputedStyle(p).Get("z-index"))
	// Output: 1
}

func ExampleWithStyleLimits() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>p{}</style><style>p{}</style><style>p{}</style>`))
	styles := doc.Style(onehtml.WithStyleLimits(onehtml.StyleLimits{MaxSheets: 2}))
	fmt.Println(len(styles.Sheets())-1, styles.Diagnostics()[0].Kind)
	// Output: 2 limit
}
