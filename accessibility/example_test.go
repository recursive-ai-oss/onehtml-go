package accessibility_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

func Example() {
	doc, _ := onehtml.ParseBytes([]byte(`<title>Shop</title>
<nav aria-label="Main"><a href="/cart">Cart</a></nav>
<main><h1>Welcome</h1><label>Email <input type=email required></label><button>Sign up</button></main>`))
	tree, _ := accessibility.Tree(doc)
	for n := range tree.Nodes() {
		if n.Ignored() || n.IsText() || n.Role() == "" {
			continue
		}
		fmt.Printf("%s %q\n", n.Role(), n.Name())
	}
	// Output:
	// RootWebArea "Shop"
	// navigation "Main"
	// link "Cart"
	// main ""
	// heading "Welcome"
	// textbox "Email"
	// button "Sign up"
}

func ExampleAXTree_Name() {
	doc, _ := onehtml.ParseBytes([]byte(`<span id=n>Billing</span> <input id=f aria-labelledby=n placeholder="ignored">`))
	tree, _ := accessibility.Tree(doc)
	field, _ := doc.SelectFirst("#f")
	fmt.Println(tree.Name(field))
	// Output: Billing
}

func ExampleAXTree_ReadingView() {
	doc, _ := onehtml.ParseBytes([]byte(`<main><h1>News</h1><p>Hello <a href="/more">more</a></p><ul><li>one<li>two</ul></main>`))
	tree, _ := accessibility.Tree(doc)
	fmt.Println(tree.ReadingView())
	// Output:
	// > main landmark
	//   E heading level 1: News
	//   T Hello
	//   E link: more
	//   > list with 2 items
	//     E item 1 of 2
	//     T one
	//     E item 2 of 2
	//     T two
	//   < end of list
	// < end of main landmark
}

func ExampleAXTree_NavigationLists() {
	doc, _ := onehtml.ParseBytes([]byte(`<nav aria-label="Site"><a href="#top">Top</a></nav><h1>Title</h1><h2>Part</h2>`))
	tree, _ := accessibility.Tree(doc)
	nl := tree.NavigationLists()
	for _, h := range nl.Headings {
		fmt.Println("heading", h.Level, h.Name)
	}
	for _, l := range nl.Landmarks {
		fmt.Println("landmark", l.Role, l.Name)
	}
	for _, l := range nl.Links {
		fmt.Println("link", l.Name, l.SamePage)
	}
	// Output:
	// heading 1 Title
	// heading 2 Part
	// landmark navigation Site
	// link Top true
}

func ExampleNode_Property() {
	doc, _ := onehtml.ParseBytes([]byte(`<input id=c type=checkbox checked required>`))
	tree, _ := accessibility.Tree(doc)
	box, _ := doc.SelectFirst("#c")
	ax, _ := tree.NodeFor(box)
	checked, _ := ax.Property("checked")
	fmt.Println(ax.Role(), checked)
	// Output: checkbox true
}

// FuzzTree builds a tree, reading view and navigation lists from arbitrary
// markup: nothing may panic, and names stay bounded by the work budget.
func FuzzTree(f *testing.F) {
	for _, s := range []string{
		`<div id=a aria-labelledby=a aria-owns=a>x</div>`,
		`<table><tr><th id=h>x<td headers=h>y</table>`,
		`<select><option selected>a<option selected>b</select><input type=radio required>`,
		`<label for=i>l</label><input id=i><button><span style="display:none">h</span>b</button>`,
		`<style>p::before{content:counter(c) attr(id)}</style><p id=q>t</p><ul><li>a<li>b</ul>`,
		`<svg><title>t</title><a href=#><text>x</text></a></svg><math><mi>x</mi></math>`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		doc, err := onehtml.ParseBytes([]byte(s))
		if err != nil {
			return
		}
		tr, err := accessibility.Tree(doc, accessibility.WithMaxNameWork(1<<16))
		if err != nil {
			t.Fatal(err)
		}
		for n := range tr.Nodes() {
			if len(n.Name()) > 4*len(s)+4096 {
				t.Fatalf("name of %d bytes from %d bytes of input", len(n.Name()), len(s))
			}
			_ = n.Properties()
		}
		_ = tr.ReadingView().String()
		tr.NavigationLists()
	})
}

// FuzzParseFacts feeds arbitrary bytes as a snapshot: an error or a value,
// never a panic.
func FuzzParseFacts(f *testing.F) {
	f.Add([]byte(`{"documents":[],"strings":[]}`))
	f.Add([]byte(`{"documents":[{"nodes":{"parentIndex":[-1,0],"nodeType":[9,1],"nodeName":[0,1]},"layout":{"nodeIndex":[1],"styles":[[0]],"bounds":[[0,0,1,1]],"text":[0]}}],"strings":["#document","DIV"]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		fa, err := accessibility.ParseFacts(b, []string{"display"})
		if err != nil {
			return
		}
		doc, _ := onehtml.ParseBytes([]byte(`<div>x</div><p>y</p>`))
		_, _ = accessibility.Tree(doc, accessibility.WithFacts(fa))
	})
}

// A deterministic random-document check that runs with the ordinary tests.
func TestRandomDocuments(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	frags := []string{`<div id=a aria-labelledby=b>`, `</div>`, `<span id=b aria-owns=a>`, `</span>`, `<ul><li>`, `</ul>`, `<table><tr><td headers=a>`, `</table>`,
		`<select><option selected>`, `<input type=radio required name=r>`, `<label for=a>`, `</label>`, `text `, `<button>`, `</button>`, `<h2>`, `<p hidden>`, `<a href=#>`, `</a>`}
	n := 300
	if testing.Short() {
		n = 60
	}
	for i := 0; i < n; i++ {
		var sb strings.Builder
		for j := r.Intn(40); j >= 0; j-- {
			sb.WriteString(frags[r.Intn(len(frags))])
		}
		doc, err := onehtml.ParseBytes([]byte(sb.String()))
		if err != nil {
			t.Fatal(err)
		}
		tr, err := accessibility.Tree(doc)
		if err != nil {
			t.Fatal(err)
		}
		tr.ReadingView()
		tr.NavigationLists()
	}
}

func BenchmarkTree(b *testing.B) {
	doc := benchPage(b, 300)
	b.SetBytes(int64(len(benchHTML(300))))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := accessibility.Tree(doc); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReadingView(b *testing.B) {
	tr, err := accessibility.Tree(benchPage(b, 300))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		tr.ReadingView()
	}
}

// BenchmarkLabelledByChain is the worst case for name computation: every
// element is named from the next one.
func BenchmarkLabelledByChain(b *testing.B) {
	var sb strings.Builder
	for i := 0; i < 2000; i++ {
		fmt.Fprintf(&sb, `<div id=a%d aria-labelledby=a%d>x%d</div>`, i, i+1, i)
	}
	doc, _ := onehtml.ParseBytes([]byte(sb.String()))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := accessibility.Tree(doc); err != nil {
			b.Fatal(err)
		}
	}
}

func benchHTML(n int) string {
	var sb strings.Builder
	sb.WriteString(`<!doctype html><title>Page</title><style>.hide{display:none}p::before{content:"* "}</style><header><nav aria-label=Main><a href="/">Home</a><a href="/a">A</a></nav></header><main>`)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&sb, `<section aria-labelledby=h%d><h2 id=h%d>Section %d</h2><p>Some <b>bold</b> and <a href="/p/%d">linked</a> text.</p><ul><li>one<li>two<li class=hide>three</ul><label for=f%d>Name</label><input id=f%d required><table><tr><th>H<td>D</table><img src=a.png alt="pic %d"></section>`, i, i, i, i, i, i, i)
	}
	sb.WriteString(`</main><footer>f</footer>`)
	return sb.String()
}

func benchPage(tb testing.TB, n int) *onehtml.Document {
	doc, err := onehtml.ParseBytes([]byte(benchHTML(n)))
	if err != nil {
		tb.Fatal(err)
	}
	return doc
}

func ExampleWithLazyBuild() {
	doc, _ := onehtml.ParseBytes([]byte(`<nav aria-label="Main"><a href="/cart">Cart</a></nav><main><h1>Welcome</h1></main>`))
	// A zero threshold builds lazily whatever the size: a node's name and
	// properties are made when first read, and equal a whole build's.
	tree, _ := accessibility.Tree(doc, accessibility.WithLazyBuild(0))
	whole, _ := accessibility.Tree(doc, accessibility.WithLazyBuild(-1))
	same := true
	for n := range tree.Nodes() {
		w, _ := whole.NodeFor(n.DOM())
		same = same && n.Name() == w.Name() && n.Role() == w.Role()
	}
	fmt.Println(same, accessibility.DefaultLazyBuildThreshold)
	// Output: true 8192
}
