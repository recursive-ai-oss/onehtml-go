package bench

import (
	"strings"
	"testing"

	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html"
	"recursiveai.org/go/onehtml"
)

// A typical set of selectors: types, ids, classes, attributes, combinators,
// structural and negation pseudo-classes, and relational :has().
var selectors = []string{
	"a", "#s17", ".sec", "section > p", "li a.nav-link", "a[href^='https://']",
	"tr:nth-child(2n+1) td", "p:not(.x) em", "input[required]", "section:has(table)",
	"h2 + p", "h2 ~ ul", "nav ul li:last-child a", "[data-id]", "article.card .price",
	"td:nth-of-type(2)", "form > input[type=email]", "a[href*='example']", "*", "pre code.language-go",
}

// elementIndex numbers the elements of each tree in document order, so that a
// match from either library can be named by the same integer.
func ourIndex(d *onehtml.Document) map[onehtml.Node]int {
	m := map[onehtml.Node]int{}
	i := 0
	for x := range d.Root().Descendants() {
		if x.IsElement() {
			m[x] = i
			i++
		}
	}
	return m
}

func theirIndex(root *html.Node) map[*html.Node]int {
	m := map[*html.Node]int{}
	i := 0
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode {
				m[c] = i
				i++
			}
			walk(c)
		}
	}
	walk(root)
	return m
}

// supported lists the selectors both libraries compile; a selector one of
// them rejects is skipped and logged.
func supported(tb testing.TB) []string {
	var out []string
	for _, s := range selectors {
		_, e1 := onehtml.CompileSelector(s)
		_, e2 := cascadia.Compile(s)
		if e1 != nil || e2 != nil {
			tb.Logf("selector %q skipped: onehtml=%v cascadia=%v", s, e1, e2)
			continue
		}
		out = append(out, s)
	}
	return out
}

// TestSelectEquivalence is the correctness check for the select rows: every
// selector must match the same elements, in the same order, on every page.
func TestSelectEquivalence(t *testing.T) {
	sels := supported(t)
	if len(sels) < 15 {
		t.Fatalf("only %d shared selectors", len(sels))
	}
	for _, name := range corpusNames {
		od := mustParse(t, name)
		tr := parseTheirs(t, page(t, name))
		oi, ti := ourIndex(od), theirIndex(tr)
		total := 0
		for _, s := range sels {
			var ours, theirs []int
			ns, err := od.Select(s)
			if err != nil {
				t.Fatal(err)
			}
			for _, n := range ns {
				ours = append(ours, oi[n])
			}
			for _, n := range cascadia.MustCompile(s).MatchAll(tr) {
				theirs = append(theirs, ti[n])
			}
			if len(ours) != len(theirs) {
				t.Errorf("%s %q: onehtml matched %d, cascadia %d", name, s, len(ours), len(theirs))
				continue
			}
			for i := range ours {
				if ours[i] != theirs[i] {
					t.Errorf("%s %q: match %d differs: element %d vs %d", name, s, i, ours[i], theirs[i])
					break
				}
			}
			total += len(ours)
		}
		t.Logf("%s: %d selectors, %d matches, identical", name, len(sels), total)
	}
}

var selectPages = []string{"article-m.html", "listing-m.html", "docs-m.html"}

// BenchmarkSelectCompileMatch is the whole job of a caller that has a selector
// string: compile it and collect every match under the root.
func BenchmarkSelectCompileMatch(b *testing.B) {
	sels := supported(b)
	for _, name := range selectPages {
		od := mustParse(b, name)
		tr := parseTheirs(b, page(b, name))
		pn := strings.TrimSuffix(name, ".html")
		b.Run(pn+"/onehtml", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n := 0
				for _, s := range sels {
					c, err := onehtml.CompileSelector(s)
					if err != nil {
						b.Fatal(err)
					}
					for range c.All(od.Root()) {
						n++
					}
				}
				if n == 0 {
					b.Fatal("no matches")
				}
			}
		})
		b.Run(pn+"/cascadia", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n := 0
				for _, s := range sels {
					c, err := cascadia.Compile(s)
					if err != nil {
						b.Fatal(err)
					}
					n += len(c.MatchAll(tr))
				}
				if n == 0 {
					b.Fatal("no matches")
				}
			}
		})
	}
}

// BenchmarkSelectMatch compiles once and measures matching alone, collecting
// the matches into a slice on both sides.
func BenchmarkSelectMatch(b *testing.B) {
	sels := supported(b)
	for _, name := range selectPages {
		od := mustParse(b, name)
		tr := parseTheirs(b, page(b, name))
		pn := strings.TrimSuffix(name, ".html")
		oc := make([]*onehtml.Selector, len(sels))
		cc := make([]cascadia.Selector, len(sels))
		for i, s := range sels {
			oc[i] = onehtml.MustCompileSelector(s)
			cc[i] = cascadia.MustCompile(s)
		}
		b.Run(pn+"/onehtml", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n := 0
				for _, c := range oc {
					var out []onehtml.Node
					for x := range c.All(od.Root()) {
						out = append(out, x)
					}
					n += len(out)
				}
				if n == 0 {
					b.Fatal("no matches")
				}
			}
		})
		b.Run(pn+"/cascadia", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n := 0
				for _, c := range cc {
					n += len(c.MatchAll(tr))
				}
				if n == 0 {
					b.Fatal("no matches")
				}
			}
		})
	}
}

// BenchmarkSelectEach times every selector alone on the article page, to show
// which shapes are slower than the competitor.
func BenchmarkSelectEach(b *testing.B) {
	od := mustParse(b, "article-m.html")
	tr := parseTheirs(b, page(b, "article-m.html"))
	for _, s := range supported(b) {
		oc := onehtml.MustCompileSelector(s)
		cc := cascadia.MustCompile(s)
		b.Run(s+"/onehtml", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for range oc.All(od.Root()) {
				}
			}
		})
		b.Run(s+"/cascadia", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				cc.MatchAll(tr)
			}
		})
	}
}
