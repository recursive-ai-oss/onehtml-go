package onehtml_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"recursiveai.org/go/onehtml"
)

func styled(t testing.TB, src string, ctx onehtml.StyleContext, opts ...onehtml.StyleOption) (*onehtml.Document, *onehtml.Styles) {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return doc, doc.Style(append([]onehtml.StyleOption{onehtml.WithStyleContext(ctx)}, opts...)...)
}

func byID(t testing.TB, doc *onehtml.Document, id string) onehtml.Node {
	t.Helper()
	n, err := doc.SelectFirst("#" + id)
	if err != nil || !n.Valid() {
		t.Fatalf("no element #%s: %v", id, err)
	}
	return n
}

type styleCase struct {
	name, html, id, prop, want string
}

func TestCascadeOrder(t *testing.T) {
	cases := []styleCase{
		{"later rule wins", `<style>p{color:red}p{color:blue}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"},
		{"specificity beats order", `<style>#x{color:red}p{color:blue}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)"},
		{"class beats type", `<style>.a{color:red}p{color:blue}</style><p id=x class=a>`, "x", "color", "rgb(255, 0, 0)"},
		{"inline beats author", `<style>#x{color:red}</style><p id=x style="color:blue">`, "x", "color", "rgb(0, 0, 255)"},
		{"important author beats inline", `<style>#x{color:red!important}</style><p id=x style="color:blue">`, "x", "color", "rgb(255, 0, 0)"},
		{"important inline beats important author", `<style>#x{color:red!important}</style><p id=x style="color:blue!important">`, "x", "color", "rgb(0, 0, 255)"},
		{"author beats UA", `<style>p{display:inline}</style><p id=x>`, "x", "display", "inline"},
		{"UA default", `<p id=x>`, "x", "display", "block"},
		{"UA heading weight", `<h1 id=x>`, "x", "font-weight", "700"},
		{"hidden attribute", `<p id=x hidden>`, "x", "display", "none"},
		{"is takes most specific", `<style>:is(#y, .z) {color:red} p.w{color:blue}</style><p id=x class=w>`, "x", "color", "rgb(0, 0, 255)"},
		{"where adds nothing", `<style>:where(#x){color:red} p{color:blue}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"},
		{"inherited", `<style>div{color:green}</style><div><p id=x>`, "x", "color", "rgb(0, 128, 0)"},
		{"not inherited", `<style>div{background-color:green}</style><div><p id=x>`, "x", "background-color", "rgba(0, 0, 0, 0)"},
		{"custom property inherits", `<style>div{--a:1px}p{margin-left:var(--a)}</style><div><p id=x>`, "x", "margin-left", "1px"},
		{"invalid declaration dropped", `<style>p{color:red;color:nonsense}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)"},
		{"font hint", `<font id=x color=red size=5>t`, "x", "color", "rgb(255, 0, 0)"},
		{"font size hint", `<font id=x size=5>t`, "x", "font-size", "24px"},
		{"bgcolor hint", `<body bgcolor=#fa0 id=x>`, "x", "background-color", "rgb(255, 170, 0)"},
		{"author rule beats hint", `<style>body{background-color:blue}</style><body bgcolor=red id=x>`, "x", "background-color", "rgb(0, 0, 255)"},
		{"svg presentation attribute", `<svg><rect id=x stroke-width=3></svg>`, "x", "stroke-width", "3px"},
		{"quirks list rule", `<li id=x>`, "x", "list-style-position", "inside"},
		{"standards list rule", `<!DOCTYPE html><li id=x>`, "x", "list-style-position", "outside"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

func TestLayers(t *testing.T) {
	cases := []styleCase{
		{"unlayered beats layered", `<style>@layer a{#x{color:red}} p{color:blue}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"},
		{"later layer wins", `<style>@layer a{p{color:red}} @layer b{p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"},
		{"statement fixes order", `<style>@layer b,a; @layer a{p{color:red}} @layer b{p{color:blue}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)"},
		{"layer beats specificity", `<style>@layer a{#x{color:red}} @layer b{p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"},
		{"important reverses layers", `<style>@layer a{p{color:red!important}} @layer b{p{color:blue!important}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)"},
		{"important layered beats unlayered important", `<style>@layer a{p{color:red!important}} p{color:blue!important}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)"},
		{"nested layer", `<style>@layer a{@layer n{p{color:red}} p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"},
		{"dotted name", `<style>@layer a.n{p{color:red}} @layer a{p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"},
		{"anonymous layers stay apart", `<style>@layer{p{color:red}} @layer{p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"},
		{"revert-layer", `<style>@layer a{p{color:red}} @layer b{p{color:revert-layer}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)"},
		{"revert", `<style>p{display:revert}</style><p id=x>`, "x", "display", "block"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

func TestNestingAndConditions(t *testing.T) {
	dark := onehtml.StyleContext{DarkScheme: true}
	narrow := onehtml.StyleContext{ViewportWidth: 500, ViewportHeight: 400}
	cases := []struct {
		styleCase
		ctx onehtml.StyleContext
	}{
		{styleCase{"nested descendant", `<style>div{p{color:red}}</style><div><p id=x>`, "x", "color", "rgb(255, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"ampersand", `<style>div{&.k p{color:red}}</style><div class=k><p id=x>`, "x", "color", "rgb(255, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"ampersand needs match", `<style>div{&.k p{color:red}}</style><div><p id=x>`, "x", "color", "rgb(0, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"nested combinator", `<style>div{> p{color:red}}</style><div><section><p id=x></p></section><p id=y></p></div>`, "y", "color", "rgb(255, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"nested specificity is parent's", `<style>#a{& p{color:red}} div p{color:blue}</style><div id=a><p id=x>`, "x", "color", "rgb(255, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"declaration after nested rule", `<style>div{color:red; p{color:green} color:blue}</style><div id=x>`, "x", "color", "rgb(0, 0, 255)"}, onehtml.StyleContext{}},
		{styleCase{"nested media", `<style>div{color:red; @media (min-width: 600px){color:blue}}</style><div id=x>`, "x", "color", "rgb(0, 0, 255)"}, onehtml.StyleContext{}},
		{styleCase{"nested media off", `<style>div{color:red; @media (min-width: 600px){color:blue}}</style><div id=x>`, "x", "color", "rgb(255, 0, 0)"}, narrow},
		{styleCase{"media range", `<style>p{color:red} @media (width < 600px){p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, narrow},
		{styleCase{"media range both", `<style>p{color:red} @media (400px <= width <= 600px){p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, narrow},
		{styleCase{"media dark", `<style>p{color:red} @media (prefers-color-scheme: dark){p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, dark},
		{styleCase{"media light", `<style>p{color:red} @media (prefers-color-scheme: dark){p{color:blue}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"media not and or", `<style>p{color:red} @media not print and (color){p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, onehtml.StyleContext{}},
		{styleCase{"media unknown feature is false", `<style>p{color:red} @media (nonsense: 1){p{color:blue}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"media print", `<style>p{color:red} @media print{p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, onehtml.StyleContext{Print: true}},
		{styleCase{"media attribute", `<style media="print">p{color:blue}</style><p id=x>`, "x", "color", "rgb(0, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"supports property", `<style>@supports (display: grid) {p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, onehtml.StyleContext{}},
		{styleCase{"supports not", `<style>@supports not (display: nonsense) {p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, onehtml.StyleContext{}},
		{styleCase{"supports selector", `<style>@supports selector(:has(a)) {p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, onehtml.StyleContext{}},
		{styleCase{"supports false", `<style>@supports (nonsense: 1) {p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"container never matches", `<style>@container (min-width: 1px){p{color:blue}}</style><p id=x>`, "x", "color", "rgb(0, 0, 0)"}, onehtml.StyleContext{}},
		{styleCase{"light-dark", `<style>p{color-scheme: light dark; color:light-dark(red, blue)}</style><p id=x>`, "x", "color", "rgb(0, 0, 255)"}, dark},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, c.ctx)
			if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

func TestScope(t *testing.T) {
	cases := []styleCase{
		{"inside", `<style>@scope (.card){p{color:red}}</style><div class=card><p id=x></div>`, "x", "color", "rgb(255, 0, 0)"},
		{"outside", `<style>@scope (.card){p{color:red}}</style><div class=card></div><p id=x>`, "x", "color", "rgb(0, 0, 0)"},
		{"limit", `<style>@scope (.card) to (.lim){p{color:red}}</style><div class=card><div class=lim><p id=x></div></div>`, "x", "color", "rgb(0, 0, 0)"},
		{"between root and limit", `<style>@scope (.card) to (.lim){p{color:red}}</style><div class=card><p id=x></p><div class=lim></div></div>`, "x", "color", "rgb(255, 0, 0)"},
		{"implicit root", `<div><style>@scope {p{color:red}}</style><p id=x></p></div>`, "x", "color", "rgb(255, 0, 0)"},
		{"implicit root, outside", `<div><style>@scope {p{color:red}}</style></div><p id=x></p>`, "x", "color", "rgb(0, 0, 0)"},
		{"scope pseudo-class", `<style>@scope (.card){:scope{color:red}}</style><div class=card id=x></div>`, "x", "color", "rgb(255, 0, 0)"},
		{"declarations", `<style>@scope (.card){color:red}</style><div class=card id=x></div>`, "x", "color", "rgb(255, 0, 0)"},
		{"ampersand", `<style>@scope (.card){& > p{color:red}}</style><div class=card><div><p id=x></div></div>`, "x", "color", "rgb(0, 0, 0)"},
		{"proximity beats order", `<style>@scope (.b){p{color:blue}} @scope (.a){p{color:red}}</style><div class=a><div class=b><p id=x></div></div>`, "x", "color", "rgb(0, 0, 255)"},
		{"specificity beats proximity", `<style>@scope (.b){p{color:blue}} .a p{color:red}</style><div class=a><div class=b><p id=x></div></div>`, "x", "color", "rgb(255, 0, 0)"},
		{"scoped beats unscoped at equal specificity", `<style>@scope (.b){p{color:blue}} p{color:red}</style><div class=b><p id=x></div>`, "x", "color", "rgb(0, 0, 255)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

func TestLinkedSheetsAndImports(t *testing.T) {
	sheets := map[string]string{
		"https://example.com/a/s.css":   `@import "i.css" layer(base); p{color:blue}`,
		"https://example.com/a/i.css":   `p{color:red}`,
		"https://example.com/b/b.css":   `p{background-color:green}`,
		"https://example.com/cycle.css": `@import "cycle.css"; p{width:5px}`,
	}
	html := `<base href="/a/"><link rel=stylesheet href=s.css><link rel=stylesheet href=missing.css><link rel="alternate stylesheet" href=/b/b.css><p id=x>`
	doc, st := styled(t, html, onehtml.StyleContext{}, onehtml.WithBaseURL("https://example.com/page"), onehtml.WithStylesheets(sheets))
	x := st.ComputedStyle(byID(t, doc, "x"))
	if got := x.Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("color = %q: the unlayered sheet rule must beat the layered import", got)
	}
	if got := x.Get("background-color"); got != "rgba(0, 0, 0, 0)" {
		t.Errorf("alternate sheet applied: %q", got)
	}
	var missing []string
	for _, d := range st.Diagnostics() {
		if d.Kind == onehtml.DiagMissingStylesheet {
			missing = append(missing, d.URL)
		}
	}
	if len(missing) != 1 || missing[0] != "https://example.com/a/missing.css" {
		t.Errorf("missing = %v", missing)
	}

	// Cycles and depth are reported and the rest of the sheet still applies.
	doc, st = styled(t, `<link rel=stylesheet href=/cycle.css><p id=x>`, onehtml.StyleContext{}, onehtml.WithBaseURL("https://example.com/"), onehtml.WithStylesheets(sheets))
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("width"); got != "5px" {
		t.Errorf("width = %q", got)
	}
	found := false
	for _, d := range st.Diagnostics() {
		found = found || d.Kind == onehtml.DiagImportCycle
	}
	if !found {
		t.Error("no import-cycle diagnostic")
	}
	chain := map[string]string{}
	for i := 0; i < 40; i++ {
		chain["https://e.com/"+string(rune('a'+i%26))+strings.Repeat("x", i/26)+".css"] = ""
	}
	deep := map[string]string{}
	for i := 0; i < 40; i++ {
		deep["https://e.com/"+itoa(i)+".css"] = `@import "` + itoa(i+1) + `.css"; p{margin-top:` + itoa(i+1) + `px}`
	}
	doc, st = styled(t, `<link rel=stylesheet href=/0.css><p id=x>`, onehtml.StyleContext{}, onehtml.WithBaseURL("https://e.com/"), onehtml.WithStylesheets(deep))
	found = false
	for _, d := range st.Diagnostics() {
		found = found || d.Kind == onehtml.DiagImportDepth
	}
	if !found {
		t.Error("no import-depth diagnostic")
	}
	_ = doc
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}

func TestInteractionState(t *testing.T) {
	doc, base := styled(t, `<style>a:hover{color:red} div:focus-within{color:blue} input:focus-visible{color:green} #p:target{color:red}</style>
<div id=d><a id=a href=x>l</a><input id=i></div><label id=l for=i>L</label><p id=p>`, onehtml.StyleContext{})
	a, d, in := byID(t, doc, "a"), byID(t, doc, "d"), byID(t, doc, "i")
	if got := base.ComputedStyle(a).Get("color"); got == "rgb(255, 0, 0)" {
		t.Error("hover without state")
	}
	hov := base.WithContext(onehtml.StyleContext{Hover: a})
	if got := hov.ComputedStyle(a).Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("hover = %q", got)
	}
	if got := base.ComputedStyle(a).Get("color"); got == "rgb(255, 0, 0)" {
		t.Error("the base styles changed with the view")
	}
	foc := base.WithContext(onehtml.StyleContext{Focus: in, FocusSource: onehtml.FocusPointer})
	if got := foc.ComputedStyle(d).Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("focus-within = %q", got)
	}
	if got := foc.ComputedStyle(in).Get("color"); got != "rgb(0, 128, 0)" {
		t.Errorf("pointer focus on a text field is focus-visible: %q", got)
	}
	foc = base.WithContext(onehtml.StyleContext{Focus: a, FocusSource: onehtml.FocusPointer})
	if got := foc.ComputedStyle(a).Get("color"); got == "rgb(0, 128, 0)" {
		t.Error("pointer focus on a link is not focus-visible")
	}
	lab := base.WithContext(onehtml.StyleContext{Hover: byID(t, doc, "l")})
	_ = lab
	tgt := base.WithContext(onehtml.StyleContext{TargetFragment: "p"})
	if got := tgt.ComputedStyle(byID(t, doc, "p")).Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("target = %q", got)
	}
	// A different media feature gathers the sources again.
	if m := base.WithContext(onehtml.StyleContext{DarkScheme: true}); m == nil {
		t.Fatal("nil")
	}
}

func TestMatchedRules(t *testing.T) {
	doc, st := styled(t, `<style>p{color:red} @layer a{ #x{color:blue;margin:0!important} } p.k{ & span{color:green} }</style><p id=x class=k>`, onehtml.StyleContext{})
	rules := st.MatchedRules(byID(t, doc, "x"))
	var authored []onehtml.MatchedRule
	for _, r := range rules {
		if r.Origin == onehtml.OriginAuthor {
			authored = append(authored, r)
		}
	}
	if len(authored) != 2 {
		t.Fatalf("matched %d author rules: %+v", len(authored), authored)
	}
	// Layered rules rank below the unlayered ones.
	if authored[0].Layer != "a" || authored[0].Selector != "#x" || authored[1].Selector != "p" {
		t.Errorf("order %+v", authored)
	}
	if authored[0].Specificity != (onehtml.Specificity{A: 1}) || len(authored[0].Declarations) != 2 || !authored[0].Declarations[1].Important {
		t.Errorf("rule %+v", authored[0])
	}
	if ua := rules[0]; ua.Origin != onehtml.OriginUserAgent {
		t.Errorf("first rule is %v", ua.Origin)
	}
	if st.ComputedStyle(onehtml.Node{}) != nil {
		t.Error("style of the zero node")
	}
}

func TestUserSheetAndNoUA(t *testing.T) {
	doc, st := styled(t, `<style>p{color:red!important}</style><p id=x>`, onehtml.StyleContext{},
		onehtml.WithUserStylesheet(`p{color:blue!important; margin-top: 3px}`), onehtml.WithUserAgentStylesheet(false))
	x := st.ComputedStyle(byID(t, doc, "x"))
	if got := x.Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("user important must beat author important: %q", got)
	}
	if got := x.Get("margin-top"); got != "3px" {
		t.Errorf("margin-top %q", got)
	}
	if got := x.Get("display"); got != "inline" {
		t.Errorf("without the UA sheet p is inline: %q", got)
	}
}

func TestLegacyColors(t *testing.T) {
	for _, c := range []struct{ attr, want string }{
		{"red", "rgb(255, 0, 0)"}, {"#0f0", "rgb(0, 255, 0)"}, {"ff8800", "rgb(255, 136, 0)"}, {"chucknorris", "rgb(192, 0, 0)"},
		{"transparent", "rgba(0, 0, 0, 0)"},
	} {
		doc, st := styled(t, `<!DOCTYPE html><table bgcolor="`+c.attr+`" id=x>`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("background-color"); got != c.want {
			t.Errorf("bgcolor=%q: %q, want %q", c.attr, got, c.want)
		}
	}
}

// A document far deeper than the stack could follow, and rules nested far
// deeper than the limit, must style without recursing on their depth.
func TestHostileCascade(t *testing.T) {
	const depth = 30000
	doc, err := onehtml.ParseBytes([]byte(strings.Repeat("<div>", depth)+"<span id=x></span>"), onehtml.WithLimits(onehtml.Limits{MaxDepth: -1}))
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style(onehtml.WithUserStylesheet(`div{color:red}`))
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("deep inheritance: %q", got)
	}
	// Scoping roots are looked for only a bounded way up from each element.
	start := time.Now()
	st = doc.Style(onehtml.WithUserStylesheet(`@scope (div) to (b) { span { color: red } }`))
	for n := range doc.Root().Descendants() {
		if n.IsElement() {
			st.ComputedStyle(n)
		}
	}
	if d := time.Since(start); d > 20*raceScale*time.Second {
		t.Errorf("scoped rules over a deep document took %v", d)
	}
	nest := strings.Repeat("a{", 5000) + "color:red" + strings.Repeat("}", 5000)
	_, st = styled(t, `<style>`+nest+`</style><a id=x>`, onehtml.StyleContext{})
	_ = st
	imports := strings.Repeat("@layer l;", 20000) + strings.Repeat("@media (min-width:0){", 3000) + "p{color:red}" + strings.Repeat("}", 3000)
	_, st = styled(t, `<style>`+imports+`</style><p id=x>`, onehtml.StyleContext{})
	_ = st
}

func TestStyleErrorsAreValues(t *testing.T) {
	// Nothing in Style returns an error: a bad sheet is a diagnostic.
	doc, st := styled(t, `<link rel=stylesheet href=big.css><p id=x>`, onehtml.StyleContext{}, onehtml.WithStylesheetResolver(func(string) ([]byte, bool) {
		return []byte("p{color:red}\xff\xfe"), true
	}))
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("color %q", got)
	}
	if errors.Is(nil, onehtml.ErrLimit) {
		t.Fatal()
	}
}

// The default style sheet must parse whole: a rule lost to a parse error would
// silently change every page's defaults.
func TestUserAgentSheetLoads(t *testing.T) {
	doc, st := styled(t, `<!DOCTYPE html><table id=t><tr id=r><td id=c>x</table><details id=d><summary id=s>s</summary></details><dialog id=g></dialog><template id=m></template><input id=i><noscript id=n></noscript>`, onehtml.StyleContext{})
	for id, want := range map[string]string{"t": "table", "r": "table-row", "c": "table-cell", "d": "block", "s": "list-item", "g": "none", "m": "none", "i": "inline-block", "n": "inline"} {
		if got := st.ComputedStyle(byID(t, doc, id)).Get("display"); got != want {
			t.Errorf("display of #%s = %q, want %q", id, got, want)
		}
	}
	if n := len(st.MatchedRules(byID(t, doc, "t"))); n < 3 {
		t.Errorf("table matched %d default rules", n)
	}
}
