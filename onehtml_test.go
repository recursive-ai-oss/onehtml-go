package onehtml

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func mustParse(t testing.TB, s string, opts ...ParseOption) *Document {
	t.Helper()
	d, err := ParseBytes([]byte(s), opts...)
	if err != nil {
		t.Fatalf("ParseBytes(%q): %v", s, err)
	}
	return d
}

func TestParseStructure(t *testing.T) {
	d := mustParse(t, "<!DOCTYPE html><title>T</title><p id=a class='b c'>x<!--c--><br>y")
	if d.QuirksMode() != NoQuirks || d.IsFragment() || d.Encoding() != "windows-1252" {
		t.Fatalf("quirks=%v frag=%v enc=%s", d.QuirksMode(), d.IsFragment(), d.Encoding())
	}
	if dt, ok := d.Doctype().Doctype(); !ok || dt.Name != "html" {
		t.Fatalf("doctype = %+v %v", dt, ok)
	}
	if !d.Head().Valid() || !d.Body().Valid() || !d.DocumentElement().Is("html") {
		t.Fatal("html/head/body missing")
	}
	p := d.Body().FirstChild()
	if !p.Is("p") || p.Namespace() != HTML || p.AttrCount() != 2 {
		t.Fatalf("p = %s attrs %d", p.Name(), p.AttrCount())
	}
	if v, ok := p.Get("CLASS"); !ok || v != "b c" {
		t.Fatalf("Get(CLASS) = %q %v", v, ok)
	}
	if p.Has("nope") {
		t.Fatal("Has(nope)")
	}
	var kinds []string
	for c := range p.Children() {
		kinds = append(kinds, c.Kind().String())
	}
	if got := strings.Join(kinds, ","); got != "text,comment,element,text" {
		t.Fatalf("children = %s", got)
	}
	if got := p.TextContent(); got != "xy" {
		t.Fatalf("TextContent = %q", got)
	}
	if got := p.LastChild().PrevSibling().Name(); got != "br" {
		t.Fatalf("PrevSibling = %q", got)
	}
	var anc []string
	for a := range p.Ancestors() {
		anc = append(anc, a.Kind().String())
	}
	if got := strings.Join(anc, ","); got != "element,element,document" {
		t.Fatalf("ancestors = %s", got)
	}
}

func TestQuirks(t *testing.T) {
	if q := mustParse(t, "<p>").QuirksMode(); q != Quirks {
		t.Fatalf("no doctype: %v", q)
	}
	if q := mustParse(t, `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "x"><p>`).QuirksMode(); q != LimitedQuirks {
		t.Fatalf("xhtml transitional: %v", q)
	}
}

func TestZeroNodeIsSafe(t *testing.T) {
	var n Node
	if n.Valid() || n.Name() != "" || n.Parent().Valid() || n.TextContent() != "" ||
		n.OuterHTML() != "" || n.AttrCount() != 0 || n.Span().Valid() || n.Kind() != InvalidNode {
		t.Fatal("zero node misbehaves")
	}
	for range n.Children() {
		t.Fatal("children of zero node")
	}
}

func TestScriptingFlag(t *testing.T) {
	const src = "<body><noscript><b>x</b></noscript>"
	off := mustParse(t, src, WithScripting(false))
	on := mustParse(t, src, WithScripting(true))
	nsOff := off.Body().FirstChild()
	nsOn := on.Body().FirstChild()
	if nsOff.Name() != "noscript" || nsOn.Name() != "noscript" {
		t.Fatalf("noscript placement: %q %q", nsOff.Name(), nsOn.Name())
	}
	if !on.Scripting() || off.Scripting() {
		t.Fatal("Scripting()")
	}
	// Without scripting, the content is markup; with it, a text node.
	if c := nsOn.FirstChild(); c.Kind() != TextNode || c.Data() != "<b>x</b>" {
		t.Fatalf("scripting on: first child %v %q", c.Kind(), c.Data())
	}
	if c := nsOff.FirstChild(); c.Kind() != ElementNode {
		t.Fatalf("scripting off: first child %v", c.Kind())
	}
}

func TestParseReader(t *testing.T) {
	d, err := Parse(iotestOneByte(strings.NewReader("<p>ok")))
	if err != nil || d.Body().TextContent() != "ok" {
		t.Fatalf("%v %v", d, err)
	}
	boom := errors.New("boom")
	if _, err := Parse(io.MultiReader(strings.NewReader("<p>"), errReader{boom})); !errors.Is(err, boom) {
		t.Fatalf("reader error not returned: %v", err)
	}
}

type errReader struct{ err error }

func (e errReader) Read([]byte) (int, error) { return 0, e.err }

type oneByte struct{ r io.Reader }

func (o oneByte) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return o.r.Read(p[:1])
}
func iotestOneByte(r io.Reader) io.Reader { return oneByte{r} }

// Limits.

func TestLimitDepth(t *testing.T) {
	deep := strings.Repeat("<div>", 5000)
	_, err := ParseBytes([]byte(deep))
	var le *LimitError
	if !errors.Is(err, ErrLimit) || !errors.As(err, &le) || le.Limit != "depth" || le.Max != 1024 {
		t.Fatalf("default depth: %v", err)
	}
	if _, err := ParseBytes([]byte(deep), WithLimits(Limits{MaxDepth: -1})); err != nil {
		t.Fatalf("unlimited depth: %v", err)
	}
	if _, err := ParseBytes([]byte("<a><b>"), WithLimits(Limits{MaxDepth: 4})); err != nil {
		t.Fatalf("within depth: %v", err)
	}
}

func TestLimitDeepTreeDoesNotRecurse(t *testing.T) {
	// 200k nested elements: tree building, traversal and serialization must
	// all work from explicit stacks.
	const n = 200000
	src := strings.Repeat("<div>", n)
	d, err := ParseBytes([]byte(src), WithLimits(Limits{MaxDepth: -1, MaxNodes: -1}))
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for range d.Nodes() {
		count++
	}
	if count < n {
		t.Fatalf("nodes = %d", count)
	}
	if got := len(d.Body().OuterHTML()); got < n*11 {
		t.Fatalf("outer html too short: %d", got)
	}
	if got := len(d.Body().TextContent()); got != 0 {
		t.Fatal(got)
	}
}

func TestLimitFormattingElements(t *testing.T) {
	// Reconstructing formatting elements around block starts makes each <p>
	// copy the open <b> elements: the list must be bounded.
	_, err := ParseBytes([]byte(strings.Repeat("<b>", 5000)))
	if !errors.Is(err, ErrLimit) {
		t.Fatalf("err = %v", err)
	}
}

func TestLimitAttributes(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("<p")
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&sb, " a%d", i)
	}
	sb.WriteString(">")
	src := sb.String()
	_, err := ParseBytes([]byte(src), WithLimits(Limits{MaxAttributes: 50}))
	var le *LimitError
	if !errors.As(err, &le) || le.Limit != "attributes" || le.Max != 50 {
		t.Fatalf("err = %v", err)
	}
	if d, err := ParseBytes([]byte(src)); err != nil || d.Body().FirstChild().AttrCount() != 100 {
		t.Fatalf("default: %v", err)
	}
}

func TestLimitNodes(t *testing.T) {
	src := strings.Repeat("<i></i>", 10000)
	_, err := ParseBytes([]byte(src), WithLimits(Limits{MaxNodes: 1000}))
	var le *LimitError
	if !errors.As(err, &le) || le.Limit != "nodes" {
		t.Fatalf("err = %v", err)
	}
}

func TestLimitInput(t *testing.T) {
	lim := WithLimits(Limits{MaxInputBytes: 10})
	if _, err := ParseBytes([]byte("0123456789"), lim); err != nil {
		t.Fatalf("at the limit: %v", err)
	}
	_, err := ParseBytes([]byte("01234567890"), lim)
	var le *LimitError
	if !errors.As(err, &le) || le.Limit != "input size" || le.Max != 10 {
		t.Fatalf("bytes: %v", err)
	}
	if _, err := ParseFragmentBytes([]byte("01234567890"), FragmentContext{Name: "div"}, lim); !errors.Is(err, ErrLimit) {
		t.Fatalf("fragment bytes: %v", err)
	}
	// An endless reader is cut off at the limit instead of being read.
	cr := &countReader{}
	if _, err := Parse(cr, lim); !errors.Is(err, ErrLimit) {
		t.Fatalf("reader: %v", err)
	}
	if cr.n > 1<<16 {
		t.Fatalf("read %d bytes past a 10 byte limit", cr.n)
	}
}

type countReader struct{ n int }

func (c *countReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'a'
	}
	c.n += len(p)
	return len(p), nil
}

func TestErrorLimit(t *testing.T) {
	src := strings.Repeat("</x>", 50)
	d := mustParse(t, src, WithLimits(Limits{MaxErrors: 5}))
	if len(d.Errors()) != 5 || d.ErrorCount() <= 5 {
		t.Fatalf("kept %d counted %d", len(d.Errors()), d.ErrorCount())
	}
	if e := d.Errors()[0]; e.Error() == "" || e.String() == "" {
		t.Fatal("empty error text")
	}
}

func TestLimitErrorText(t *testing.T) {
	e := &LimitError{"depth", 3}
	if e.Error() != "onehtml: depth limit of 3 exceeded" || !errors.Is(e, ErrLimit) || errors.Is(e, io.EOF) {
		t.Fatal(e.Error())
	}
}

// Source spans.

func TestSpans(t *testing.T) {
	src := "<!DOCTYPE html><div id=\"a\" data-x='1' hidden>t<b>b</b></div><p>open"
	d := mustParse(t, src)
	b := []byte(src)
	cut := func(s Span) string {
		if !s.Valid() {
			return "<none>"
		}
		return string(b[s.Start:s.End])
	}
	div := d.Body().FirstChild()
	if got := cut(div.Span()); got != `<div id="a" data-x='1' hidden>t<b>b</b></div>` {
		t.Fatalf("div span %q", got)
	}
	if got := cut(div.StartTagSpan()); got != `<div id="a" data-x='1' hidden>` {
		t.Fatalf("start tag %q", got)
	}
	if got := cut(div.EndTagSpan()); got != `</div>` {
		t.Fatalf("end tag %q", got)
	}
	want := []struct {
		name, attr, val string
		quote           byte
		hasVal          bool
	}{
		{"id", `id="a"`, "a", '"', true},
		{"data-x", `data-x='1'`, "1", '\'', true},
		{"hidden", "hidden", "", 0, false},
	}
	i := 0
	for a := range div.Attrs() {
		w := want[i]
		i++
		if a.Name() != w.name || cut(a.Span()) != w.attr || a.Value() != w.val || a.Quote() != w.quote || a.HasValue() != w.hasVal {
			t.Fatalf("attr %d: %s %q %q %c %v", i, a.Name(), cut(a.Span()), a.Value(), a.Quote(), a.HasValue())
		}
		if w.hasVal && cut(a.ValueSpan()) != w.val {
			t.Fatalf("value span %q", cut(a.ValueSpan()))
		}
	}
	text := div.FirstChild()
	if text.Kind() != TextNode || cut(text.Span()) != "t" {
		t.Fatalf("text span %q", cut(text.Span()))
	}
	// An element still open at the end of input spans to the end.
	p := div.NextSibling()
	if got := cut(p.Span()); got != "<p>open" {
		t.Fatalf("open p span %q", got)
	}
	if p.EndTagSpan().Valid() {
		t.Fatal("p has no end tag")
	}
	if got := cut(d.Doctype().Span()); got != "<!DOCTYPE html>" {
		t.Fatalf("doctype span %q", got)
	}
	// Implied elements have no source.
	if h := d.Head(); !h.Synthetic() || h.Span().Valid() {
		t.Fatalf("head synthetic=%v span=%v", h.Synthetic(), h.Span())
	}
	if div.Synthetic() {
		t.Fatal("div is not synthetic")
	}
}

func TestSpansSurviveDecoding(t *testing.T) {
	// Spans are offsets in the original bytes even when decoding changes
	// lengths: here each é is two bytes in UTF-8 but one in windows-1252.
	src := []byte("<p>\xe9\xe9</p><i>x</i>")
	d, err := ParseBytes(src, WithEncoding("windows-1252"))
	if err != nil {
		t.Fatal(err)
	}
	i := d.Body().FirstChild().NextSibling()
	if !i.Is("i") {
		t.Fatal(i.Name())
	}
	if sp := i.Span(); string(src[sp.Start:sp.End]) != "<i>x</i>" {
		t.Fatalf("span %v", sp)
	}
	if d.Body().FirstChild().TextContent() != "éé" {
		t.Fatalf("text %q", d.Body().FirstChild().TextContent())
	}
	if !bytes.Equal(d.Source(), src) {
		t.Fatal("Source() differs from input")
	}
	if got := d.SourceOffset(strings.Index(string(d.Text()), "<i>")); got != 9 {
		t.Fatalf("SourceOffset = %d", got)
	}
}

// Encodings.

func TestEncodingRestart(t *testing.T) {
	// The meta is past the first 1024 bytes the prescan reads, so the parse
	// starts as UTF-8... then restarts when the meta is seen.
	pad := strings.Repeat(" ", 1100)
	src := []byte("<!DOCTYPE html><title>t</title>" + pad + "<meta charset=windows-1251><p>\xe0\xe1")
	d, err := ParseBytes(src)
	if err != nil {
		t.Fatal(err)
	}
	if d.Encoding() != "windows-1251" {
		t.Fatalf("encoding %s", d.Encoding())
	}
	if got := d.Body().TextContent(); got != "аб" {
		t.Fatalf("text %q", got)
	}
	// A meta within the prescan window needs no restart.
	d2, _ := ParseBytes([]byte("<meta charset=windows-1251><p>\xe0"))
	if d2.Encoding() != "windows-1251" || d2.Body().TextContent() != "а" {
		t.Fatalf("prescan: %s %q", d2.Encoding(), d2.Body().TextContent())
	}
}

func TestEncodingPrecedence(t *testing.T) {
	// A transport label is certain: a meta cannot override it.
	d, _ := ParseBytes([]byte("<meta charset=windows-1251><p>\xe9"), WithEncoding("iso-8859-1"))
	if d.Encoding() != "windows-1252" || d.Body().TextContent() != "é" {
		t.Fatalf("%s %q", d.Encoding(), d.Body().TextContent())
	}
	// A byte order mark beats the transport label.
	d, _ = ParseBytes([]byte("\xef\xbb\xbf<p>\xc3\xa9"), WithEncoding("windows-1252"))
	if d.Encoding() != "UTF-8" || d.Body().TextContent() != "é" {
		t.Fatalf("%s %q", d.Encoding(), d.Body().TextContent())
	}
	// UTF-16LE BOM.
	d, _ = ParseBytes([]byte("\xff\xfe<\x00p\x00>\x00\xe9\x00"))
	if d.Encoding() != "UTF-16LE" || d.Body().TextContent() != "é" {
		t.Fatalf("%s %q", d.Encoding(), d.Body().TextContent())
	}
	// An unknown label is ignored.
	d, _ = ParseBytes([]byte("<p>x"), WithEncoding("no-such-encoding"))
	if d.Encoding() != "windows-1252" {
		t.Fatal(d.Encoding())
	}
}

func TestInvalidUTF8BecomesReplacement(t *testing.T) {
	d := mustParse(t, "<p>a\xffb", WithEncoding("utf-8"))
	if got := d.Body().TextContent(); got != "a\uFFFDb" {
		t.Fatalf("%q", got)
	}
}

// Fragments.

func TestFragments(t *testing.T) {
	cases := []struct {
		ns          Namespace
		ctx, in, rs string
	}{
		{HTML, "tr", "<td>1<td>2", "<td>1</td><td>2</td>"},
		{HTML, "tbody", "<tr><td>x", "<tr><td>x</td></tr>"},
		{HTML, "div", "<td>x", "x"}, // td outside a table is ignored
		{HTML, "table", "<tr><td>x", "<tbody><tr><td>x</td></tr></tbody>"},
		{HTML, "select", "<option>a<option>b", "<option>a</option><option>b</option>"},
		{HTML, "title", "<b>&amp;</b>", "&lt;b&gt;&amp;&lt;/b&gt;"}, // RCDATA: markup is text, references decode
		{HTML, "script", "a<b>&amp;", "a&lt;b&gt;&amp;amp;"},        // script: no references; text is escaped under the fragment root
		{HTML, "template", "<td>x", "<td>x</td>"},
		{HTML, "div", "<template><p>x</p></template>", "<template><p>x</p></template>"},
		{SVG, "svg", "<foreignobject><p>x", "<foreignObject><p>x</p></foreignObject>"},
		{HTML, "body", "a<!--c-->b", "a<!--c-->b"},
		{HTML, "DIV", "<p>x", "<p>x</p>"}, // context name is folded
	}
	for _, c := range cases {
		d, err := ParseFragmentBytes([]byte(c.in), FragmentContext{Namespace: c.ns, Name: c.ctx})
		if err != nil {
			t.Fatal(err)
		}
		if !d.IsFragment() || d.Root().Kind() != FragmentNode {
			t.Fatalf("%s: root kind %v", c.ctx, d.Root().Kind())
		}
		if got := d.Root().InnerHTML(); got != c.rs {
			t.Errorf("ctx %s %q: got %q want %q", c.ctx, c.in, got, c.rs)
		}
	}
	// The reader form agrees with the bytes form.
	d, err := ParseFragment(strings.NewReader("<li>a<li>b"), FragmentContext{Namespace: HTML, Name: "ul"})
	if err != nil || d.Root().InnerHTML() != "<li>a</li><li>b</li>" {
		t.Fatalf("%v %v", d, err)
	}
	// A form context element makes form-associated pointer behave: nested
	// forms are dropped.
	d, _ = ParseFragmentBytes([]byte("<form><input>"), FragmentContext{Namespace: HTML, Name: "form"})
	if got := d.Root().InnerHTML(); got != "<input>" {
		t.Fatalf("form ctx: %q", got)
	}
}

func TestFragmentIgnoresEncodingOption(t *testing.T) {
	d, _ := ParseFragmentBytes([]byte("é"), FragmentContext{Namespace: HTML, Name: "p"}, WithEncoding("windows-1251"))
	if d.Root().TextContent() != "é" || d.Encoding() != "UTF-8" {
		t.Fatalf("%q %s", d.Root().TextContent(), d.Encoding())
	}
}

// Tokenizer.

func TestTokenizerStandalone(t *testing.T) {
	z := NewTokenizer([]byte(`<!DOCTYPE html><a b=1 b=2 C="&lt;">t&amp;<!--x--></a><?pi d?>`))
	var kinds []TokenKind
	var a Token
	for {
		tk, ok := z.Next()
		if !ok {
			break
		}
		kinds = append(kinds, tk.Kind)
		if tk.Kind == StartTagToken {
			a = tk
		}
	}
	if len(kinds) == 0 || kinds[len(kinds)-1] != EOFToken {
		t.Fatalf("kinds %v", kinds)
	}
	if len(a.Attrs) != 2 || a.Attrs[0].Value != "1" || a.Attrs[1].Name != "c" || a.Attrs[1].Value != "<" {
		t.Fatalf("attrs %+v", a.Attrs)
	}
	if _, ok := z.Next(); ok {
		t.Fatal("token after EOF")
	}
	z = NewTokenizer([]byte("<b>&amp;</title>"))
	z.SetState(RCDATAState)
	z.SetLastStartTag("title")
	var text string
	for {
		tk, ok := z.Next()
		if !ok || tk.Kind != CharacterToken {
			break
		}
		text += tk.Data
	}
	if text != "<b>&" {
		t.Fatalf("rcdata text %q", text)
	}
}

func TestInternalErrorType(t *testing.T) {
	var e error = &InternalError{Value: "x"}
	var ie *InternalError
	if !errors.As(e, &ie) || e.Error() == "" {
		t.Fatal("InternalError")
	}
}
