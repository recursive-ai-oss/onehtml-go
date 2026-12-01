package css_test

import (
	"fmt"

	"recursiveai.org/go/onehtml/internal/css"
)

// A stylesheet parses into a tree whose nodes know their exact source spans, so
// an edit can replace one declaration and leave every other byte alone.
func ExampleParseStylesheet() {
	src := "a { color: red !important; /* keep */ margin: 0 }\n@media print { b { top: 1px } }"
	s, err := css.ParseStylesheet(src, nil)
	if err != nil {
		panic(err)
	}
	var walk func(n, depth int)
	walk = func(n, depth int) {
		for c := range s.Children(n) {
			sp := s.NodeSpan(c)
			fmt.Printf("%*s%d %q\n", depth*2, "", s.Nodes[c].Kind, src[sp.Start:sp.End])
			if s.Nodes[c].Kind == css.NodeDeclaration {
				fmt.Printf("%*sname=%s value=%q important=%v\n", depth*2+2, "", s.NodeName(c), s.ValueText(c), s.Nodes[c].Flags&css.NodeImportant != 0)
			}
			walk(c, depth+1)
		}
	}
	walk(css.Root, 0)
	// Output:
	// 2 "a { color: red !important; /* keep */ margin: 0 }"
	//   3 "color: red !important;"
	//     name=color value="red" important=true
	//   3 "margin: 0"
	//     name=margin value="0" important=false
	// 1 "@media print { b { top: 1px } }"
	//   2 "b { top: 1px }"
	//     3 "top: 1px"
	//       name=top value="1px" important=false
}

// Tokens carry their kind and source span; values are decoded on request.
func ExampleTokenize() {
	t, _ := css.Tokenize(`#a\31  url( x.png ) 2.5em`, nil)
	for i, tok := range t.Toks {
		if tok.Kind == css.Whitespace {
			continue
		}
		fmt.Printf("%v %q\n", tok.Kind, t.Value(i)+t.Unit(i))
	}
	// Output:
	// hash "a1"
	// url "x.png"
	// dimension "em"
}

// Bytes are decoded by the stylesheet rules: a byte order mark first, then the
// transport's label, then @charset, then the referring document's label.
func ExampleDecodeStylesheet() {
	text, enc := css.DecodeStylesheet([]byte("\xef\xbb\xbfa{}"), "", "", nil)
	fmt.Println(text, enc)
	// Output: a{} utf-8
}

func ExampleSerializeIdent() {
	fmt.Println(css.SerializeIdent("1st:place"))
	// Output: \31 st\:place
}
