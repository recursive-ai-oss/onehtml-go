package onehtml

import (
	"slices"
	"strings"
	"testing"
)

// bruteMatch finds the matching rules by trying every selector of every rule:
// the oracle for the index that matchRules uses.
func (s *Styles) bruteMatch(n Node) []matchedRule {
	var out []matchedRule
	for _, rs := range s.eng.sets {
		base := len(out)
		for _, r := range rs.rules {
			var best *matchedRule
			for i, c := range r.sel.items {
				if c.never || c.pseudo != nil {
					continue
				}
				e := &entry{r, int32(i), c.spec}
				if ok, prox := s.itemMatches(e, n); ok && (best == nil || c.spec.Compare(best.spec) > 0) {
					best = &matchedRule{r, c.spec, prox}
				}
			}
			if best != nil {
				out = append(out, *best)
			}
		}
		slices.SortStableFunc(out[base:], func(a, b matchedRule) int { return cmp32(a.r.order, b.r.order) })
	}
	return out
}

func checkIndex(t testing.TB, doc *Document, st *Styles) {
	st.mu.Lock()
	defer st.mu.Unlock()
	for n := range doc.Root().Descendants() {
		if n.Kind() != ElementNode {
			continue
		}
		st.matchRules(n)
		got := slices.Clone(st.matched)
		want := st.bruteMatch(n)
		if !slices.Equal(got, want) {
			t.Fatalf("index and brute force disagree on <%s>: %d vs %d rules", n.Name(), len(got), len(want))
		}
		_ = st.get(n.id)
	}
}

// FuzzCascade styles a random document with a random stylesheet: nothing may
// panic or hang, and the rule index must agree with trying every rule.
func FuzzCascade(f *testing.F) {
	docs := []string{
		`<div id=a class="x y"><p class=y>1<p>2<span></span></div><ul><li>1<li class=m style="color:red">2</ul><a href=x>l</a>`,
		`<table><tr><td id=t>a<td lang=fr>b</table><svg><rect stroke-width=2></svg><font color=red size=3>f</font><body bgcolor=blue>`,
	}
	sheets := []string{
		`@position-try --a{top:anchor(--x bottom, 3px);width:anchor-size(self-block);margin:calc(anchor-size(width)*2);position-area:top span-all} @position-try --a{inset:anchor(top) anchor(left)} p{left:max(anchor(--a right),calc(10% + anchor(left)));min-width:anchor-size(--b inline, 5%);line-clamp:3 "x" -webkit-legacy;-webkit-line-clamp:2;list-style-type:symbols(numeric "a" "b");background:0 0 1em url(a) repeat-x;box-shadow:1px 1px;text-shadow:inherit}`,
		`p{color:red} .y{margin:1px!important} #a>p:nth-child(2){color:blue} @layer a,b; @layer b{p{color:green}} @layer a{p{color:red!important}}`,
		`div{ & p{color:red} .y &{color:blue} > span{color:green} @media (min-width:500px){color:red} color:blue }`,
		`@import "x.css" layer(z); @supports (display:grid){li{display:grid}} @media (400px<=width<=2000px){a{color:red}} :is(ul,ol)>li:has(+ .m){color:blue}`,
		`p{writing-mode:vertical-rl;margin-inline-start:1px;white-space:pre;text-wrap:balance} p::selection{color:red;width:1px} input::-webkit-slider-thumb{color:red} li::marker{color:blue} input:checked+label{color:red} ::placeholder{color:red}`,
		`@layer{a{color:red}} @layer x.y{@layer z{p{color:blue}}} td,svg|rect{fill:red} [lang|=fr]{color:red} * {--v:1px} p{margin:var(--v)}`,
		`div,ul{container:card / inline-size} p{container-type:size;width:10cqw;height:calc(2cqmin + 1px)} @container card (min-width:100px){p{color:red} @container not (max-height:50px) or style(--v){span{color:blue}}} @container style(--v:1px){a{color:green}} div::before{content:attr(id)}`,
		`* {container-type:size;--v:1px} @container (min-width: 1em) and (aspect-ratio > 1/2){*{width:attr(title px, 3cqi);color:attr(class type(<color>), red)}} @container (orientation: portrait){p::marker{color:blue}}`,
		`@foo bar; @media; p!{x} @import "a.css"; a:visited{color:red} a:target-current::scroll-marker:target-current{color:red} #m::column::scroll-marker-group{color:blue} div::scroll-button(*):disabled{color:red} meter:optimum::slider-fill{width:1px} meter::-webkit-meter-optimum-value{color:red} p{content:counter(x,none) counters(x,".",symbols(cyclic),) counter(ab,decimal);overflow:overlay;scroll-marker-group:before links;color:color-mix(in oklch,lch(50% none none),red)}`,
	}
	for _, d := range docs {
		for _, s := range sheets {
			f.Add([]byte(d), s, byte(0))
			f.Add([]byte(d), s, byte(1))
			f.Add([]byte(d), s, byte(8))
		}
	}
	f.Fuzz(func(t *testing.T, doc []byte, sheet string, mode byte) {
		if len(doc) > 4096 || len(sheet) > 4096 {
			t.Skip()
		}
		d, err := ParseBytes(doc, WithLimits(Limits{MaxDepth: 256, MaxNodes: 1 << 14}))
		if err != nil {
			return
		}
		var ctx StyleContext
		if mode&1 != 0 {
			ctx = StyleContext{DarkScheme: true, ViewportWidth: 700}
		}
		if first := d.Body().FirstChild(); first.Valid() && mode&2 != 0 {
			ctx.Hover = first
		}
		if first := d.Body().FirstChild(); first.Valid() && mode&4 != 0 {
			ctx.Forms = FormStates{}.WithChecked(first, true).WithDisabled(first, true)
		}
		sizer := ContainerSizes(func(n Node) (float64, float64, bool) {
			return float64(int(n.id) * 37 % 900), float64(int(n.id) * 53 % 600), n.id%7 != 3
		})
		if mode&8 != 0 {
			ctx.Containers = sizer
		}
		st := d.Style(WithStyleContext(ctx), WithUserStylesheet(sheet), WithStylesheets(map[string]string{"x.css": sheet}),
			WithStyleLimits(StyleLimits{MaxRules: 50, MaxLayers: 3}),
			WithDeclarationFilter(func(p, v string) bool { return len(v)%7 != 3 }))
		checkIndex(t, d, st)
		for n := range d.Root().Descendants() {
			if n.Kind() == ElementNode {
				cs := st.ComputedStyle(n)
				_ = cs.Get("color")
				_ = cs.Get("margin-left")
				_ = cs.Get("display")
				_, _ = cs.Source("color")
				for _, k := range []string{"before", "marker", "selection", "placeholder", "slider-thumb"} {
					st.PseudoStyle(n, k).Get("color")
				}
			}
		}
		if mode&8 != 0 {
			// Restyling under other sizes agrees with computing them afresh.
			other := ContainerSizes(func(n Node) (float64, float64, bool) {
				return float64(int(n.id) * 41 % 700), float64(int(n.id) * 29 % 500), n.id%5 != 1
			})
			ns, _ := st.WithContainerSizes(other)
			ctx.Containers = other
			fresh := d.Style(WithStyleContext(ctx), WithUserStylesheet(sheet), WithStylesheets(map[string]string{"x.css": sheet}),
				WithStyleLimits(StyleLimits{MaxRules: 50, MaxLayers: 3}),
				WithDeclarationFilter(func(p, v string) bool { return len(v)%7 != 3 }))
			for n := range d.Root().Descendants() {
				if n.Kind() != ElementNode {
					continue
				}
				for _, p := range []string{"color", "width", "height", "margin-left", "display"} {
					if a, b := ns.ComputedStyle(n).Get(p), fresh.ComputedStyle(n).Get(p); a != b {
						t.Fatalf("<%s> %s: restyled %q, fresh %q", n.Name(), p, a, b)
					}
				}
			}
		}
	})
}

func TestIndexAgreesWithBruteForce(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 60; i++ {
		sb.WriteString(`<div id=d` + itoaT(i) + ` class="c` + itoaT(i%5) + ` k"><p class=c` + itoaT(i%3) + ` lang=en title=t>t<span data-x></span><a href=u>l</a></div>`)
	}
	d, err := ParseBytes([]byte(sb.String()))
	if err != nil {
		t.Fatal(err)
	}
	css := `.c1{color:red} #d7{color:blue} div>p.c2{margin:0} [data-x]{display:block} a:link{color:green} p[title]{x:y}
	div:nth-child(3n) p, .k span{color:red} * {--q:1} :is(.c1,.c2) a{color:blue} @layer a{p{color:red}} div{& p.c0{color:red} .k &{margin:1px}}`
	st := d.Style(WithUserStylesheet(css))
	checkIndex(t, d, st)
	// The same sheet as the page's own.
	d2, _ := ParseBytes([]byte(`<style>` + css + `</style>` + sb.String()))
	checkIndex(t, d2, d2.Style())
}

func itoaT(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}
