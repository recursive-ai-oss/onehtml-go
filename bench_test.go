package onehtml

import (
	"fmt"
	"strings"
	"testing"
)

// Pages are generated so the benchmarks need no data files: an article page
// with navigation, prose, a table, a form and a script, repeated to size.

func articlePage(sections int) []byte {
	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Benchmark page</title>
<link rel="stylesheet" href="/s.css"><style>body{margin:0}.a>b{color:red}</style></head><body>
<nav class="top"><ul>`)
	for i := 0; i < 8; i++ {
		fmt.Fprintf(&sb, `<li><a href="/p/%d" class="nav-link">Item %d</a></li>`, i, i)
	}
	sb.WriteString("</ul></nav><main>")
	for i := 0; i < sections; i++ {
		fmt.Fprintf(&sb, `<section id="s%d" class="sec"><h2>Section %d &amp; more</h2>
<p>Lorem ipsum <em>dolor</em> sit amet, <a href="https://example.com/%d?a=1&amp;b=2">consectetur</a> adipiscing elit &mdash; sed do <strong>eiusmod</strong> tempor.</p>
<p>Second paragraph with a <code>code &lt;span&gt;</code> sample and an image <img src="/i/%d.png" alt="figure %d" width="64" height="48">.</p>
<table><thead><tr><th>Name<th>Value</thead><tbody><tr><td>a<td>1<tr><td>b<td>2<tr><td>c<td>3</tbody></table>
<ul><li>one<li>two<li>three</ul>
<form action="/f" method="post"><label for="n%d">Name</label><input id="n%d" name="n" type="text" required><select name="s"><option>a<option selected>b</select><button type="submit">Go</button></form>
<!-- section %d end --></section>
`, i, i, i, i, i, i, i, i)
	}
	sb.WriteString(`</main><footer><p>&copy; 2026</p></footer><script>var x = "<b>" + 1 < 2;</script></body></html>`)
	return []byte(sb.String())
}

// messyPage is markup that leans on error recovery: misnested formatting,
// unclosed elements, foster parenting.
func messyPage(n int) []byte {
	return []byte(strings.Repeat(`<table><b><i>text<tr><td><p>cell<a href=x>link</b></i></a><div>more</table><p>para<p>para &copy &amp x<font>f</font>`, n))
}

func benchParse(b *testing.B, src []byte, opts ...ParseOption) {
	d, err := ParseBytes(src, opts...)
	if err != nil || d.Body().FirstChild().Kind() == InvalidNode {
		b.Fatalf("setup parse: %v", err)
	}
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ParseBytes(src, opts...); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParse(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("article/%dsections", n), func(b *testing.B) { benchParse(b, articlePage(n)) })
	}
	b.Run("messy", func(b *testing.B) { benchParse(b, messyPage(500)) })
	b.Run("latin1", func(b *testing.B) {
		benchParse(b, append([]byte("<meta charset=windows-1252>"), articlePage(100)...))
	})
}

func BenchmarkTokenize(b *testing.B) {
	src := articlePage(100)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		z := NewTokenizer(src)
		for {
			if _, ok := z.Next(); !ok {
				break
			}
		}
	}
}

func BenchmarkSerialize(b *testing.B) {
	src := articlePage(100)
	d, _ := ParseBytes(src)
	out := d.Root().OuterHTML()
	if len(out) < len(src)/2 {
		b.Fatal("short serialization")
	}
	b.SetBytes(int64(len(out)))
	b.ReportAllocs()
	var buf []byte
	for b.Loop() {
		buf = d.Root().AppendOuterHTML(buf[:0])
	}
}

func BenchmarkTraverse(b *testing.B) {
	d, _ := ParseBytes(articlePage(100))
	b.ReportAllocs()
	for b.Loop() {
		n := 0
		for x := range d.Nodes() {
			if x.Is("a") {
				n++
			}
		}
		if n == 0 {
			b.Fatal("no links")
		}
	}
}
