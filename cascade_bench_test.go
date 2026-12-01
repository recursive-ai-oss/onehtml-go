package onehtml

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml/internal/style"
)

// A few sheets of the kind a real page links: a reset, a layout sheet with
// layers and media queries, and a component sheet with nesting.
func benchSheets() (map[string]string, string) {
	var sb strings.Builder
	sb.WriteString("*,*::before,*::after{box-sizing:border-box}body{margin:0;font:16px/1.5 system-ui,sans-serif;color:#222}a{color:#06c;text-decoration:none}a:hover{text-decoration:underline}img{max-width:100%}\n")
	layout := `@layer base,components,utilities;
@layer base{ main{max-width:960px;margin:0 auto;padding:1rem} h2{font-size:1.5rem;margin:1.5rem 0 .5rem} p{margin:0 0 1rem} table{border-collapse:collapse;width:100%} td,th{padding:.25rem .5rem;border:1px solid #ccc} }
@layer components{ .sec{border-bottom:1px solid #eee;padding:1rem 0} .nav-link{padding:.25rem .5rem;color:#333} .nav-link:hover{background:#eee} form label{display:block;font-weight:600} input[type=text]{border:1px solid #999;padding:.25rem} button{background:#06c;color:#fff;border:0;padding:.4rem .8rem} }
@layer utilities{ .top ul{display:flex;gap:1rem;list-style:none;padding:0} }
@media (max-width: 600px){ main{padding:.5rem} .top ul{flex-direction:column} }
@media (prefers-color-scheme: dark){ body{background:#111;color:#eee} a{color:#8cf} }
@supports (display:grid){ .sec{display:grid;gap:.5rem} }
`
	comp := `.sec{ & h2{color:#036} & p{ & em{font-style:italic} & code{font-family:monospace;background:#f4f4f4} } &:nth-child(odd){background:#fafafa} }
footer p{font-size:.8rem;color:#666} ul li{margin:.1rem 0} ul{padding-left:1.2rem}
`
	return map[string]string{
		"https://e.com/reset.css": sb.String(), "https://e.com/layout.css": layout, "https://e.com/comp.css": comp,
	}, `<link rel=stylesheet href="https://e.com/reset.css"><link rel=stylesheet href="https://e.com/layout.css"><link rel=stylesheet href="https://e.com/comp.css">`
}

func benchStyleDoc(b *testing.B) (*Document, []StyleOption, int) {
	sheets, links := benchSheets()
	page := string(articlePage(200))
	page = strings.Replace(page, `<link rel="stylesheet" href="/s.css">`, links, 1)
	d, err := ParseBytes([]byte(page))
	if err != nil {
		b.Fatal(err)
	}
	n := 0
	for x := range d.Root().Descendants() {
		if x.IsElement() {
			n++
		}
	}
	return d, []StyleOption{WithStylesheets(sheets)}, n
}

// BenchmarkCascadeGather is the cost of reading the style sources: parsing
// the sheets and building the rule index.
func BenchmarkCascadeGather(b *testing.B) {
	d, opts, _ := benchStyleDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		d.Style(StyleContext{}, opts...)
	}
}

// BenchmarkCascadeAll gathers the sources and computes the style of every element.
func BenchmarkCascadeAll(b *testing.B) {
	d, opts, n := benchStyleDoc(b)
	check := d.Style(StyleContext{}, opts...)
	if len(check.Diagnostics()) != 0 {
		b.Fatalf("diagnostics: %v", check.Diagnostics())
	}
	if c := check.ComputedStyle(d.Body()); c == nil {
		b.Fatal("no style")
	}
	b.ReportAllocs()
	for b.Loop() {
		st := d.Style(StyleContext{}, opts...)
		for x := range d.Root().Descendants() {
			if x.IsElement() {
				st.ComputedStyle(x)
			}
		}
	}
	b.ReportMetric(float64(n), "elements")
}

// BenchmarkCascadeComputeOnly leaves out the gathering: the cost per element
// of matching and computing, with a cold style table each time.
func BenchmarkCascadeComputeOnly(b *testing.B) {
	d, opts, n := benchStyleDoc(b)
	base := d.Style(StyleContext{}, opts...)
	b.ReportAllocs()
	for b.Loop() {
		st := newStyles(d, StyleContext{}, &engine{
			env: base.eng.env, sheets: base.eng.sheets, sets: base.eng.sets, author: base.eng.author,
			inline: map[string][]*style.Declaration{}, hints: map[string]*style.Declaration{},
			table: style.NewTable(nil),
		})
		for x := range d.Root().Descendants() {
			if x.IsElement() {
				st.ComputedStyle(x)
			}
		}
	}
	b.ReportMetric(float64(n), "elements")
}

// BenchmarkCascadeHover is the cost of a new interaction state: the rules are
// shared and elements are computed again.
func BenchmarkCascadeHover(b *testing.B) {
	d, opts, _ := benchStyleDoc(b)
	base := d.Style(StyleContext{}, opts...)
	target := d.Body()
	b.ReportAllocs()
	for b.Loop() {
		v := base.WithContext(StyleContext{Hover: target})
		for x := range d.Root().Descendants() {
			if x.IsElement() {
				v.ComputedStyle(x)
			}
		}
	}
}
