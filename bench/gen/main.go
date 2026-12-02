// Command gen writes the benchmark corpus into ../testdata. The pages are
// synthetic and deterministic (a fixed seed), so the files can be regenerated
// byte for byte with `go run ./gen` from the bench directory. They are
// released under CC0.
package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

var words = strings.Fields(`the of and to in is that for it as with was on be by at this have from or one had
not but what all were when we there can an your which their said if do will each about how up out them then she many
some so these would other into has more her two like him see time could no make than first been its who now people
my made over did down only way find use may water long little very after words called just where most know page
document element selector style value table form label input button section article header footer navigation list`)

type gen struct {
	r  *rand.Rand
	sb strings.Builder
}

func (g *gen) f(format string, a ...any) { fmt.Fprintf(&g.sb, format, a...) }

func (g *gen) sentence(n int) string {
	var parts []string
	for i := 0; i < n; i++ {
		parts = append(parts, words[g.r.Intn(len(words))])
	}
	s := strings.Join(parts, " ")
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

const css = `*,*::before,*::after{box-sizing:border-box}
html{font-size:16px}body{margin:0;font:1rem/1.6 system-ui,-apple-system,"Segoe UI",sans-serif;color:#1d2024;background:#fff}
a{color:#0b57d0;text-decoration:none}a:hover,a:focus{text-decoration:underline}a:visited{color:#6b3fa0}
img,svg{max-width:100%;height:auto}h1,h2,h3{line-height:1.2;margin:1.4em 0 .5em}h1{font-size:2rem}h2{font-size:1.5rem}h3{font-size:1.2rem}
p{margin:0 0 1em}code,pre{font-family:ui-monospace,Menlo,monospace;font-size:.9em}pre{background:#f5f6f8;padding:1em;overflow:auto;border-radius:4px}
.top{background:#10243e;color:#fff;padding:.5rem 1rem}.top ul{display:flex;gap:1rem;list-style:none;margin:0;padding:0}.top a{color:#fff}
main{max-width:60rem;margin:0 auto;padding:1rem}.sec{border-bottom:1px solid #e3e5e8;padding:1rem 0}.sec:last-child{border-bottom:0}
.sec>h2{color:#10243e}.sec p em{font-style:italic;color:#444}.sec p strong{font-weight:700}
table{border-collapse:collapse;width:100%;margin:1em 0}th,td{padding:.35rem .6rem;border:1px solid #d0d4d9;text-align:left}
tbody tr:nth-child(odd){background:#f8f9fa}thead th{background:#eef0f3}
form{display:grid;gap:.5rem;max-width:24rem}label{font-weight:600}input[type=text],input[type=email],select{padding:.4rem;border:1px solid #8a9099;border-radius:3px}
input:focus,select:focus,button:focus{outline:2px solid #0b57d0;outline-offset:2px}button{background:#0b57d0;color:#fff;border:0;padding:.5rem 1rem;border-radius:3px}
button:hover{background:#0a47a8}button[disabled]{opacity:.5}
.card{border:1px solid #d0d4d9;border-radius:6px;padding:.75rem;background:#fff}.card:hover{box-shadow:0 2px 6px rgba(0,0,0,.15)}
.card h3{margin-top:0}.card .price{font-weight:700;color:#0a6b2d}.card .badge{background:#fde8e8;color:#9b1c1c;padding:0 .4rem;border-radius:3px}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(14rem,1fr));gap:1rem}
.muted{color:#5f6670}.small{font-size:.85rem}.sr-only{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0,0,0,0)}
footer{border-top:1px solid #e3e5e8;padding:1rem;text-align:center;color:#5f6670}
@media (max-width:40rem){main{padding:.5rem}.top ul{flex-direction:column}.grid{grid-template-columns:1fr}}
@media (prefers-color-scheme:dark){body{background:#12151a;color:#e6e8eb}a{color:#8ab4f8}.card{background:#1b1f26;border-color:#394049}}
@supports (display:grid){.sec{display:block}}
`

func (g *gen) head(title string) {
	g.f(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
<link rel="icon" href="/favicon.ico">
<style>
%s</style>
</head>
<body>
<a class="sr-only" href="#main">Skip to content</a>
<header><nav class="top" aria-label="Main"><ul>`, title, css)
	for i, n := range []string{"Home", "Articles", "Products", "Docs", "About", "Contact"} {
		g.f(`<li><a href="/%s" class="nav-link"%s>%s</a></li>`, strings.ToLower(n), map[bool]string{true: ` aria-current="page"`, false: ""}[i == 0], n)
	}
	g.f("</ul></nav></header>\n<main id=\"main\">\n")
}

func (g *gen) foot() {
	g.f(`</main>
<footer><p>&copy; 2026 Example Corp. <a href="/privacy">Privacy</a> &middot; <a href="/terms">Terms</a></p></footer>
<script>window.dataLayer=window.dataLayer||[];function gtag(){dataLayer.push(arguments)}if(1<2&&3>2){gtag('js',new Date())}</script>
</body>
</html>
`)
}

// article is prose-heavy: headings, paragraphs with inline markup, lists, a
// table and a form per section.
func article(seed int64, sections int) string {
	g := &gen{r: rand.New(rand.NewSource(seed))}
	g.head("Article")
	for i := 0; i < sections; i++ {
		g.f(`<section id="s%d" class="sec"><h2>Section %d &amp; more</h2>
<p>%s <em>%s</em> %s <a href="https://example.com/a/%d?x=1&amp;y=2">%s</a> %s <strong>%s</strong>.</p>
<p>%s <code>a &lt; b</code> %s <img src="/i/%d.png" alt="Figure %d" width="64" height="48"> %s</p>
<table><thead><tr><th>Name<th>Value<th>Note</thead><tbody><tr><td>a<td>1<td>%s<tr><td>b<td>2<td>%s<tr><td>c<td>3<td>%s</tbody></table>
<ul><li>%s<li>%s<li>%s</ul>
<form action="/f" method="post"><label for="n%d">Name</label><input id="n%d" name="n" type="text" required><label for="e%d">Email</label><input id="e%d" name="e" type="email" autocomplete="email"><select name="s" aria-label="Choice"><option>a<option selected>b<option>c</select><button type="submit">Send</button></form>
<!-- end of section %d -->
</section>
`, i, i, g.sentence(8), g.sentence(2), g.sentence(10), i, g.sentence(2), g.sentence(6), g.sentence(1),
			g.sentence(9), g.sentence(5), i, i, g.sentence(7),
			g.sentence(2), g.sentence(2), g.sentence(2), g.sentence(3), g.sentence(3), g.sentence(3),
			i, i, i, i, i)
	}
	g.foot()
	return g.sb.String()
}

// listing is attribute-heavy: product cards with many attributes, images,
// data attributes and inline SVG icons.
func listing(seed int64, cards int) string {
	g := &gen{r: rand.New(rand.NewSource(seed))}
	g.head("Products")
	g.f(`<h1>Products</h1><div class="grid" role="list">` + "\n")
	for i := 0; i < cards; i++ {
		g.f(`<article class="card%s" role="listitem" data-id="%d" data-sku="SKU-%05d" data-category="%s" itemscope itemtype="https://schema.org/Product">
<a href="/p/%d" title="%s"><img src="/img/%d.jpg" srcset="/img/%d.jpg 1x, /img/%d@2x.jpg 2x" alt="%s" loading="lazy" width="224" height="168"></a>
<h3 itemprop="name"><a href="/p/%d">%s</a></h3>
<p class="muted small">%s</p>
<p><span class="price" itemprop="price">$%d.%02d</span>%s</p>
<button type="button" class="add" data-id="%d" aria-label="Add %s to cart"><svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true" focusable="false"><path d="M2 2h2l2 8h7l1-6H5" fill="none" stroke="currentColor" stroke-width="1.5"/><circle cx="7" cy="13" r="1"/><circle cx="12" cy="13" r="1"/></svg> Add</button>
</article>
`, map[bool]string{true: " featured", false: ""}[i%7 == 0], i, i, words[g.r.Intn(len(words))], i, g.sentence(3), i, i, i, g.sentence(3), i, g.sentence(3), g.sentence(8),
			g.r.Intn(500), g.r.Intn(100), map[bool]string{true: ` <span class="badge">Sale</span>`, false: ""}[i%5 == 0], i, g.sentence(2))
	}
	g.f("</div>\n")
	g.foot()
	return g.sb.String()
}

// docs is a reference page: deep headings, definition lists, code blocks,
// wide tables and entities.
func docs(seed int64, entries int) string {
	g := &gen{r: rand.New(rand.NewSource(seed))}
	g.head("Reference")
	for i := 0; i < entries; i++ {
		g.f(`<section id="api-%d" class="sec"><h2><code>func%d(a, b int) (int, error)</code></h2>
<p>%s See <a href="#api-%d">func%d</a> and <a href="https://example.org/spec#%d">the specification</a>.</p>
<h3>Parameters</h3>
<dl><dt><code>a</code><dd>%s<dt><code>b</code><dd>%s</dl>
<h3>Example</h3>
<pre><code class="language-go">x, err := func%d(1, 2)
if err != nil {
	return fmt.Errorf(&quot;func%d: %%w&quot;, err)
}
for i := 0; i &lt; x &amp;&amp; i &gt; -1; i++ { fmt.Println(i) }
</code></pre>
<table><caption>Results</caption><thead><tr><th scope="col">Input<th scope="col">Output<th scope="col">Error</thead>
<tbody><tr><td>0<td>0<td>nil<tr><td>1<td>%d<td>nil<tr><td>-1<td>0<td>&quot;negative&quot;</tbody></table>
<blockquote><p>%s</p></blockquote>
<ol><li>%s<li>%s<ul><li>%s<li>%s</ul></ol>
</section>
`, i, i, g.sentence(14), (i+1)%entries, (i+1)%entries, i, g.sentence(6), g.sentence(6), i, i, i, g.sentence(12), g.sentence(4), g.sentence(4), g.sentence(3), g.sentence(3))
	}
	g.foot()
	return g.sb.String()
}

// messy leans on error recovery: unclosed elements, misnested formatting,
// foster parenting, bare ampersands. It is the kind of markup old CMS output
// contains.
func messy(seed int64, n int) string {
	g := &gen{r: rand.New(rand.NewSource(seed))}
	g.f("<html><head><title>Legacy</title><body bgcolor=white>\n")
	for i := 0; i < n; i++ {
		g.f(`<table width=100%% border=0><tr><td><b>%s<i>%s</b></i><p>%s<a href=/x/%d>link</a><td><font size=2>%s &copy %d &amp x<br>
<ul><li>%s<li>%s</ul><div align=center><center>%s</div></center>
</table><p>%s<p>%s
`, g.sentence(3), g.sentence(2), g.sentence(8), i, g.sentence(4), i, g.sentence(2), g.sentence(2), g.sentence(5), g.sentence(6), g.sentence(6))
	}
	return g.sb.String()
}

func main() {
	files := map[string]string{
		"article-s.html": article(1, 12),
		"article-m.html": article(2, 150),
		"article-l.html": article(3, 900),
		"listing-m.html": listing(4, 220),
		"docs-m.html":    docs(5, 155),
		"messy-m.html":   messy(6, 600),
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join("testdata", name), []byte(body), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%-16s %7d bytes\n", name, len(body))
	}
}
