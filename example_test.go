package onehtml_test

import (
	"errors"
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// The happy path: parse, walk, read.
func ExampleParse() {
	doc, err := onehtml.Parse(strings.NewReader(`<p class=intro>Hello <a href="/x">world</a>`))
	if err != nil {
		panic(err)
	}
	for n := range doc.Body().Descendants() {
		if n.Is("a") {
			href, _ := n.Get("href")
			fmt.Println(n.TextContent(), href)
		}
	}
	fmt.Println(doc.Body().InnerHTML())
	// Output:
	// world /x
	// <p class="intro">Hello <a href="/x">world</a></p>
}

// The low level: every node and attribute knows where it came from.
func ExampleNode_Span() {
	src := []byte(`<div id='a'><b>x</b></div>`)
	doc, _ := onehtml.ParseBytes(src)
	b := doc.Body().FirstChild().FirstChild()
	sp := b.Span()
	fmt.Printf("%s %q\n", b.Name(), src[sp.Start:sp.End])
	id, _ := doc.Body().FirstChild().Attribute("id")
	vs := id.ValueSpan()
	fmt.Printf("%q quote=%c\n", src[vs.Start:vs.End], id.Quote())
	// Output:
	// b "<b>x</b>"
	// "a" quote='
}

// Parse errors are recorded, never returned.
func ExampleDocument_Errors() {
	doc, _ := onehtml.ParseBytes([]byte("<p>a</i>"))
	for _, e := range doc.Errors() {
		fmt.Println(e.Code, e.Offset)
	}
	// Output:
	// unexpected-token 0
	// unexpected-end-tag 4
}

// A fragment is parsed in the context of an element, as innerHTML does.
func ExampleParseFragmentBytes() {
	ctx := onehtml.FragmentContext{Namespace: onehtml.HTML, Name: "tr"}
	frag, _ := onehtml.ParseFragmentBytes([]byte("<td>1<td>2"), ctx)
	fmt.Println(frag.Root().InnerHTML())
	// Output:
	// <td>1</td><td>2</td>
}

// Limits fail the parse with an error that matches ErrLimit.
func ExampleLimits() {
	_, err := onehtml.ParseBytes([]byte("<a><b><i>"), onehtml.WithLimits(onehtml.Limits{MaxDepth: 4}))
	fmt.Println(errors.Is(err, onehtml.ErrLimit))
	var le *onehtml.LimitError
	if errors.As(err, &le) {
		fmt.Println(le.Limit, le.Max)
	}
	// Output:
	// true
	// depth 4
}

// A byte order mark, a transport label or a <meta> choose the encoding.
func ExampleWithEncoding() {
	doc, _ := onehtml.ParseBytes([]byte("<p>caf\xe9"), onehtml.WithEncoding("windows-1252"))
	fmt.Println(doc.Encoding(), doc.Body().TextContent())
	// Output:
	// windows-1252 café
}

// The tokenizer can run alone.
func ExampleNewTokenizer() {
	z := onehtml.NewTokenizer([]byte(`<a href=x>t</a>`))
	for {
		tk, ok := z.Next()
		if !ok {
			break
		}
		fmt.Printf("%v %q %q\n", tk.Kind, tk.Name, tk.Data)
	}
	// Output:
	// start-tag "a" ""
	// character "" "t"
	// end-tag "a" ""
	// eof "" ""
}
