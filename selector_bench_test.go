package onehtml

import (
	"fmt"
	"strings"
	"testing"
)

// A typical set of selectors, run over a realistic page: what a scraper or a
// cascade asks of every element.
var benchSelectors = []string{
	"a", "#s17", ".sec", "section > p", "li a.nav-link", "a[href^='https://']",
	"tr:nth-child(2n+1) td", "p:not(.x) em", "input:required", "section:has(> table)",
	"h2 + p", "nav ul li:last-child a",
}

func BenchmarkSelectTypical(b *testing.B) {
	doc, err := ParseBytes(articlePage(200))
	if err != nil {
		b.Fatal(err)
	}
	sels := make([]*Selector, len(benchSelectors))
	total := 0
	for i, s := range benchSelectors {
		sels[i] = MustCompileSelector(s)
		for range sels[i].All(doc.Root()) {
			total++
		}
	}
	if total == 0 {
		b.Fatal("no matches")
	}
	b.ReportAllocs()
	for b.Loop() {
		n := 0
		for _, s := range sels {
			for range s.All(doc.Root()) {
				n++
			}
		}
		if n != total {
			b.Fatal("unstable result")
		}
	}
	b.ReportMetric(float64(doc.Len()*len(sels)), "node-selectors/op")
}

func BenchmarkSelectEach(b *testing.B) {
	doc, _ := ParseBytes(articlePage(200))
	for _, src := range benchSelectors {
		s := MustCompileSelector(src)
		b.Run(src, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for range s.All(doc.Root()) {
				}
			}
		})
	}
}

func BenchmarkCompile(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for _, s := range benchSelectors {
			if _, err := CompileSelector(s); err != nil {
				b.Fatal(err)
			}
		}
	}
}

// BenchmarkMatcher is the cascade's access pattern: one matcher, every
// element, every selector.
func BenchmarkMatcher(b *testing.B) {
	doc, _ := ParseBytes(articlePage(200))
	var elems []Node
	for n := range doc.Root().Descendants() {
		if n.IsElement() {
			elems = append(elems, n)
		}
	}
	sels := make([]*Selector, len(benchSelectors))
	for i, s := range benchSelectors {
		sels[i] = MustCompileSelector(s)
	}
	b.ReportAllocs()
	for b.Loop() {
		m := NewMatcher()
		for _, e := range elems {
			for _, s := range sels {
				m.Matches(s, e)
			}
		}
	}
}

// :has() worst cases: deep chains, wide sibling runs, and combinator chains
// that would backtrack exponentially without memoisation.
func BenchmarkHasWorstCases(b *testing.B) {
	deep, _ := ParseBytes([]byte(strings.Repeat("<div>", 5000)+"<span></span>"), WithLimits(Limits{MaxDepth: -1}))
	var sb strings.Builder
	for i := 0; i < 20000; i++ {
		fmt.Fprintf(&sb, "<i class=c%d></i>", i%5)
	}
	wide, _ := ParseBytes([]byte(sb.String()))
	for _, c := range []struct {
		name string
		doc  *Document
		sel  string
	}{
		{"deep/has-descendant", deep, "div:has(span)"},
		{"deep/has-child-chain", deep, "div:has(> div > div > span)"},
		{"deep/descendant-chain-miss", deep, strings.Repeat("div ", 20) + "em"},
		{"wide/has-later-sibling", wide, "i:has(~ .c9)"},
		{"wide/sibling-chain-miss", wide, "i.c1 ~ i.c2 ~ i.c3 ~ em"},
		{"wide/nth-child", wide, "i:nth-child(3n+1)"},
		{"wide/nth-last-of-type", wide, "i:nth-last-of-type(7)"},
	} {
		s := MustCompileSelector(c.sel)
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for range s.All(c.doc.Root()) {
				}
			}
		})
	}
}
