package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// A highlight pseudo-element takes the longhands it lists even when they are
// written through a shorthand: background sets background-color there
// (CSS Pseudo-Elements 4, section 3.2).
func TestSelectionTakesShorthands(t *testing.T) {
	doc, st := styled(t, `<style>
p::selection{background:rgb(1,2,3) url(x.png) no-repeat;text-decoration:underline;margin:9px}
q::selection{background:var(--b)} :root{--b:rgb(4,5,6)}
b::target-text{background:rgb(7,8,9);color:rgb(10,11,12)}
b::spelling-error{background:rgb(1,1,1)}
</style><p id=p>a</p><q id=q>b</q><b id=b>c</b>`, onehtml.StyleContext{})
	sel := st.PseudoStyle(byID(t, doc, "p"), "selection")
	if sel == nil {
		t.Fatal("no ::selection style")
	}
	if got := sel.Get("background-color"); got != "rgb(1, 2, 3)" {
		t.Errorf("background-color = %q", got)
	}
	if got := sel.Get("background-image"); got != "none" {
		t.Errorf("background-image = %q, want none: ::selection takes no images", got)
	}
	if got := sel.Get("text-decoration-line"); got != "underline" {
		t.Errorf("text-decoration-line = %q", got)
	}
	if got := sel.Get("margin-top"); got != "0px" {
		t.Errorf("margin-top = %q: margin is not a highlight property", got)
	}
	if got := st.PseudoStyle(byID(t, doc, "q"), "selection").Get("background-color"); got != "rgb(4, 5, 6)" {
		t.Errorf("background with var(): %q", got)
	}
	tt := st.PseudoStyle(byID(t, doc, "b"), "target-text")
	if tt == nil || tt.Get("background-color") != "rgb(7, 8, 9)" || tt.Get("color") != "rgb(10, 11, 12)" {
		t.Errorf("::target-text = %v", tt)
	}
	se := st.PseudoStyle(byID(t, doc, "b"), "spelling-error")
	if se == nil || se.Get("background-color") != "rgb(1, 1, 1)" {
		t.Errorf("::spelling-error = %v", se)
	}
	if got := st.PseudoStyle(byID(t, doc, "b"), "grammar-error"); got != nil {
		t.Error("::grammar-error has a style without a rule")
	}
}

// The starting style of a pseudo-element applies the @starting-style rules for
// it, and only for it (CSS Transitions 2, section 3.3).
func TestStartingPseudoStyle(t *testing.T) {
	doc, st := styled(t, `<style>
div::before{content:"x";opacity:1}
@starting-style{div::before{opacity:0}}
div::after{content:"y"}
@starting-style{div:hover::after{opacity:.5} }
</style><div id=d></div>`, onehtml.StyleContext{})
	d := byID(t, doc, "d")
	if got := st.PseudoStyle(d, "before").Get("opacity"); got != "1" {
		t.Errorf("PseudoStyle opacity = %q", got)
	}
	s := st.StartingPseudoStyle(d, "before")
	if s == nil || s.Get("opacity") != "0" || s.Get("content") != `"x"` {
		t.Errorf("StartingPseudoStyle before = opacity %q", s.Get("opacity"))
	}
	if a := st.StartingPseudoStyle(d, "::after"); a == nil || a.Get("opacity") != "1" {
		t.Error("::after without a starting rule must equal its style")
	}
	if got := st.PseudoStyle(d, "before").Get("opacity"); got != "1" {
		t.Errorf("starting rules leaked into PseudoStyle: %q", got)
	}
	if got := st.ComputedStyle(d).Get("opacity"); got != "1" {
		t.Errorf("element opacity = %q", got)
	}
	if st.StartingPseudoStyle(d, "selection") != nil || st.StartingPseudoStyle(d, "marker") != nil {
		t.Error("selection or an unstyled marker of a div has a starting style")
	}
}

const formValuePage = `<style>
input:placeholder-shown{color:rgb(1,0,0)}
input:valid{background-color:rgb(0,1,0)} input:invalid{background-color:rgb(0,2,0)}
input:in-range{border-top-color:rgb(0,0,1)} input:out-of-range{border-top-color:rgb(0,0,2)}
input:user-valid{outline-color:rgb(5,0,0)} input:user-invalid{outline-color:rgb(6,0,0)}
</style>
<input id=t placeholder=hi required><input id=n type=number min=1 max=5 value=3>
<textarea id=a placeholder=p></textarea>`

func formValueStyle(t *testing.T, f func(d *onehtml.Document) onehtml.FormStates) (*onehtml.Document, *onehtml.Styles) {
	t.Helper()
	doc, _ := onehtml.ParseBytes([]byte(formValuePage))
	var fs onehtml.FormStates
	if f != nil {
		fs = f(doc)
	}
	return doc, doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Forms: fs}))
}

// The caller owns the live value: typed text, validity and range follow what
// it supplies, not the markup.
func TestFormValueStates(t *testing.T) {
	get := func(f func(d *onehtml.Document) onehtml.FormStates, id, prop string) string {
		doc, st := formValueStyle(t, f)
		return st.ComputedStyle(byID(t, doc, id)).Get(prop)
	}
	rgb := func(s string) string { return "rgb(" + s + ")" }
	if got := get(nil, "t", "color"); got != rgb("1, 0, 0") {
		t.Errorf("markup placeholder-shown color = %q", got)
	}
	typed := func(d *onehtml.Document) onehtml.FormStates {
		return onehtml.FormStates{}.WithPlaceholderShown(byID(t, d, "t"), false).
			WithPlaceholderShown(byID(t, d, "a"), false)
	}
	if got := get(typed, "t", "color"); got == rgb("1, 0, 0") {
		t.Errorf("typed input still shows its placeholder: %q", got)
	}
	doc, _ := formValueStyle(t, typed)
	if got, _ := doc.Select("textarea:placeholder-shown", onehtml.WithFormStates(typed(doc))); len(got) != 0 {
		t.Error("typed textarea matched :placeholder-shown")
	}
	// Validity: the required input is invalid by markup; the caller says it holds a value.
	if got := get(nil, "t", "background-color"); got != rgb("0, 2, 0") {
		t.Errorf("markup validity = %q", got)
	}
	valid := func(d *onehtml.Document) onehtml.FormStates {
		return onehtml.FormStates{}.WithValid(byID(t, d, "t"), true).WithValid(byID(t, d, "n"), false)
	}
	if got := get(valid, "t", "background-color"); got != rgb("0, 1, 0") {
		t.Errorf("supplied valid = %q", got)
	}
	if got := get(valid, "n", "background-color"); got != rgb("0, 2, 0") {
		t.Errorf("supplied invalid = %q", got)
	}
	// Range.
	if got := get(nil, "n", "border-top-color"); got != rgb("0, 0, 1") {
		t.Errorf("markup range = %q", got)
	}
	out := func(d *onehtml.Document) onehtml.FormStates {
		return onehtml.FormStates{}.WithInRange(byID(t, d, "n"), false)
	}
	if got := get(out, "n", "border-top-color"); got != rgb("0, 0, 2") {
		t.Errorf("supplied out of range = %q", got)
	}
	// User validity needs the caller's say-so and agrees with the validity.
	if got := get(nil, "t", "outline-color"); got == rgb("5, 0, 0") || got == rgb("6, 0, 0") {
		t.Errorf("user state without interaction: %q", got)
	}
	user := func(d *onehtml.Document) onehtml.FormStates {
		return onehtml.FormStates{}.WithUserValid(byID(t, d, "t"), true).WithUserInvalid(byID(t, d, "t"), true)
	}
	if got := get(user, "t", "outline-color"); got != rgb("6, 0, 0") {
		t.Errorf("user-invalid (markup invalid) = %q", got)
	}
	user2 := func(d *onehtml.Document) onehtml.FormStates {
		return user(d).WithValid(byID(t, d, "t"), true)
	}
	if got := get(user2, "t", "outline-color"); got != rgb("5, 0, 0") {
		t.Errorf("user-valid = %q", got)
	}
}

// Overrides follow the elements across a restyle of an edited document.
func TestFormValueStatesRestyle(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(formValuePage))
	tn := byID(t, doc, "t")
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Forms: onehtml.FormStates{}.WithValid(tn, true)}))
	_ = st.ComputedStyle(tn)
	nd, cs, err := doc.Apply(onehtml.SetAttribute(byID(t, doc, "n"), "value", "4"))
	if err != nil {
		t.Fatal(err)
	}
	rs, err := st.Restyle(cs)
	if err != nil {
		t.Fatal(err)
	}
	if got := rs.ComputedStyle(byID(t, nd, "t")).Get("background-color"); got != "rgb(0, 1, 0)" {
		t.Errorf("after restyle: %q", got)
	}
}
