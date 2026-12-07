package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// sizes answers container sizes by element id.
func sizes(m map[string][2]float64) onehtml.ContainerSizer {
	return onehtml.ContainerSizes(func(n onehtml.Node) (float64, float64, bool) {
		id, _ := n.Get("id")
		v, ok := m[id]
		return v[0], v[1], ok
	})
}

func TestContainerQueries(t *testing.T) {
	c400 := sizes(map[string][2]float64{"c": {400, 200}})
	const base = `<style>.c{container-type:inline-size;width:400px}</style>`
	type tc struct {
		name, html, prop, want string
		ctx                    onehtml.StyleContext
	}
	withSizes := onehtml.StyleContext{Containers: c400}
	for _, c := range []tc{
		{"min-width matches", base + `<style>@container (min-width: 300px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"min-width fails", base + `<style>@container (min-width: 500px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "0px", withSizes},
		{"no sizes: never matches", base + `<style>@container (min-width: 1px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "0px", onehtml.StyleContext{}},
		{"range syntax", base + `<style>@container (300px < width <= 400px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"inline-size feature", base + `<style>@container (inline-size = 400px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"height is not contained by an inline-size container", base + `<style>@container (min-height: 1px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "0px", withSizes},
		{"not of unknown is unknown", base + `<style>@container not (min-height: 1px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "0px", withSizes},
		{"and", base + `<style>@container (min-width: 300px) and (max-width: 500px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"or", base + `<style>@container (min-width: 900px) or (max-width: 500px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"not", base + `<style>@container not (min-width: 900px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"em is the container's font size", `<style>.c{container-type:inline-size;font-size:10px}</style><style>@container (min-width: 40em){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"nested in a style rule", base + `<style>.q{@container (min-width: 300px){text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"nested @container rules both hold", base + `<style>@container (min-width: 300px){@container (max-width: 350px){.q{text-indent:1px}}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "0px", withSizes},
		{"the element is not its own container", base + `<style>@container (min-width: 300px){.c{text-indent:1px}}</style><div class=c id=x>`, "text-indent", "0px", onehtml.StyleContext{Containers: sizes(map[string][2]float64{"x": {400, 1}})}},
		{"named container", `<style>.c{container: card / inline-size}.d{container-type:inline-size}</style><style>@container card (min-width: 300px){.q{text-indent:1px}}</style><div class=c id=c><div class=d id=d><p class=q id=x>`, "text-indent", "1px", onehtml.StyleContext{Containers: sizes(map[string][2]float64{"c": {400, 1}, "d": {100, 1}})}},
		{"unnamed query finds the nearest container", `<style>.c{container: card / inline-size}.d{container-type:inline-size}</style><style>@container (min-width: 300px){.q{text-indent:1px}}</style><div class=c id=c><div class=d id=d><p class=q id=x>`, "text-indent", "0px", onehtml.StyleContext{Containers: sizes(map[string][2]float64{"c": {400, 1}, "d": {100, 1}})}},
		{"unknown name", base + `<style>@container nope (min-width: 300px){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "0px", withSizes},
		{"non-container ancestors are skipped", base + `<style>@container (min-width: 300px){.q{text-indent:1px}}</style><div class=c id=c><section><p class=q id=x>`, "text-indent", "1px", withSizes},
		{"style query on a custom property", `<style>.c{--theme:dark}</style><style>@container style(--theme: dark){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", onehtml.StyleContext{}},
		{"style query that fails", `<style>.c{--theme:light}</style><style>@container style(--theme: dark){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "0px", onehtml.StyleContext{}},
		{"style query: not", `<style>.c{--theme:light}</style><style>@container not style(--theme: dark){.q{text-indent:1px}}</style><div class=c id=c><p class=q id=x>`, "text-indent", "1px", onehtml.StyleContext{}},
		{"style query: inherited property", `<style>#c{--theme:dark}</style><style>@container style(--theme: dark){.q{text-indent:1px}}</style><div id=c><section><p class=q id=x>`, "text-indent", "1px", onehtml.StyleContext{}},
		{"cqw", base + `<style>.q{width:10cqw}</style><div class=c id=c><p class=q id=x>`, "width", "40px", withSizes},
		{"cqi", base + `<style>.q{width:10cqi}</style><div class=c id=c><p class=q id=x>`, "width", "40px", withSizes},
		{"cqh falls back to the small viewport on an inline-size container", base + `<style>.q{width:10cqh}</style><div class=c id=c><p class=q id=x>`, "width", "72px", withSizes},
		{"cq units without any container", `<style>.q{width:10cqw}</style><p class=q id=x>`, "width", "128px", withSizes},
		{"cq units without a sizer", base + `<style>.q{width:10cqw}</style><div class=c id=c><p class=q id=x>`, "width", "128px", onehtml.StyleContext{}},
		{"size container answers cqh and cqmin", `<style>.c{container-type:size}.q{width:10cqh;height:10cqmin}</style><div class=c id=c><p class=q id=x>`, "width", "20px", withSizes},
		{"cqmin", `<style>.c{container-type:size}.q{width:10cqmin}</style><div class=c id=c><p class=q id=x>`, "width", "20px", withSizes},
		{"cqmax in calc", `<style>.c{container-type:size}.q{width:calc(10cqmax + 1px)}</style><div class=c id=c><p class=q id=x>`, "width", "41px", withSizes},
		{"cq unit through var", `<style>.c{container-type:size}.q{--w:10cqw;width:var(--w)}</style><div class=c id=c><p class=q id=x>`, "width", "40px", withSizes},
		{"pseudo-element looks from its originating element", base + `<style>@container (min-width: 300px){.c::before{content:"a"}}</style><div class=c id=c>`, "pseudo", "\"a\"", withSizes},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, c.ctx)
			got := ""
			if c.prop == "pseudo" {
				got = st.PseudoStyle(byID(t, doc, "c"), "before").Get("content")
			} else {
				got = st.ComputedStyle(byID(t, doc, "x")).Get(c.prop)
			}
			if got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

func TestContainerVerticalWritingMode(t *testing.T) {
	// In a vertical writing mode the inline size is the height: an
	// inline-size container answers height and inline-size, not width.
	html := `<style>.c{container-type:inline-size;writing-mode:vertical-rl}
@container (min-height: 300px){.a{text-indent:1px}}
@container (min-width: 1px){.b{text-indent:2px}}
@container (min-inline-size: 300px){.d{text-indent:3px}}</style>
<div class=c id=c><p class=a id=a><p class=b id=b><p class=d id=d>`
	doc, st := styled(t, html, onehtml.StyleContext{Containers: sizes(map[string][2]float64{"c": {50, 400}})})
	for id, want := range map[string]string{"a": "1px", "b": "0px", "d": "3px"} {
		if got := st.ComputedStyle(byID(t, doc, id)).Get("text-indent"); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
}

func TestWithContainerSizes(t *testing.T) {
	html := `<style>.c{container-type:inline-size}
@container (min-width: 300px){.q{text-indent:1px}}
.q{width:10cqw}</style>
<div class=c id=c><p class=q id=x></p><p id=y></p></div><div class=c id=e><p class=q id=z></p></div>`
	doc, st := styled(t, html, onehtml.StyleContext{})
	x, y, z := byID(t, doc, "x"), byID(t, doc, "y"), byID(t, doc, "z")
	for _, n := range []onehtml.Node{x, y, z} {
		st.ComputedStyle(n)
	}
	if got := st.ComputedStyle(x).Get("text-indent"); got != "0px" {
		t.Fatalf("before sizes: %q", got)
	}
	// Layout measured the first container only.
	ns, changed := st.WithContainerSizes(sizes(map[string][2]float64{"c": {400, 50}}))
	if len(changed) != 1 {
		t.Fatalf("changed = %d nodes, want just x", len(changed))
	}
	if id, _ := changed[0].Get("id"); id != "x" {
		t.Errorf("changed %q, want x", id)
	}
	if got := ns.ComputedStyle(x).Get("text-indent"); got != "1px" {
		t.Errorf("after sizes: %q", got)
	}
	if got := ns.ComputedStyle(x).Get("width"); got != "40px" {
		t.Errorf("cqw after sizes: %q", got)
	}
	if got := ns.ComputedStyle(z).Get("width"); got != "128px" {
		t.Errorf("unmeasured container's child: %q", got)
	}
	// The receiver still describes the old sizes.
	if got := st.ComputedStyle(x).Get("text-indent"); got != "0px" {
		t.Errorf("receiver changed: %q", got)
	}
	// Same sizes again: nothing to restyle.
	if _, again := ns.WithContainerSizes(sizes(map[string][2]float64{"c": {400, 50}})); len(again) != 0 {
		t.Errorf("unchanged sizes restyled %d elements", len(again))
	}
	// A resize below the threshold restyles it back.
	ns2, changed := ns.WithContainerSizes(sizes(map[string][2]float64{"c": {200, 50}}))
	if len(changed) != 1 || ns2.ComputedStyle(x).Get("text-indent") != "0px" {
		t.Errorf("resize: %d changed, text-indent %q", len(changed), ns2.ComputedStyle(x).Get("text-indent"))
	}
	// A new container size matching the incremental result of a fresh computation.
	fresh := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Containers: sizes(map[string][2]float64{"c": {200, 50}, "e": {500, 1}})}))
	ns3, _ := ns2.WithContainerSizes(sizes(map[string][2]float64{"c": {200, 50}, "e": {500, 1}}))
	for _, n := range []onehtml.Node{x, y, z} {
		for _, p := range []string{"text-indent", "width"} {
			if a, b := ns3.ComputedStyle(n).Get(p), fresh.ComputedStyle(n).Get(p); a != b {
				t.Errorf("incremental %s = %q, fresh %q", p, a, b)
			}
		}
	}
}

// A container query unit in font-size measures the element's container.
func TestContainerUnitInFontSize(t *testing.T) {
	doc, st := styled(t, `<style>.c{container-type:inline-size}.q{font-size:10cqw;width:2em}</style><div class=c id=c><p class=q id=x></p></div>`,
		onehtml.StyleContext{Containers: sizes(map[string][2]float64{"c": {400, 200}})})
	cs := st.ComputedStyle(byID(t, doc, "x"))
	if got := cs.Get("font-size"); got != "40px" {
		t.Errorf("font-size = %q, want 40px", got)
	}
	if got := cs.Get("width"); got != "80px" {
		t.Errorf("width = %q, want 80px", got)
	}
}
