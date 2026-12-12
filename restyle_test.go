package onehtml

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml/internal/style"
)

// The restyle oracle: after every edit the incrementally restyled styles must
// equal the styles a fresh Document.Style computes for the new snapshot, for
// every element and every property.

var restyleRules = []string{
	".a .b { color: red }",
	"li, span, p { width: calc(1px * sibling-index()); height: calc(1px * sibling-count()) }",
	".a > .b { margin-left: 3px }",
	".a + .b { padding-top: 4px }",
	".a ~ .b { font-size: 20px }",
	".a ~ .b + .c { display: none }",
	"li:first-child { color: green }",
	"li:last-child { margin-top: 2px }",
	"li:nth-child(2n+1) { background-color: #eee }",
	"li:nth-child(even of .x) { color: blue }",
	"li:nth-last-child(2) { font-weight: bold }",
	"p:only-child { text-indent: 5px }",
	"p:first-of-type { margin-bottom: 6px }",
	"span:nth-of-type(2) { margin-top: 4px }",
	"b:last-of-type { padding-bottom: 2px }",
	"div:first-child { padding-bottom: 3px }",
	"input:only-child { margin-right: 5px }",
	":is(span, b):nth-last-child(1) { padding-left: 2px }",
	"p:empty { height: 9px }",
	"div:has(> .x) { border-top-width: 3px; border-top-style: solid }",
	"div:has(+ p) { padding-left: 7px }",
	"div:has(~ .y) { padding-right: 1px }",
	"div:has(.a .b) + p { color: orange }",
	"div:has(p:empty) .c { color: teal }",
	".x:not(.y) span { font-size: 0.5em }",
	"[data-k=v] p { line-height: 2 }",
	"[data-k] { letter-spacing: 1px }",
	"#id1 ~ * { opacity: .5 }",
	"#id2 { z-index: 3 }",
	"input:checked + label { color: purple }",
	"fieldset:disabled input { color: gray }",
	"input:disabled { outline-width: 2px; outline-style: solid }",
	":lang(fr) p { quotes: none }",
	"[dir=rtl] span { text-align: right }",
	":is(.x, .y) > span { text-decoration-line: underline }",
	".c:is(:first-child, :last-child) { margin-right: 11px }",
	"body > div .x { --v: 1 }",
	"span { width: var(--v, 10px) }",
	"@media (min-width: 100px) { .m p { color: navy } }",
	"@layer base { p { margin-top: 1px } }",
	"@scope (.a) { .b { color: brown } }",
	"p, li { font-family: serif }",
	"div { font-size: 14px }",
	".x::before { content: 'a'; color: red }",
	".a .b::after { content: 'b'; margin-left: 3px }",
	"li:first-child::before { content: counter(c); font-size: 20px }",
	"div:has(> .x)::after { content: 'h'; padding-top: 2px }",
	"li::marker { color: green }",
	"span::before { content: 's'; font-size: 0.5em }",
	".y span, .y li { font-size: 1.5em }",
	"p { word-spacing: attr(data-k px, 3px) }",
	"span { background-color: attr(class type(<color>), #ddd) }",
}

const restyleBody = `<div class="a" id="id1" data-k="v">
 <p class="b x">one</p><p>two</p>
 <ul><li class="x">l1</li><li class="x y">l2</li><li>l3</li><li class="c">l4</li></ul>
 <div class="b"><span>s1</span><span class="x">s2</span><p></p></div>
</div>
<div id="id2" class="y m"><p class="c">three</p><span dir="rtl">r</span><span class="x">s</span><p class="b"></p></div>
<fieldset><legend>l</legend><input type=checkbox checked><label>cb</label><input disabled></fieldset>
<div lang="fr"><p>bonjour</p><div class="x b"><p class="x"></p></div></div>
<div class="x"><div class="a"><div class="b c"><span class="x">deep</span></div></div></div>`

var restyleSnippets = []string{
	`<p class="b x">n</p>`, `<li class="x">n</li>`, `<div class="a"><span class="b">q</span></div>`,
	`<span></span>`, `text`, `<p></p>`, `<div class="x"></div>`, `<input disabled>`, `<b class="c">b</b>`,
	`<div class="a b c" id="id3"><p class="x"></p></div>`,
}

var restyleAttrs = []struct{ name, vals string }{
	{"class", "a|b|x|y|c|a b|x y|b c|"},
	{"id", "id1|id2|id3|"},
	{"data-k", "v|w|"},
	{"style", "color: red|margin-left: 2px|--v: 3px|font-size: 30px|"},
	{"dir", "rtl|ltr|auto|"},
	{"lang", "fr|en|"},
	{"disabled", ""},
	{"checked", ""},
	{"hidden", ""},
	{"bgcolor", "red"},
}

// scriptSource gives a restyle script its choices: from a seeded generator or
// from fuzz bytes.
type scriptSource interface{ next(n int) int }

type randSource struct{ r *rand.Rand }

func (s randSource) next(n int) int { return s.r.Intn(n) }

type byteSource struct {
	b []byte
	i int
}

func (s *byteSource) next(n int) int {
	if s.i >= len(s.b) {
		return 0
	}
	v := int(s.b[s.i])
	s.i++
	return v % n
}

func pick(src scriptSource, xs []string) string { return xs[src.next(len(xs))] }

// restylePage builds a document with a random subset of the rules.
func restylePage(src scriptSource) string {
	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html><html><head><style>")
	for _, r := range restyleRules {
		if src.next(3) != 0 {
			sb.WriteString(r)
			sb.WriteByte('\n')
		}
	}
	sb.WriteString("</style></head><body>")
	sb.WriteString(restyleBody)
	sb.WriteString("</body></html>")
	return sb.String()
}

func elementList(d *Document) []Node {
	var out []Node
	for n := range d.Root().Descendants() {
		if n.Kind() == ElementNode {
			out = append(out, n)
		}
	}
	return out
}

func allNodes(d *Document) []Node {
	var out []Node
	for n := range d.Root().Descendants() {
		out = append(out, n)
	}
	return out
}

// randomEdit builds one edit on the snapshot, or reports false.
func randomEdit(src scriptSource, d *Document) (Edit, bool) {
	els := elementList(d)
	nodes := allNodes(d)
	if len(els) < 4 {
		return Edit{}, false
	}
	el := els[src.next(len(els))]
	switch src.next(14) {
	case 0, 1, 2, 3:
		a := restyleAttrs[src.next(len(restyleAttrs))]
		vals := strings.Split(a.vals, "|")
		return SetAttribute(el, a.name, vals[src.next(len(vals))]), true
	case 4:
		return RemoveAttribute(el, restyleAttrs[src.next(len(restyleAttrs))].name), true
	case 5:
		n := nodes[src.next(len(nodes))]
		if n.Kind() == TextNode {
			return ReplaceText(n, pick(src, []string{"", "x", " ", "more text"})), true
		}
		return Edit{}, false
	case 6:
		return InsertHTMLBefore(el, pick(src, restyleSnippets)), true
	case 7:
		return InsertHTMLAfter(el, pick(src, restyleSnippets)), true
	case 8:
		return PrependHTML(el, pick(src, restyleSnippets)), true
	case 9:
		return AppendHTML(el, pick(src, restyleSnippets)), true
	case 10:
		if el.Is("html") || el.Is("head") || el.Is("body") {
			return Edit{}, false
		}
		return RemoveNode(el), true
	case 11:
		if el.Is("html") || el.Is("head") || el.Is("body") {
			return Edit{}, false
		}
		return ReplaceWithHTML(el, pick(src, restyleSnippets)), true
	case 12:
		if el.Is("html") || el.Is("head") || el.Is("body") {
			return Edit{}, false
		}
		return WrapHTML(el, 1, pick(src, []string{`<div class="a"></div>`, `<div class="x"></div>`, `<span class="y"></span>`})), true
	case 13:
		if el.Is("html") || el.Is("head") || el.Is("body") || el.Is("style") {
			return Edit{}, false
		}
		return Unwrap(el), true
	}
	return Edit{}, false
}

// sheetEdit edits the style sheet text, or adds a <style> element.
func sheetEdit(src scriptSource, d *Document) (Edit, bool) {
	for n := range d.Root().Descendants() {
		if n.Is("style") {
			for c := range n.Children() {
				if c.Kind() == TextNode {
					return ReplaceText(c, restyleRules[src.next(len(restyleRules))]+"\n"+restyleRules[src.next(len(restyleRules))]), true
				}
			}
		}
	}
	return Edit{}, false
}

var restyleProps = func() []style.Prop {
	var ps []style.Prop
	for i := 1; i < style.NumProps; i++ {
		ps = append(ps, style.Prop(i))
	}
	return ps
}()

// quickProps are the properties the rules above set, for the fuzz target, which
// would otherwise spend its time on 800 properties that never change.
var quickProps = func() []style.Prop {
	var ps []style.Prop
	for _, n := range []string{"color", "margin-left", "margin-top", "margin-bottom", "margin-right", "padding-top", "padding-left", "padding-right",
		"font-size", "display", "background-color", "font-weight", "text-indent", "height", "border-top-width", "border-top-style",
		"line-height", "letter-spacing", "opacity", "z-index", "outline-width", "quotes", "text-align", "text-decoration-line",
		"margin-right", "width", "font-family", "text-transform", "visibility"} {
		p, _ := style.Lookup(n)
		ps = append(ps, p)
	}
	return ps
}()

// compareStyles checks the restyled styles against fresh ones on every element.
func compareStyles(t testing.TB, inc, fresh *Styles, what string) {
	t.Helper()
	compareProps(t, inc, fresh, what, restyleProps)
}

func compareProps(t testing.TB, inc, fresh *Styles, what string, props []style.Prop) {
	t.Helper()
	d := inc.doc
	for _, n := range elementList(d) {
		a, b := inc.ComputedStyle(n), fresh.ComputedStyle(n)
		for _, p := range props {
			name := p.Name()
			if x, y := a.Get(name), b.Get(name); x != y {
				t.Fatalf("%s: <%s> node %d: %s = %q restyled, %q fresh", what, n.Name(), n.id, name, x, y)
			}
		}
		if x, y := fmt.Sprint(a.CustomNames()), fmt.Sprint(b.CustomNames()); x != y {
			t.Fatalf("%s: <%s> node %d: custom properties %s restyled, %s fresh", what, n.Name(), n.id, x, y)
		}
		for _, cn := range a.CustomNames() {
			if x, y := a.Get(cn), b.Get(cn); x != y {
				t.Fatalf("%s: <%s> node %d: %s = %q restyled, %q fresh", what, n.Name(), n.id, cn, x, y)
			}
		}
		for _, ps := range []string{"before", "after", "marker"} {
			pa, pb := inc.PseudoStyle(n, ps), fresh.PseudoStyle(n, ps)
			if (pa == nil) != (pb == nil) {
				t.Fatalf("%s: <%s> node %d: ::%s present=%v restyled, %v fresh", what, n.Name(), n.id, ps, pa != nil, pb != nil)
			}
			if pa == nil {
				continue
			}
			for _, p := range props {
				name := p.Name()
				if x, y := pa.Get(name), pb.Get(name); x != y {
					t.Fatalf("%s: <%s> node %d: ::%s %s = %q restyled, %q fresh", what, n.Name(), n.id, ps, name, x, y)
				}
			}
		}
		ma, mb := inc.MatchedRules(n), fresh.MatchedRules(n)
		if len(ma) != len(mb) {
			t.Fatalf("%s: <%s> node %d: %d matched rules restyled, %d fresh", what, n.Name(), n.id, len(ma), len(mb))
		}
	}
}

// runRestyleScript applies random edits and checks the restyle after each.
func runRestyleScript(t testing.TB, src scriptSource, steps int, props []style.Prop) {
	t.Helper()
	page := restylePage(src)
	d, err := ParseBytes([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	ctx := StyleContext{}
	st := d.Style(WithStyleContext(ctx))
	warm := func(s *Styles) {
		for _, n := range elementList(s.doc) {
			s.ComputedStyle(n).Get("color")
		}
	}
	if src.next(4) != 0 {
		warm(st)
	}
	for step := 0; step < steps; step++ {
		var edits []Edit
		for k := src.next(3) + 1; k > 0; k-- {
			var e Edit
			var ok bool
			if src.next(12) == 0 {
				e, ok = sheetEdit(src, d)
			} else {
				e, ok = randomEdit(src, d)
			}
			if ok {
				edits = append(edits, e)
			}
		}
		nd, cs, err := d.Apply(edits...)
		if err != nil {
			continue
		}
		inc, err := st.Restyle(cs)
		if err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		compareProps(t, inc, nd.Style(WithStyleContext(ctx)), fmt.Sprintf("step %d (%d edits)", step, len(edits)), props)
		d, st = nd, inc
		if src.next(4) != 0 {
			warm(st)
		}
	}
}

func TestRestyleMatchesFresh(t *testing.T) {
	seeds, steps := 40, 10
	if testing.Short() {
		seeds, steps = 12, 8
	}
	for seed := 0; seed < seeds; seed++ {
		runRestyleScript(t, randSource{rand.New(rand.NewSource(int64(seed)))}, steps, restyleProps)
	}
}

func TestRestyleKeepsUnaffectedStyles(t *testing.T) {
	d, _ := ParseBytes([]byte(`<style>.a{color:red}</style><div id=p><p id=q class=a>x</p><p id=r>y</p></div>`))
	st := d.Style()
	for _, n := range elementList(d) {
		st.ComputedStyle(n)
	}
	q, _ := d.Root().SelectFirst("#q")
	r, _ := d.Root().SelectFirst("#r")
	nd, cs, err := d.Apply(SetAttribute(q, "class", ""))
	if err != nil {
		t.Fatal(err)
	}
	inc, err := st.Restyle(cs)
	if err != nil {
		t.Fatal(err)
	}
	if inc.ComputedStyle(nd.NodeAt(int(q.id))).Get("color") == st.ComputedStyle(q).Get("color") {
		t.Error("the edited element's style did not change")
	}
	// The sibling was not recomputed: its cached style is the old one.
	if inc.styles[r.id] == nil || inc.styles[r.id] != st.styles[r.id] {
		t.Error("an element the edit cannot reach lost its style")
	}
	if _, err := inc.Restyle(cs); err != ErrStaleChanges {
		t.Errorf("a change set from another snapshot gave %v, want ErrStaleChanges", err)
	}
}

func TestRestyleSheetEdit(t *testing.T) {
	d, _ := ParseBytes([]byte(`<style id=s>p{color:red}</style><p id=q>x</p>`))
	st := d.Style()
	q, _ := d.Root().SelectFirst("#q")
	if got := st.ComputedStyle(q).Get("color"); got != "rgb(255, 0, 0)" {
		t.Fatal(got)
	}
	s, _ := d.Root().SelectFirst("#s")
	txt := s.FirstChild()
	nd, cs, err := d.Apply(ReplaceText(txt, "p{color:blue}"))
	if err != nil {
		t.Fatal(err)
	}
	inc, _ := st.Restyle(cs)
	if got := inc.ComputedStyle(nd.NodeAt(int(q.id))).Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("after the sheet edit color = %q", got)
	}
}

// FuzzRestyle drives random edit scripts from the fuzzer's bytes: the restyled
// styles must equal fresh ones after every step.
func FuzzRestyle(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte("restyle after edits"))
	f.Add([]byte{255, 3, 7, 1, 0, 9, 4, 4, 4, 12, 1, 2, 3, 9, 8, 7, 6, 5})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 512 {
			data = data[:512]
		}
		runRestyleScript(t, &byteSource{b: data}, 6, quickProps)
	})
}
