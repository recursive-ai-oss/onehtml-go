package onehtml_test

import (
	"fmt"
	"slices"
	"strings"

	"recursiveai.org/go/onehtml"
)

func parseBody(s string) *onehtml.Document {
	doc, err := onehtml.Parse(strings.NewReader(s))
	if err != nil {
		panic(err)
	}
	return doc
}

func ExampleNode_ChildElements() {
	doc := parseBody(`<ul>a<li>1</li>b<li>2</li><!--c--></ul>`)
	ul := doc.Body().FirstElementChild()
	for li := range ul.ChildElements() {
		fmt.Println(li.TextContent())
	}
	fmt.Println(ul.ChildElementCount(), ul.LastElementChild().PrevElementSibling().TextContent())
	// Output:
	// 1
	// 2
	// 2 1
}

func ExampleNode_TagName() {
	doc := parseBody(`<DIV id=main class="a  b a"></DIV><svg><foreignObject></foreignObject></svg>`)
	div := doc.Body().FirstChild()
	fmt.Println(div.TagName(), div.Name(), div.ID(), div.ClassName())
	fmt.Println(slices.Collect(div.Classes()))
	fmt.Println(doc.Body().LastChild().FirstChild().TagName())
	// Output:
	// DIV div main a  b a
	// [a b]
	// foreignObject
}

func ExampleNode_HasClass() {
	standards := parseBody(`<!DOCTYPE html><p class=Note>`)
	quirks := parseBody(`<p class=Note>`)
	fmt.Println(standards.Body().FirstChild().HasClass("note"), quirks.Body().FirstChild().HasClass("note"))
	// Output: false true
}

func ExampleDocument_ElementByID() {
	doc := parseBody(`<p id=a>1</p><p id=b>2</p><template><p id=c></p></template>`)
	fmt.Println(doc.ElementByID("b").TextContent(), doc.ElementByID("c").Valid())
	// Output: 2 false
}

func ExampleDocument_HasDuplicateIDs() {
	fmt.Println(parseBody(`<p id=a></p><p id=b></p>`).HasDuplicateIDs(), parseBody(`<p id=a></p><div id=a></div>`).HasDuplicateIDs())
	// Output: false true
}

func ExampleNode_ElementsByTagName() {
	doc := parseBody(`<div><P>1</P><span><p>2</p></span></div>`)
	for p := range doc.Body().ElementsByTagName("P") {
		fmt.Print(p.TextContent(), " ")
	}
	fmt.Println()
	// Output: 1 2
}

func ExampleNode_ElementsByTagNameNS() {
	doc := parseBody(`<p></p><svg><circle></circle></svg>`)
	for e := range doc.Root().ElementsByTagNameNS(onehtml.SVG.URI(), "*") {
		fmt.Print(e.Name(), " ")
	}
	fmt.Println()
	// Output: svg circle
}

func ExampleNode_ElementsByClassName() {
	doc := parseBody(`<p class="a b">1</p><p class=a>2</p><p class="b a c">3</p>`)
	for p := range doc.Root().ElementsByClassName("a b") {
		fmt.Print(p.TextContent(), " ")
	}
	fmt.Println()
	// Output: 1 3
}

func ExampleNode_AttributeNS() {
	doc := parseBody(`<svg><use xlink:href="#a"></use></svg>`)
	use := doc.Body().FirstChild().FirstChild()
	a, _ := use.AttributeNS(onehtml.XLink, "href")
	_, plain := use.AttributeNS(onehtml.NoNamespace, "href")
	fmt.Println(a.QualifiedName(), a.Value(), plain)
	// Output: xlink:href #a false
}

func ExampleAttr_NameSpan() {
	src := `<p DATA-X = '1'>`
	doc, _ := onehtml.ParseBytes([]byte(src))
	a, _ := doc.Body().FirstChild().Attribute("data-x")
	ns, vs := a.NameSpan(), a.ValueSpan()
	fmt.Printf("%q %q\n", src[ns.Start:ns.End], src[vs.Start:vs.End])
	// Output: "DATA-X" "1"
}

func ExampleNode_DataSpan() {
	src := `<p>a&amp;b</p><!-- note -->`
	doc, _ := onehtml.ParseBytes([]byte(src))
	text := doc.Body().FirstChild().FirstChild()
	comment := doc.Body().FirstChild().NextSibling()
	fmt.Println(text.DataSpan().Valid()) // a character reference was decoded
	cs := comment.DataSpan()
	fmt.Printf("%q\n", src[cs.Start:cs.End])
	// Output:
	// false
	// " note "
}

func ExampleNode_ComparePosition() {
	doc := parseBody(`<div><p></p><i></i></div>`)
	div := doc.Body().FirstChild()
	p, i := div.FirstChild(), div.LastChild()
	fmt.Println(p.ComparePosition(i), "|", i.ComparePosition(p), "|", p.ComparePosition(div), "|", div.ComparePosition(p))
	fmt.Println(div.Contains(i), i.Contains(div), i.IsConnected(), i.RootNode() == doc.Root())
	// Output:
	// following | preceding | preceding,contains | following,contained-by
	// true false true true
}

func ExampleNode_Provenance() {
	doc := parseBody(`<p>x</p><br/>`)
	fmt.Printf("%q %q\n", doc.Head().Provenance(), doc.Body().LastChild().Provenance())
	p := doc.Body().FirstChild()
	fmt.Println(p.Provenance() == 0, p.AnchorSpan(), doc.Head().AnchorSpan())
	// Output:
	// "implied-start-tag" "self-closing-syntax"
	// true {0 3} {0 0}
}
