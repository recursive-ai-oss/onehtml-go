package onehtml

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml/internal/encoding"
)

// parseAllocated parses src and returns the bytes allocated doing so.
func parseAllocated(t *testing.T, src string, opts ...ParseOption) (*Document, uint64, error) {
	t.Helper()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	d, err := ParseBytes([]byte(src), opts...)
	runtime.ReadMemStats(&after)
	return d, after.TotalAlloc - before.TotalAlloc, err
}

func attrNames(n Node) []string {
	var out []string
	for a := range n.Attrs() {
		out = append(out, a.Name()+"="+a.Value())
	}
	return out
}

// Each repeated html or body tag used to copy every attribute gathered so far.
func TestRepeatedRootTagsAllocateLinearly(t *testing.T) {
	for _, tag := range []string{"body", "html"} {
		var b strings.Builder
		for i := range 4000 {
			// The <p> in between keeps any block from staying last.
			b.WriteString("<" + tag + " a" + strconv.Itoa(i) + "=1><p b=1>")
		}
		d, n, err := parseAllocated(t, b.String())
		if err != nil {
			t.Fatal(err)
		}
		if n > 32<<20 {
			t.Errorf("%s: allocated %d MB for %d bytes", tag, n>>20, b.Len())
		}
		el := d.Root().FirstChild()
		if tag == "body" {
			el = el.LastChild()
		}
		if el.Name() != tag || el.AttrCount() != 4000 {
			t.Fatalf("%s: element %s has %d attributes", tag, el.Name(), el.AttrCount())
		}
	}
}

// Looking the names up again for every tag would be quadratic too.
func TestRepeatedRootTagsReuseTheNameIndex(t *testing.T) {
	var b strings.Builder
	b.WriteString("<body")
	for i := range 4000 {
		b.WriteString(" a" + strconv.Itoa(i))
	}
	b.WriteString(">")
	rep := "<body a1 a2 a3 a4 a5 a6 a7 a8 a9 a10 a11 a12 a13 a14 a15 a16 a17>"
	b.WriteString(strings.Repeat(rep, 500))
	_, n, err := parseAllocated(t, b.String())
	if err != nil {
		t.Fatal(err)
	}
	if n > 16<<20 {
		t.Errorf("allocated %d MB for %d bytes", n>>20, b.Len())
	}
}

func TestRepeatedRootTagsMerge(t *testing.T) {
	d, err := ParseBytes([]byte(`<html a=1><body x=1 q><body x=2 y=3><p><html a=2 b=4><body z=5 y=6></p><body></body>`))
	if err != nil {
		t.Fatal(err)
	}
	html := d.Root().FirstChild()
	if got, want := attrNames(html), []string{"a=1", "b=4"}; !slices.Equal(got, want) {
		t.Errorf("html: %q, want %q", got, want)
	}
	if got, want := attrNames(html.LastChild()), []string{"x=1", "q=", "y=3", "z=5"}; !slices.Equal(got, want) {
		t.Errorf("body: %q, want %q", got, want)
	}
}

func TestRepeatedRootTagsAttributeLimit(t *testing.T) {
	lim := WithLimits(Limits{MaxAttributes: 3})
	for _, tag := range []string{"body", "html"} {
		if _, err := ParseBytes([]byte("<"+tag+" a b><"+tag+" b c><"+tag+" a c>"), lim); err != nil {
			t.Errorf("%s at the limit: %v", tag, err)
		}
		_, err := ParseBytes([]byte("<"+tag+" a b><"+tag+" b c><"+tag+" d>"), lim)
		var le *LimitError
		if !errors.As(err, &le) || le.Limit != LimitAttributes {
			t.Errorf("%s past the limit: %v", tag, err)
		}
	}
	// The total counts what is still waiting to be written.
	_, err := ParseBytes([]byte("<body a b><body c d>"), WithLimits(Limits{MaxTotalAttributes: 3}))
	var le *LimitError
	if !errors.As(err, &le) || le.Limit != LimitTotalAttributes {
		t.Errorf("total: %v", err)
	}
}

// parsedBy returns the parser that read src, for what it did on the way.
func parsedBy(t *testing.T, src string) (*parser, *Document) {
	t.Helper()
	doc, p, err := newDocParser([]byte(src), newConfig(nil), encoding.Utf8, nil)
	if err != nil {
		t.Fatal(err)
	}
	p.run()
	if p.limit != nil {
		t.Fatal(p.limit)
	}
	p.finish()
	return p, doc
}

// Each of these tags looks down a deep stack of open elements.
func TestDeepStackIsNotReadForEveryTag(t *testing.T) {
	deep := strings.Repeat("<span>", 4000)
	for _, c := range []struct{ name, open, again string }{
		{"unmatched end tag", "<x><div>" + deep, "</x>"},
		{"formatting end tag", "<b><object>" + deep, "</b>"},
		{"p in button", "<p><button>" + deep, "<div></div>"},
		{"list item", "<li><section>" + deep, "<li></li>"},
		{"definition", "<dd><section>" + deep, "<dt></dt>"},
		{"heading end tag", "<h2><object>" + deep, "</h1>"},
		{"reset after table", deep, "<table></table>"},
		{"foster parenting", deep + "<table>", "<br>"},
		{"body end tag", "<body>" + strings.Repeat("<rtc>", 4000), "</body>"},
		{"ruby", "<ruby>" + deep, "<rt></rt>"},
		{"ruby in ruby", "<ruby>" + deep, "<ruby><rt></rt></ruby>"},
		{"select", "<select><object>" + deep, "<input>"},
		{"cell end tag", "<table><tr><th><table></table><object>" + deep, "</th>"},
		{"svg end tag", "<svg><x></x>" + strings.Repeat("<g>", 4000), "</x>"},
		{"svg under html", "<svg><foreignObject><svg>" + strings.Repeat("<g>", 4000), "</foreignobject >"},
	} {
		p, _ := parsedBy(t, c.open+strings.Repeat(c.again, 2000))
		if p.memo != nil && p.memo.read > 40000 {
			t.Errorf("%s: read %d elements of the stack for 2000 tags", c.name, p.memo.read)
		}
	}
}

// Remembering a look must give what looking again would.
func TestRememberedStackLooks(t *testing.T) {
	names := strings.Fields("a b i p li dd dt h1 h2 div span x y section button object table caption tbody tr td th colgroup " +
		"template select option optgroup input ruby rt rtc form body html head br svg g foreignObject desc math mi annotation-xml nobr hr frameset")
	defer func(n int) { shortScan = n }(shortScan)
	rng := rand.New(rand.NewPCG(1, 2))
	for round := range 4000 {
		var b strings.Builder
		for range 20 + rng.IntN(150) {
			switch n := names[rng.IntN(len(names))]; rng.IntN(7) {
			case 0, 1:
				fmt.Fprintf(&b, "</%s>", n)
			case 2:
				b.WriteString("t ")
			default:
				fmt.Fprintf(&b, "<%s>", n)
			}
		}
		var got [2]string
		for i, n := range []int{0, 1 << 30} {
			shortScan = n
			_, d := parsedBy(t, b.String())
			var out strings.Builder
			for id, nd := range d.nodes {
				fmt.Fprintln(&out, id, nd.kind, nd.ns, d.h(int32(id)).Name(), nd.parent, nd.next, nd.end)
			}
			fmt.Fprintln(&out, d.Errors())
			got[i] = out.String()
		}
		if got[0] != got[1] {
			t.Fatalf("round %d: %q parses differently", round, b.String())
		}
	}
}

// A copy of the option goes into every selectedcontent element.
func TestSelectedContentCopiesAreLimited(t *testing.T) {
	src := "<select><option selected>" + strings.Repeat("<i></i>", 3000) + "</option><button>" +
		strings.Repeat("<selectedcontent></selectedcontent>", 3000)
	_, n, err := parseAllocated(t, src)
	var le *LimitError
	if !errors.As(err, &le) || le.Limit != LimitNodes {
		t.Fatalf("got %v", err)
	}
	if n > 16<<20 {
		t.Errorf("allocated %d MB before giving up", n>>20)
	}

	// The limits are exact: what fits is copied whole.
	small := `<select><option selected><template><b k=1></b></template>x<script></script></option><button><selectedcontent></selectedcontent></button><selectedcontent></selectedcontent>`
	d, err := ParseBytes([]byte(small))
	if err != nil {
		t.Fatal(err)
	}
	nodes, attrs := len(d.nodes), len(d.attrs)
	if _, err := ParseBytes([]byte(small), WithLimits(Limits{MaxNodes: nodes, MaxTotalAttributes: attrs})); err != nil {
		t.Errorf("at the limits: %v", err)
	}
	for limit, l := range map[string]Limits{LimitNodes: {MaxNodes: nodes - 1}, LimitTotalAttributes: {MaxTotalAttributes: attrs - 1}} {
		_, err := ParseBytes([]byte(small), WithLimits(l))
		if !errors.As(err, &le) || le.Limit != limit {
			t.Errorf("one under %s: %v", limit, err)
		}
	}
}

// What one element answers is worked out once, not for every token in it.
func TestElementAnswersAreKept(t *testing.T) {
	var b strings.Builder
	b.WriteString("<math><annotation-xml")
	for i := range 100 {
		fmt.Fprintf(&b, " a%d", i)
	}
	b.WriteString(">" + strings.Repeat("<!>", 100))
	if p, _ := parsedBy(t, b.String()); len(p.htmlPoints) != 1 {
		t.Errorf("annotation-xml: %d answers kept", len(p.htmlPoints))
	}
	host := "<x-" + strings.Repeat("a", 1000) + "\u00d7>" + strings.Repeat("<template shadowrootmode=open></template>", 100)
	if p, _ := parsedBy(t, host); len(p.hostNames) != 1 {
		t.Errorf("shadow host: %d answers kept", len(p.hostNames))
	}
}
