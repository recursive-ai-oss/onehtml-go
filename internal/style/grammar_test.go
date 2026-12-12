package style

import (
	"testing"

	"recursiveai.org/go/onehtml/internal/css"
)

func tokenizeForTest(s string) (*css.Tokens, error) { return css.Tokenize(s, nil) }

// Properties whose value is one definition from their specification: what the
// definition accepts is a value, what it does not is dropped.
func TestValueDefinitions(t *testing.T) {
	cases := []struct {
		prop    string
		valid   []string
		invalid []string
	}{
		{"anchor-name", []string{"none", "--a", "--a, --b"}, []string{"a", "--a --b", "none, --a", "--a,", "1px", "--"}},
		{"anchor-scope", []string{"none", "all", "--a, --b"}, []string{"all, --a", "foo", "--a --b"}},
		{"position-anchor", []string{"auto", "none", "match-parent", "--x"}, []string{"x", "--a --b", "1px"}},
		{"position-area", []string{"top left", "left top", "span-all", "start end", "block-start inline-end", "top", "center center",
			"self-start", "span-self-end self-start", "x-start y-end", "self-block-start self-inline-end", "none"},
			[]string{"left right", "top bottom", "left start", "block-start left", "foo", "start end start", "span-all span-all span-all"}},
		{"position-try-fallbacks", []string{"none", "--a", "flip-block", "--a flip-inline flip-start", "--a, flip-block, top left", "flip-start flip-block"},
			[]string{"--a --b", "flip-block flip-block", "foo", "none, --a", "--a,", "flip-x"}},
		{"position-try-order", []string{"normal", "most-width", "most-inline-size"}, []string{"most", "normal most-width"}},
		{"position-try", []string{"most-width --a, flip-block", "flip-block", "normal --a", "none"}, []string{"foo", "most-width most-height --a"}},
		{"position-visibility", []string{"always", "no-overflow", "anchors-valid", "anchors-visible no-overflow", "no-overflow anchors-visible", "anchors-valid anchors-visible no-overflow", "anchor-valid no-overflow", "anchor-visible anchor-valid"},
			[]string{"always no-overflow", "always anchors-valid", "foo", "anchors-visible anchors-visible", "anchors-valid anchors-valid no-overflow", "1px"}},
		{"object-view-box", []string{"none", "inset(10px)", "inset(10% 20px round 5px)", "rect(auto 10px 10px auto)", "xywh(1px 2px 3px 4px)",
			"xywh(1px 2px 3px 4px round 1px / 2px)"},
			[]string{"xywh(1px 2px -3px 4px)", "inset()", "inset(1px 2px 3px 4px 5px)", "circle(5px)", "10px", "rect(1px 2px)"}},
		{"column-span", []string{"none", "all", "auto", "1", "2"}, []string{"0", "-1", "1.5", "1px", "all none", "foo"}},
		{"fill", []string{"none", "red", "#fff", "rgb(1 2 3)", "currentcolor", "url(#a)", "url(#a) none", "url(#a) red", "context-fill", "context-stroke"},
			[]string{"foo", "1px", "red blue", "url(#a) url(#b)", "none red", "url(#a) foo"}},
		{"stroke", []string{"none", "blue", "url(#g) blue"}, []string{"foo", "1", "none none"}},
		{"stroke-width", []string{"0", "1", "2px", "5%", "calc(1px + 2px)"}, []string{"-1", "-2px", "red", "1 2", "auto"}},
		{"stroke-miterlimit", []string{"1", "4", "10.5"}, []string{"0.5", "-1", "1px", "auto"}},
		{"stroke-dasharray", []string{"none", "5", "5 3", "5, 3, 2", "1px 2%", "0"}, []string{"-1", "5 -3", "auto", "5,", ",5", "none 5", "red"}},
		{"marker", []string{"none", "url(#m)"}, []string{"1px", "url(#a) url(#b)", "auto", "red"}},
		{"marker-start", []string{"none", "url(#m)"}, []string{"foo"}},
		{"marker-end", []string{"none", "url(#m)"}, []string{"1"}},
		{"mask-image", []string{"none", "url(#m)", "linear-gradient(red, blue)", "url(a.png), none"}, []string{"foo", "1px", "red", "none,", "url(a.png) none"}},
		{"-webkit-mask-image", []string{"none", "url(#m)"}, []string{"foo"}},
		{"rotate", []string{"none", "45deg", "0.5turn", "x 45deg", "45deg y", "1 2 3 45deg", "45deg 1 2 3", "calc(1deg + 2deg)"},
			[]string{"45", "x", "x y 45deg", "1 2 45deg", "100px", "z", "45deg x y"}},
		{"hyphenate-limit-chars", []string{"auto", "0", "5", "5 2", "auto 2 auto", "auto auto auto"}, []string{"-1", "1.5", "1 2 3 4", "none", "1 normal"}},
		{"interest-delay", []string{"normal", "1s", "1s 500ms", "normal 0s"}, []string{"-1s", "1", "normal normal normal", "auto"}},
		{"interest-delay-start", []string{"normal", "2s"}, []string{"1s 2s", "-1s"}},
		{"appearance", []string{"none", "auto", "checkbox", "menulist-button", "textfield", "base", "base-select"}, []string{"foo", "none auto", "1px"}},
		{"-webkit-appearance", []string{"none", "button", "base"}, []string{"foo"}},
		{"x", []string{"1", "1px", "5%", "-3px", "calc(1px + 2px)"}, []string{"red", "1 2", "auto", "1deg"}},
		{"cy", []string{"0", "10"}, []string{"foo"}},
		{"r", []string{"5", "5px", "10%"}, []string{"-1", "auto", "red"}},
		{"rx", []string{"auto", "3", "3px"}, []string{"-1px", "red", "auto auto"}},
		{"border-start-start-radius", []string{"4px", "4px 8px", "10%"}, []string{"red", "-1px", "1px 2px 3px", "1px / 2px"}},
		{"border-end-end-radius", []string{"0", "1em"}, []string{"foo"}},
		{"border-block-start-color", []string{"red", "currentcolor", "#abc", "transparent"}, []string{"1px", "red green", "auto", "rgb(1,2,3,4,5)"}},
		{"border-inline-end-color", []string{"blue"}, []string{"#12"}},
		{"column-rule-width", []string{"1px", "1px, repeat(2, 3px)", "thin"}, []string{"repeat(0, 1px)", "red", "1px,"}},
		{"row-rule-style", []string{"solid, repeat(auto, dashed)"}, []string{"1px", "solid,"}},
		{"rule-color", []string{"red, blue"}, []string{"1px", "solid"}},
		{"container", []string{"none", "main / inline-size", "a b"}, []string{"main / foo", "/ size", "main /"}},
		{"outline-offset", []string{"0", "1px", "inset", "calc(3rem + 4vw)"}, []string{"1%", "2px 3px", "auto", "3px inset"}},
		{"outline-color", []string{"auto", "red", "currentcolor"}, []string{"50%", "none", "invert"}},
		{"overscroll-behavior", []string{"contain", "none auto"}, []string{"foo", "auto none contain"}},
		{"view-transition-class", []string{"none", "a b"}, []string{"1px", "a,b"}},
	}
	for _, c := range cases {
		for _, v := range c.valid {
			if !ValidDeclaration(c.prop, v) {
				t.Errorf("%s: %s should be valid", c.prop, v)
			}
		}
		for _, v := range c.invalid {
			if ValidDeclaration(c.prop, v) {
				t.Errorf("%s: %s should be invalid", c.prop, v)
			}
		}
	}
}

// The matcher's own behaviour on definitions that need backtracking or hold
// operators in combination.
func TestGrammarMatcher(t *testing.T) {
	cases := []struct {
		def, value string
		want       bool
	}{
		{"[ a | b ]{1,2}", "a b", true},
		{"[ a | b ]{1,2}", "a b a", false},
		{"a? b", "b", true},
		{"a? a", "a", true}, // the optional term gives its match back
		{"a || b", "b a", true},
		{"a || b", "a a", false},
		{"a && b", "a", false},
		{"a && b", "b a", true},
		{"<number>#", "1, 2 , 3", true},
		{"<number>#", "1 2", false},
		{"<number>#{2}", "1, 2, 3", false},
		{"<length>", "0", true},
		{"<length>", "1", false},
		{"<length [0,inf]>", "-1px", false},
		{"<length>", "calc(1px + 2px)", true},
		{"<length>", "calc(1px + 2%)", false},
		{"<length-percentage>", "calc(1px + 2%)", true},
		{"<number>", "calc(1px + 2px)", false},
		{"<integer>", "1.5", false},
		{"f( a b? )", "f(a)", true},
		{"f( a b? )", "f(a b c)", false},
		{"f( a )", "f(a", true}, // an unclosed function is closed by the end of the input
		{"[ a | a a ]+", "a a a", true},
	}
	for _, c := range cases {
		g := parseGrammar(c.def)
		tk, _ := tokenizeForTest(c.value)
		if got := matchGrammar(g, tk, 0, tk.Len()); got != c.want {
			t.Errorf("%q against %q: %v, want %v", c.value, c.def, got, c.want)
		}
	}
}

// Ambiguous definitions over long inputs stay within the step budget.
func TestGrammarMatcherHostile(t *testing.T) {
	g := parseGrammar("[ [ a | a ]* | [ a | a a ]+ ]+ b")
	in := ""
	for i := 0; i < 3000; i++ {
		in += "a "
	}
	tk, _ := tokenizeForTest(in + "c")
	matchGrammar(g, tk, 0, tk.Len()) // must return
}

// A long list that is valid is not mistaken for a hostile one.
func TestGrammarLongList(t *testing.T) {
	in := "1"
	for i := 0; i < 20000; i++ {
		in += " 2"
	}
	if !ValidDeclaration("stroke-dasharray", in) {
		t.Error("a long dash array should be valid")
	}
	if ValidDeclaration("stroke-dasharray", in+" x") {
		t.Error("a long dash array ending in a keyword should be invalid")
	}
}
