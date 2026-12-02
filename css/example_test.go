package css_test

import (
	"fmt"

	"recursiveai.org/go/onehtml/css"
)

func ExampleParseStylesheet() {
	src := "/* theme */ a:hover { color: red !important; }\n@media (min-width: 40em) { p { margin: 0 } }"
	tree, err := css.ParseStylesheet(src)
	if err != nil {
		panic(err)
	}
	for n := range tree.Nodes() {
		fmt.Println(n.Kind(), n.PreludeText(), n.Range())
		for c := range n.Children() {
			fmt.Printf("  %v %q %q %v\n", c.Kind(), c.Name(), c.ValueText(), c.Important())
		}
	}
	// Output:
	// qualified-rule a:hover {12 46}
	//   declaration "color" "red" true
	// at-rule (min-width: 40em) {47 91}
	//   qualified-rule "" "" false
}

func ExampleParseStylesheet_atRules() {
	tree, _ := css.ParseStylesheet(`@import url("a.css") layer(base) supports(display: grid) screen; @layer base, theme;`)
	for n := range tree.Nodes() {
		switch n.AtRuleKind() {
		case css.AtImport:
			r, _ := n.Import()
			fmt.Printf("import %s layer=%s supports=%s media=%s\n", r.URL, r.LayerName, r.Supports, r.Media)
		case css.AtLayer:
			r, _ := n.Layer()
			fmt.Println("layer", r.Names, r.Statement)
		}
	}
	// Output:
	// import a.css layer=base supports=display: grid media=screen
	// layer [base theme] true
}

func ExampleParseDeclaration() {
	d, err := css.ParseDeclaration("Color : red ! important")
	fmt.Println(d.Name(), d.ValueText(), d.Important(), err)

	_, err = css.ParseDeclaration("color: red; x")
	fmt.Println(err)
	// Output:
	// Color red true <nil>
	// css: extra input after the item
}

func ExampleParseValues() {
	tree, _ := css.ParseValues("rgb(1 2 3 / 50%) , 10px")
	for _, part := range tree.Values().Split() {
		for v := range part.Trim().All() {
			fmt.Println(v.Kind(), v.Raw())
		}
	}
	fmt.Println(tree.Values())
	// Output:
	// 1 rgb(1 2 3 / 50%)
	// 0 10px
	// rgb(1 2 3 / 50%) , 10px
}

func ExampleTree_Tokens() {
	tree, _ := css.ParseValues("a /* c */ 12px")
	for t := range tree.Tokens() {
		fmt.Printf("%v %v %q %q\n", t.Kind, t.Range, t.Value, t.Unit)
	}
	for c := range tree.Comments() {
		fmt.Println("comment", c)
	}
	// Output:
	// ident {0 1} "a" ""
	// whitespace {1 2} "" ""
	// whitespace {9 10} "" ""
	// dimension {10 14} "" "px"
	// comment {2 9}
}

func ExampleWithMaxTokens() {
	_, err := css.ParseStylesheet("a{b:c}", css.WithMaxTokens(3))
	fmt.Println(err)
	// Output:
	// css: token count exceeds the limit of 3
}

func ExampleParseAnPlusB() {
	v, ok := css.ParseAnPlusB(" 2n + 1 ")
	fmt.Println(v, ok)
	v, ok = css.ParseAnPlusB("odd")
	fmt.Println(v, ok)
	// Output:
	// 2n+1 true
	// 2n+1 true
}

func ExampleSerializeIdent() {
	fmt.Println(css.SerializeIdent("1a b"), css.SerializeString("say \"hi\"\n"))
	// Output:
	// \31 a\ b "say \"hi\"\a "
}

func ExampleParseMediaQueries() {
	l, _ := css.ParseMediaQueries("SCREEN and (min-width:600px), print")
	fmt.Println(l)
	for _, q := range l.Queries() {
		fmt.Println(q.Type(), q.Matches(css.Environment{Width: 800}))
	}
	fmt.Println(l.Matches(css.Environment{Width: 400}), l.Matches(css.Environment{Print: true}))
	// Output:
	// screen and (min-width: 600px), print
	// screen true
	// print false
	// false true
}

func ExampleParseSupports() {
	c, _ := css.ParseSupports("(display: grid) and (not (frobnicate: yes))")
	fmt.Println(c.Valid(), c.Evaluate())
	fmt.Println(css.DeclarationSupported("color", "#fff"), css.DeclarationSupported("color", "12px"))

	s, _ := css.ParseSupports("selector(a > b) or selector(:made-up)")
	fmt.Println(s.Evaluate(css.WithSelectorSupport(func(sel string) bool { return sel == "a > b" })))
	// Output:
	// true true
	// true false
	// true
}
