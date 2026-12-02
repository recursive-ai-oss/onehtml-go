package onehtml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func names(seq func(func(Node) bool)) string {
	var out []string
	seq(func(n Node) bool { out = append(out, n.Name()); return true })
	return strings.Join(out, ",")
}

func TestElementNavigation(t *testing.T) {
	d := mustParse(t, `<div>a<p></p>b<i></i><!--c--><b></b>d</div>`)
	div := d.Body().FirstChild()
	if got := names(div.ChildElements()); got != "p,i,b" {
		t.Fatalf("ChildElements = %s", got)
	}
	if div.ChildElementCount() != 3 || div.FirstElementChild().Name() != "p" || div.LastElementChild().Name() != "b" {
		t.Fatal("counts or first/last element child")
	}
	i := div.FirstElementChild().NextElementSibling()
	if i.Name() != "i" || i.NextElementSibling().Name() != "b" || i.PrevElementSibling().Name() != "p" {
		t.Fatal("element siblings")
	}
	if i.NextElementSibling().NextElementSibling().Valid() {
		t.Fatal("no sibling after the last element")
	}
	if got := names(d.Body().DescendantElements()); got != "div,p,i,b" {
		t.Fatalf("DescendantElements = %s", got)
	}
	var zero Node
	if zero.ChildElementCount() != 0 || zero.FirstElementChild().Valid() || zero.TagName() != "" || zero.ID() != "" {
		t.Fatal("zero Node must answer empty values")
	}
}

func TestIdentity(t *testing.T) {
	d := mustParse(t, `<DiV id=A class="x  y x"></DiV><svg><foreignObject></foreignObject></svg>`)
	div := d.Body().FirstChild()
	if div.TagName() != "DIV" || div.Name() != "div" || div.ID() != "A" || div.ClassName() != "x  y x" {
		t.Fatalf("%q %q %q %q", div.TagName(), div.Name(), div.ID(), div.ClassName())
	}
	if got := slices.Collect(div.Classes()); !slices.Equal(got, []string{"x", "y"}) {
		t.Fatalf("Classes = %q", got)
	}
	fo := d.Body().LastChild().FirstChild()
	if fo.TagName() != "foreignObject" {
		t.Fatalf("foreign tag name %q", fo.TagName())
	}
}

func TestHasClassQuirks(t *testing.T) {
	std := mustParse(t, `<!DOCTYPE html><p class=Ab>`)
	q := mustParse(t, `<p class=Ab>`)
	if std.Body().FirstChild().HasClass("ab") || !std.Body().FirstChild().HasClass("Ab") {
		t.Error("standards mode is case-sensitive")
	}
	if !q.Body().FirstChild().HasClass("aB") {
		t.Error("quirks mode folds ASCII case")
	}
	if q.Body().FirstChild().HasClass("") {
		t.Error("the empty token is never present")
	}
}

func TestClassesManyTokens(t *testing.T) {
	// More tokens than the linear-scan cutoff, with repeats at both ends.
	var sb strings.Builder
	sb.WriteString(`<p class="`)
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&sb, "c%d ", i%30)
	}
	sb.WriteString(`">`)
	d := mustParse(t, sb.String())
	got := slices.Collect(d.Body().FirstChild().Classes())
	if len(got) != 30 || got[0] != "c0" || got[29] != "c29" {
		t.Fatalf("%d tokens: %v", len(got), got)
	}
}

func TestByIDAndCollections(t *testing.T) {
	d := mustParse(t, `<div id=a><p class="x y" id=a></p><P class=x></P><svg><clipPath class=x></clipPath></svg></div><template><p id=t class=x></p></template>`)
	if e := d.ElementByID("a"); e.Name() != "div" {
		t.Fatalf("first id wins, got %s", e.Name())
	}
	if d.ElementByID("t").Valid() || d.ElementByID("").Valid() || d.ElementByID("A").Valid() {
		t.Fatal("template content, empty and wrong-case ids match nothing")
	}
	root := d.Root()
	if got := names(root.ElementsByTagName("P")); got != "p,p" {
		t.Fatalf("HTML names fold: %s", got)
	}
	if got := names(root.ElementsByTagName("clippath")); got != "" {
		t.Fatalf("foreign names do not fold: %q", got)
	}
	if got := names(root.ElementsByTagName("clipPath")); got != "clipPath" {
		t.Fatalf("foreign exact: %q", got)
	}
	svg := "http://www.w3.org/2000/svg"
	if got := names(root.ElementsByTagNameNS(svg, "*")); got != "svg,clipPath" {
		t.Fatalf("NS svg: %q", got)
	}
	if got := names(root.ElementsByTagNameNS("*", "p")); got != "p,p" {
		t.Fatalf("NS any: %q", got)
	}
	if got := names(root.ElementsByClassName("y x x")); got != "p" {
		t.Fatalf("both classes: %q", got)
	}
	if got := names(root.ElementsByClassName(" \t")); got != "" {
		t.Fatalf("no tokens matches nothing: %q", got)
	}
	if got := names(root.ElementsByClassName("x")); got != "p,p,clipPath" {
		t.Fatalf("x: %q", got)
	}
}

func TestAttributeNS(t *testing.T) {
	d := mustParse(t, `<svg xlink:href=u xml:lang=en xmlns:xlink=x viewbox="0 0 1 1"></svg>`)
	svg := d.Body().FirstChild()
	var q []string
	for a := range svg.Attrs() {
		q = append(q, a.QualifiedName())
	}
	if !slices.Equal(q, []string{"xlink:href", "xml:lang", "xmlns:xlink", "viewBox"}) {
		t.Fatalf("qualified names %q", q)
	}
	if a, ok := svg.AttributeNS(XLink, "href"); !ok || a.Value() != "u" {
		t.Fatal("xlink:href by namespace")
	}
	if _, ok := svg.AttributeNS(NoNamespace, "href"); ok {
		t.Fatal("href is not in no namespace")
	}
	if _, ok := svg.AttributeNS(NoNamespace, "viewbox"); ok {
		t.Fatal("AttributeNS is exact")
	}
}

func TestNameAndDataSpans(t *testing.T) {
	src := "<p ID=X title=\"a&amp;b\" hidden =1 a/b><!--c--><!---->t&amp;u\r\nv\r\n"
	d := mustParse(t, src)
	p := d.Body().FirstChild()
	var got []string
	for a := range p.Attrs() {
		ns := a.NameSpan()
		got = append(got, src[ns.Start:ns.End])
	}
	if !slices.Equal(got, []string{"ID", "title", "hidden", "a", "b"}) {
		t.Fatalf("name spans %q", got)
	}
	c1 := p.FirstChild()
	if s := c1.DataSpan(); src[s.Start:s.End] != "c" {
		t.Fatalf("comment data %v", s)
	}
	c2 := c1.NextSibling()
	if s := c2.DataSpan(); !s.Valid() || s.Len() != 0 {
		t.Fatalf("empty comment data %v", s)
	}
	text := c2.NextSibling()
	if text.DataSpan().Valid() {
		t.Fatal("text with a character reference has no data span")
	}
	d2 := mustParse(t, "x\r\ny")
	if s := d2.Body().FirstChild().DataSpan(); s.Start != 0 || s.End != 4 {
		t.Fatalf("CRLF text is verbatim: %v", s)
	}
	d3 := mustParse(t, "<!--a\x00b-->")
	if d3.Root().FirstChild().DataSpan().Valid() {
		t.Fatal("NUL replaced: no data span")
	}
	if d.Root().DataSpan().Valid() || p.DataSpan().Valid() {
		t.Fatal("only character data has a data span")
	}
}

func TestTreePosition(t *testing.T) {
	d := mustParse(t, `<div><p></p><i><b></b></i></div><span></span><template><u></u></template>`)
	var els []Node
	for e := range d.Root().DescendantElements() {
		els = append(els, e)
	}
	// html, head, body, div, p, i, b, span, template
	by := map[string]Node{}
	for _, e := range els {
		by[e.Name()] = e
	}
	cases := []struct {
		a, b string
		want DocumentPosition
	}{
		{"p", "p", 0},
		{"div", "b", PositionContainedBy | PositionFollowing},
		{"b", "div", PositionContains | PositionPreceding},
		{"p", "i", PositionFollowing},
		{"i", "p", PositionPreceding},
		{"b", "span", PositionFollowing},
		{"span", "b", PositionPreceding},
	}
	for _, c := range cases {
		if got := by[c.a].ComparePosition(by[c.b]); got != c.want {
			t.Errorf("%s vs %s = %v, want %v", c.a, c.b, got, c.want)
		}
	}
	u := by["template"].TemplateContent().FirstChild()
	if u.Name() != "u" || u.IsConnected() || !by["b"].IsConnected() {
		t.Fatal("template contents are not connected")
	}
	got := by["span"].ComparePosition(u)
	if !got.Has(PositionDisconnected|PositionImplementationSpecific) || got.Has(PositionContains) {
		t.Fatalf("disconnected: %v", got)
	}
	if back := u.ComparePosition(by["span"]); back&(PositionPreceding|PositionFollowing) == got&(PositionPreceding|PositionFollowing) {
		t.Fatalf("disconnected order must flip: %v %v", got, back)
	}
	if by["template"].Contains(u) || !by["div"].Contains(by["b"]) || by["b"].Contains(by["div"]) || !by["b"].Contains(by["b"]) {
		t.Fatal("Contains")
	}
	if u.RootNode() != by["template"].TemplateContent() || by["b"].RootNode() != d.Root() {
		t.Fatal("RootNode")
	}
	if s := (PositionPreceding | PositionContains).String(); s != "preceding,contains" {
		t.Fatalf("String = %q", s)
	}
}

// The comparison must agree with document order for every pair, and flip when
// the arguments swap.
func TestTreePositionAgreesWithOrder(t *testing.T) {
	d := mustParse(t, `<ul><li>a<b>c</b><li>d<!--x--></ul><table><tr><td>e</table><p>f<p>g`)
	var all []Node
	for n := range d.Root().Descendants() {
		all = append(all, n)
	}
	for i, a := range all {
		for j, b := range all {
			got := a.ComparePosition(b)
			switch {
			case i == j:
				if got != 0 {
					t.Fatalf("same node %v", got)
				}
			case j < i:
				if !got.Has(PositionPreceding) || got.Has(PositionFollowing) {
					t.Fatalf("%d,%d: %v", i, j, got)
				}
			default:
				if !got.Has(PositionFollowing) || got.Has(PositionPreceding) {
					t.Fatalf("%d,%d: %v", i, j, got)
				}
			}
			if a.Contains(b) != got.Has(PositionContainedBy) && i != j {
				t.Fatalf("%d,%d: contains %v vs %v", i, j, a.Contains(b), got)
			}
		}
	}
}

func TestProvenance(t *testing.T) {
	check := func(src, tag string, want Provenance, wantAnchor [2]int) {
		t.Helper()
		d := mustParse(t, src)
		var n Node
		for e := range d.Root().DescendantElements() {
			if e.Name() == tag && (n == Node{} || e.Provenance() != 0 && n.Provenance() == 0) {
				n = e
			}
		}
		if got := n.Provenance(); got != want {
			t.Errorf("%q %s: provenance %q, want %q", src, tag, got, want)
		}
		if a := n.AnchorSpan(); wantAnchor[0] >= 0 && (a.Start != wantAnchor[0] || a.End != wantAnchor[1]) {
			t.Errorf("%q %s: anchor %v, want %v", src, tag, a, wantAnchor)
		}
	}
	check("<p>x", "head", ProvImplied, [2]int{0, 0})
	check("<p>a</p>b</p>", "p", ProvImplied, [2]int{9, 9})
	check("</br>", "br", ProvImplied, [2]int{0, 0})
	check("<table><td>x</table>", "tbody", ProvImplied, [2]int{7, 7})
	check("<b>1<p>2</b>3</p>", "b", ProvCloned, [2]int{0, 3})
	check("<br/>", "br", ProvSelfClosing, [2]int{0, 5})
	check("<html a=1><body><html b=2>", "html", ProvAttrsMerged, [2]int{0, 10})
	check("<html><body a=1><body a=2>x", "body", 0, [2]int{6, 16})
	check("<p>plain</p>", "p", 0, [2]int{0, 3})

	// Text joined across a gap and moved by foster parenting.
	d := mustParse(t, `<table>a<tr></tr>b</table>`)
	var txt Node
	for n := range d.Root().Descendants() {
		if n.Kind() == TextNode {
			txt = n
		}
	}
	if got := txt.Provenance(); got != ProvReparented|ProvMergedText || txt.DataSpan().Valid() {
		t.Errorf("foster text: %v, data %v", got, txt.DataSpan())
	}
	// Adjacent character references are one run, not a merge.
	d = mustParse(t, `a&amp;b`)
	if got := d.Body().FirstChild().Provenance(); got != 0 {
		t.Errorf("one run: %v", got)
	}
}

func TestEndTagOfHTMLAfterBody(t *testing.T) {
	src := "<html><body>x</body></html>"
	d := mustParse(t, src)
	es := d.DocumentElement().EndTagSpan()
	if !es.Valid() || src[es.Start:es.End] != "</html>" {
		t.Fatalf("html end tag %v", es)
	}
}

func TestSelectedContentInFragment(t *testing.T) {
	d, err := ParseFragmentBytes([]byte(`<select><button><selectedcontent></button><option>X`), FragmentContext{Namespace: HTML, Name: "body"})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Root().InnerHTML(); !strings.Contains(got, "<selectedcontent>X</selectedcontent>") {
		t.Fatalf("fragment: %s", got)
	}
}

func BenchmarkElementsByClassName(b *testing.B) {
	var sb strings.Builder
	for i := 0; i < 20000; i++ {
		fmt.Fprintf(&sb, `<div class="a%d b c"><span class=x></span></div>`, i%50)
	}
	d := mustParse(b, sb.String())
	root := d.Root()
	if n := len(slices.Collect(root.ElementsByClassName("b a7"))); n != 400 {
		b.Fatalf("matched %d", n)
	}
	b.ReportAllocs()
	for b.Loop() {
		for range root.ElementsByClassName("b a7") {
		}
	}
}

func BenchmarkElementsByTagName(b *testing.B) {
	d := mustParse(b, strings.Repeat(`<div><span>x</span></div>`, 20000))
	root := d.Root()
	if n := len(slices.Collect(root.ElementsByTagName("SPAN"))); n != 20000 {
		b.Fatalf("matched %d", n)
	}
	b.ReportAllocs()
	for b.Loop() {
		for range root.ElementsByTagName("SPAN") {
		}
	}
}

func BenchmarkComparePosition(b *testing.B) {
	d := mustParse(b, strings.Repeat(`<div><span>x</span><i></i></div>`, 5000))
	first := d.Body().FirstChild()
	last := d.Body().LastChild().LastChild()
	if first.ComparePosition(last) != PositionFollowing {
		b.Fatal("wrong answer")
	}
	b.ReportAllocs()
	for b.Loop() {
		first.ComparePosition(last)
	}
}
