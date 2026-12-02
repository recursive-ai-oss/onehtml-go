package onehtml

import (
	"bytes"
	"strings"
	"testing"
)

func TestSerialize(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"text escaping", "<p>a&amp;b&lt;c&gt;d\u00a0e\"", "<p>a&amp;b&lt;c&gt;d&nbsp;e\"</p>"},
		{"attribute escaping", `<a title='"x" & <y>&nbsp;'>`, `<a title="&quot;x&quot; &amp; &lt;y&gt;&nbsp;"></a>`},
		{"valueless attribute", "<input disabled>", `<input disabled="">`},
		{"void elements", "<br><img src=x><hr>t", `<br><img src="x"><hr>t`},
		{"raw text", "<script>if(a<b&&c>d){}</script><style>a>b{}</style>", "<script>if(a<b&&c>d){}</script><style>a>b{}</style>"},
		{"xmp and iframe", "<xmp><b></xmp><iframe><i></iframe>", "<xmp><b></xmp><iframe><i></iframe>"},
		{"textarea escapes", "<textarea>a<b>&amp;</textarea>", "<textarea>a&lt;b&gt;&amp;</textarea>"},
		{"comment", "<!--a--b-->", "<!--a--b-->"},
		{"template content", "<template><p>x</p><td>y</template>", "<template><p>x</p>y</template>"},
		{"nested template", "<template><template><b>x</template></template>", "<template><template><b>x</b></template></template>"},
		{"svg names", "<svg viewBox='0 0 1 1'><linearGradient/><foreignObject><p>x</foreignObject></svg>",
			`<svg viewBox="0 0 1 1"><linearGradient></linearGradient><foreignObject><p>x</p></foreignObject></svg>`},
		{"foreign attributes", "<svg><a xlink:href=u xml:lang=en xmlns:xlink=v></a></svg>",
			`<svg><a xlink:href="u" xml:lang="en" xmlns:xlink="v"></a></svg>`},
		{"adoption agency", "<b><i>x</b>y</i>", "<b><i>x</i></b><i>y</i>"},
		{"table foster parenting", "<table>a<tr><td>b</table>", "a<table><tbody><tr><td>b</td></tr></tbody></table>"},
	}
	for _, c := range cases {
		d, _ := ParseFragmentBytes([]byte(c.in), FragmentContext{Namespace: HTML, Name: "body"})
		if got := d.Root().InnerHTML(); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestSerializeDocumentAndNodes(t *testing.T) {
	d := mustParse(t, "<!DOCTYPE html><title>t</title><p class=a>x<br></p>", utf8)
	const want = `<!DOCTYPE html><html><head><title>t</title></head><body><p class="a">x<br></p></body></html>`
	if got := d.Root().OuterHTML(); got != want {
		t.Fatalf("document: %q", got)
	}
	if got := d.Root().InnerHTML(); got != want {
		t.Fatalf("document inner: %q", got)
	}
	p := d.Body().FirstChild()
	if got := p.OuterHTML(); got != `<p class="a">x<br></p>` {
		t.Fatalf("outer %q", got)
	}
	if got := p.InnerHTML(); got != "x<br>" {
		t.Fatalf("inner %q", got)
	}
	br := p.LastChild()
	if br.OuterHTML() != "<br>" || br.InnerHTML() != "" {
		t.Fatalf("void: %q %q", br.OuterHTML(), br.InnerHTML())
	}
	if got := p.FirstChild().OuterHTML(); got != "x" {
		t.Fatalf("text node %q", got)
	}
	var buf bytes.Buffer
	if err := p.WriteHTML(&buf); err != nil || buf.String() != p.OuterHTML() {
		t.Fatalf("WriteHTML %q %v", buf.String(), err)
	}
	pre := []byte("pre:")
	if got := string(p.AppendInnerHTML(pre)); got != "pre:x<br>" {
		t.Fatalf("AppendInnerHTML %q", got)
	}
	// The template element's contents stand in for its children.
	td := mustParse(t, "<template><i>x</i></template>").Head().FirstChild()
	if td.InnerHTML() != "<i>x</i>" || td.TemplateContent().Kind() != FragmentNode {
		t.Fatalf("template: %q", td.InnerHTML())
	}
}

func TestSerializeNoscriptFollowsScripting(t *testing.T) {
	const src = "<body><noscript><b>&amp;</b></noscript>"
	if got := mustParse(t, src).Body().InnerHTML(); got != "<noscript><b>&amp;</b></noscript>" {
		t.Fatalf("off: %q", got)
	}
	// With scripting the content is a text node of raw text "<b>&amp;</b>",
	// written back unescaped.
	if got := mustParse(t, src, WithScripting(true)).Body().InnerHTML(); got != "<noscript><b>&amp;</b></noscript>" {
		t.Fatalf("on: %q", got)
	}
	// The same text under a div is escaped.
	d := mustParse(t, "<body><noscript><b>x</b></noscript>", WithScripting(true))
	if d.Body().FirstChild().FirstChild().Data() != "<b>x</b>" {
		t.Fatal("noscript text")
	}
}

type writeFail struct{}

func (writeFail) Write([]byte) (int, error) { return 0, errTest }

var errTest = &InternalError{Value: "write failed"}

func TestWriteHTMLReportsError(t *testing.T) {
	d := mustParse(t, "<p>x")
	if err := d.Body().WriteHTML(writeFail{}); err != errTest {
		t.Fatalf("err = %v", err)
	}
}

// roundTripCorpus is markup whose serialization parses back to the same
// tree. (The standard notes that some trees cannot round trip, for example
// nested forms; none of those are here.)
var utf8 = WithEncoding("utf-8")

var roundTripCorpus = []string{
	"<p>one<p>two",
	"<ul><li>a<li>b<ul><li>c</ul></ul>",
	"<table><caption>c<colgroup><col><tr><td>1<th>2<tr><td>3</table>",
	"<b>1<p>2</b>3</p>",
	"<a href=x>1<a href=y>2</a></a>",
	"<select><option>a<optgroup label=g><option>b</select>",
	"<svg width=1><circle r=2 /><foreignObject><div>x</div></foreignObject></svg>",
	"<math><mi>x</mi><annotation-xml encoding='text/html'><p>y</p></annotation-xml></math>",
	"<template><tr><td>x</template>",
	"<pre>\nx</pre><textarea>\ny</textarea>",
	"<!--c--><p>&amp;&lt;&gt;&quot;&nbsp;&copy;</p>",
	"<dl><dt>a<dd>b<dt>c</dl>",
	"<h1>a<h2>b</h1>c",
	"<ruby>a<rt>b<rp>c</ruby>",
	"<script>var a='</';</script><style>p>a{}</style>",
	"<button><button>x",
	"<nobr>a<nobr>b",
	"<frameset><frame src=a></frameset>",
	"<image src=x><isindex>",
	"<p a=1 a=2 b='\"' c=\"'\">",
}

func TestSerializeRoundTrip(t *testing.T) {
	ctxs := []FragmentContext{{Namespace: HTML, Name: "body"}, {Namespace: HTML, Name: "div"}, {Namespace: HTML, Name: "table"}, {Namespace: HTML, Name: "tr"}, {Namespace: HTML, Name: "select"}, {Namespace: HTML, Name: "template"}}
	for _, in := range roundTripCorpus {
		d := mustParse(t, in, utf8)
		s1 := d.Root().OuterHTML()
		d2 := mustParse(t, s1, utf8)
		if s2 := d2.Root().OuterHTML(); s2 != s1 {
			t.Errorf("document %q:\n first  %q\n second %q", in, s1, s2)
		}
		if dump(d.Root()) != dump(d2.Root()) {
			t.Errorf("document %q: trees differ after reparse\n%s\n%s", in, dump(d.Root()), dump(d2.Root()))
		}
		for _, c := range ctxs {
			f, err := ParseFragmentBytes([]byte(in), c)
			if err != nil {
				t.Fatal(err)
			}
			f1 := f.Root().InnerHTML()
			g, _ := ParseFragmentBytes([]byte(f1), c)
			if f2 := g.Root().InnerHTML(); f2 != f1 {
				t.Errorf("fragment ctx %s %q:\n first  %q\n second %q", c.Name, in, f1, f2)
			}
		}
	}
}

// dump renders a tree compactly, for comparing structure.
func dump(n Node) string {
	var sb strings.Builder
	depth := 0
	var walk func(Node)
	walk = func(n Node) { // test helper only; corpus is shallow
		for c := range n.Children() {
			sb.WriteString(strings.Repeat(" ", depth))
			sb.WriteString(c.Kind().String() + " " + c.Name() + " " + c.Namespace().String())
			if k := c.Kind(); k == TextNode || k == CommentNode {
				sb.WriteString(" " + c.Data())
			}
			for a := range c.Attrs() {
				sb.WriteString(" " + a.Name() + "=" + a.Value())
			}
			sb.WriteString("\n")
			depth++
			walk(c)
			if t := c.TemplateContent(); t.Valid() {
				walk(t)
			}
			depth--
		}
	}
	walk(n)
	return sb.String()
}
