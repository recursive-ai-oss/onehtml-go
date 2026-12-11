package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// Shorthands whose longhands a highlight pseudo-element takes expand there,
// whichever highlight it is and wherever the rule is written (CSS
// Pseudo-Elements 4, section 3.2).
func TestHighlightPseudosExpandShorthands(t *testing.T) {
	doc, st := styled(t, `<style>
input::selection{background:yellow;color:black}
@media screen{ p::target-text{background:red} }
@layer a{ p::spelling-error{background:green !important} }
p::grammar-error{background:#00f}
p::search-text{background:inherit}
p::search-text:current{background:rgb(1 2 3)}
p::selection{text-emphasis:filled red; -webkit-text-stroke:2px blue; text-decoration:underline wavy red}
q{ &::selection{background:orange} }
div::selection{background:lime;margin:5px;border:1px solid red}
</style><input id=i value=x><p id=p>a</p><q id=q>b</q><div id=d>c</div>`, onehtml.StyleContext{})
	cases := []struct{ id, kind, prop, want string }{
		{"i", "selection", "background-color", "rgb(255, 255, 0)"},
		{"i", "selection", "color", "rgb(0, 0, 0)"},
		{"p", "target-text", "background-color", "rgb(255, 0, 0)"},
		{"p", "spelling-error", "background-color", "rgb(0, 128, 0)"},
		{"p", "grammar-error", "background-color", "rgb(0, 0, 255)"},
		{"p", "search-text:current", "background-color", "rgb(1, 2, 3)"},
		{"p", "selection", "text-emphasis-color", "red"},
		{"p", "selection", "text-emphasis-style", "none"}, // not a highlight property
		{"p", "selection", "-webkit-text-stroke-width", "2px"},
		{"p", "selection", "text-decoration-style", "wavy"},
		{"q", "selection", "background-color", "rgb(255, 165, 0)"},
		{"d", "selection", "background-color", "rgb(0, 255, 0)"},
		{"d", "selection", "margin-top", "0px"},
		{"d", "selection", "border-top-width", "0px"},
	}
	for _, c := range cases {
		s := st.PseudoStyle(byID(t, doc, c.id), c.kind)
		if s == nil {
			t.Errorf("#%s ::%s has no style", c.id, c.kind)
			continue
		}
		if got := s.Get(c.prop); got != c.want {
			t.Errorf("#%s ::%s %s = %q, want %q", c.id, c.kind, c.prop, got, c.want)
		}
	}
}

// ::highlight(name) styles the custom highlight of that name; the name is
// case-sensitive, and the pseudo-element inherits from the same highlight of
// the parent element (CSS Pseudo-Elements 4, section 3.1).
func TestCustomHighlightStyle(t *testing.T) {
	doc, st := styled(t, `<style>
::highlight(Search){background:rgb(9,9,9);color:white;margin:3px}
p::highlight(other){color:red}
</style><div id=d><p id=p>a</p></div>`, onehtml.StyleContext{})
	p := byID(t, doc, "p")
	s := st.PseudoStyle(p, "highlight(Search)")
	if s == nil {
		t.Fatal("no ::highlight(Search) style")
	}
	if got := s.Get("background-color"); got != "rgb(9, 9, 9)" {
		t.Errorf("background-color = %q (inherited from the parent's highlight)", got)
	}
	if got := s.Get("margin-top"); got != "0px" {
		t.Errorf("margin-top = %q: margin is not a highlight property", got)
	}
	if st.PseudoStyle(p, "::highlight(search)") != nil {
		t.Error("highlight names compare case-sensitively")
	}
	if o := st.PseudoStyle(p, "highlight(other)"); o == nil || o.Get("color") != "rgb(255, 0, 0)" {
		t.Errorf("::highlight(other) = %v", o)
	}
	if st.PseudoStyle(byID(t, doc, "d"), "highlight(other)") != nil {
		t.Error("a highlight no rule styles has a style")
	}
}

// text-emphasis and -webkit-text-stroke expand to their longhands on any
// element (CSS Text Decoration 4, section 4.1.4).
func TestEmphasisAndStrokeShorthands(t *testing.T) {
	doc, st := styled(t, `<style>
#a{text-emphasis:circle red;-webkit-text-stroke:3px blue}
#b{text-emphasis:filled circle;text-emphasis-color:green}
#c{text-emphasis:"x" red}
#d{text-emphasis:red red}
</style><p id=a>a</p><p id=b>b</p><p id=c>c</p><p id=d>d</p>`, onehtml.StyleContext{})
	cases := []struct{ id, prop, want string }{
		{"a", "text-emphasis-style", "circle"},
		{"a", "text-emphasis-color", "red"},
		{"a", "-webkit-text-stroke-width", "3px"},
		{"a", "-webkit-text-stroke-color", "blue"},
		{"b", "text-emphasis-style", "filled circle"},
		{"b", "text-emphasis-color", "green"},
		{"c", "text-emphasis-style", `"x"`},
		{"d", "text-emphasis-style", "none"}, // two colours: the declaration is invalid
	}
	for _, c := range cases {
		if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
}
