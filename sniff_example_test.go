package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

func ExampleSniffEncoding() {
	page := []byte(`<meta charset="koi8-r"><p>`)

	// The <meta> in the first bytes is a guess: tentative.
	r := onehtml.SniffEncoding(page)
	fmt.Println(r.Encoding, r.Certain)

	// A transport charset is certain and beats the <meta>.
	r = onehtml.SniffEncoding(page, onehtml.WithContentType("text/html; charset=windows-1251"))
	fmt.Println(r.Encoding, r.Certain)

	// A byte order mark beats everything.
	r = onehtml.SniffEncoding([]byte("\xef\xbb\xbf<p>"), onehtml.WithEncoding("koi8-r"))
	fmt.Println(r.Encoding, r.Certain, r.BOMLength)
	// Output:
	// KOI8-R false
	// windows-1251 true
	// UTF-8 true 3
}

func ExampleFragmentContextOf() {
	page, _ := onehtml.Parse(strings.NewReader(`<form><div id="target"></div></form>`))
	target, _ := page.SelectFirst("#target")

	// Parse markup as if it were the content of the div, as setting innerHTML
	// on it would: the context knows the div sits inside a form, so a nested
	// <form> start tag is ignored.
	ctx := onehtml.FragmentContextOf(target)
	frag, _ := onehtml.ParseFragmentBytes([]byte(`<form><p>text`), ctx)
	fmt.Println(ctx.InsideForm, frag.Root().FirstChild().Name())
	// Output:
	// true p
}

func ExampleTokenizer_positions() {
	src := []byte(`<a href="x" hidden>`)
	z := onehtml.NewTokenizer(src)
	tok, _ := z.Next()
	for _, a := range tok.Attrs {
		fmt.Printf("%s %s %q\n", a.Name, a.Quote, src[a.Start:a.End])
	}
	// Output:
	// href double "href=\"x\""
	// hidden none "hidden"
}
