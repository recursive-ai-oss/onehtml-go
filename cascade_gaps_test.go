package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// The list box rule of the Rendering section must not reach a drop-down box.
func TestSelectListBoxRules(t *testing.T) {
	for _, c := range []struct{ name, html, want string }{
		{"plain select", `<select id=x></select>`, "auto"},
		{"size 1", `<select id=x size=1></select>`, "auto"},
		{"size 0", `<select id=x size=0></select>`, "auto"},
		{"size 2", `<select id=x size=2></select>`, "48px"},
		{"multiple", `<select id=x multiple></select>`, "96px"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, onehtml.StyleContext{})
			cs := st.ComputedStyle(byID(t, doc, "x"))
			if got := cs.Get("block-size"); got != c.want {
				t.Errorf("block-size = %q, want %s", got, c.want)
			}
			// Base appearance is opt-in: its rules do not reshape a select.
			if got := cs.Get("display"); got != "inline-block" {
				t.Errorf("display = %q, want inline-block", got)
			}
			if got := cs.Get("min-inline-size"); got != "auto" && got != "0px" {
				t.Errorf("min-inline-size = %q, want the initial value", got)
			}
		})
	}
}

// attr(<name> url) is a <url> inside target-counter() and kin (CSS GCPM 3).
func TestAttrURLInTargetCounter(t *testing.T) {
	for _, c := range []struct{ name, css, want string }{
		{"target-counter", `content: target-counter(attr(href url), page)`, `target-counter(url("#sec"), page)`},
		{"target-counters", `content: "p. " target-counters(attr(href url), page, ".")`, `"p. " target-counters(url("#sec"), page, ".")`},
		{"target-text", `content: target-text(attr(href url), before)`, `target-text(url("#sec"), before)`},
		{"not a URL elsewhere", `content: attr(href url)`, `normal`},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, `<style>a::after{`+c.css+`}</style><a id=x href="#sec">`, onehtml.StyleContext{})
			got := st.PseudoStyle(byID(t, doc, "x"), "after").Get("content")
			if got != c.want {
				t.Errorf("content = %q, want %q", got, c.want)
			}
		})
	}
}

// @container takes a comma-separated list; the rule applies when any item
// holds, each against the container its own name selects.
func TestContainerConditionList(t *testing.T) {
	ctx := onehtml.StyleContext{Containers: sizes(map[string][2]float64{"c": {400, 200}, "d": {100, 200}})}
	const base = `<style>.c{container: card / inline-size}.d{container: side / inline-size}</style>`
	const dom = `<div class=c id=c><div class=d id=d><p class=q id=x>`
	for _, c := range []struct{ name, query, want string }{
		{"second item holds", `(min-width: 900px), (max-width: 500px)`, "1px"},
		{"first item holds", `(min-width: 20px), (min-width: 900px)`, "1px"},
		{"no item holds", `(min-width: 900px), (min-width: 800px)`, "0px"},
		{"names per item", `card (min-width: 300px), side (min-width: 300px)`, "1px"},
		{"names per item, none hold", `card (min-width: 500px), side (min-width: 300px)`, "0px"},
		{"trailing comma is invalid", `(min-width: 20px),`, "0px"},
		{"empty item is invalid", `(min-width: 20px),, (min-width: 20px)`, "0px"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, base+`<style>@container `+c.query+`{.q{text-indent:1px}}</style>`+dom, ctx)
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("text-indent"); got != c.want {
				t.Errorf("text-indent = %q, want %q", got, c.want)
			}
		})
	}
}

// Container query units inside image values resolve against the element's
// containers once their sizes are known (Containment 3, "Container Relative
// Lengths"); until then the text is kept.
func TestContainerUnitsInImages(t *testing.T) {
	ctx := onehtml.StyleContext{Containers: sizes(map[string][2]float64{"c": {400, 200}})}
	const dom = `<style>.c{container-type:size}</style><div class=c id=c><p id=x style="`
	for _, c := range []struct{ name, decl, prop, want string }{
		{"linear stops", `background-image:linear-gradient(red 10cqw, blue 50cqh)`, "background-image", "linear-gradient(red 40px, blue 100px)"},
		{"radial", `background-image:radial-gradient(circle 5cqw at 10cqw 20cqi, red, blue)`, "background-image", "radial-gradient(circle 20px at 40px 80px, red, blue)"},
		{"conic", `background-image:conic-gradient(from 10deg at 10cqw 5cqh, red, blue)`, "background-image", "conic-gradient(from 10deg at 40px 10px, red, blue)"},
		{"min and max", `background-image:linear-gradient(red 5cqmin, blue 10cqmax)`, "background-image", "linear-gradient(red 10px, blue 40px)"},
		{"in calc", `background-image:linear-gradient(red calc(10cqw + 1px), blue)`, "background-image", "linear-gradient(red calc(40px + 1px), blue)"},
		{"background shorthand", `background:linear-gradient(green 5cqw, blue)`, "background-image", "linear-gradient(green 20px, blue)"},
		{"mask", `mask-image:linear-gradient(red 10cqw, blue)`, "mask-image", "linear-gradient(red 40px, blue)"},
		{"nested in image-set", `background-image:image-set(linear-gradient(red 10cqw, blue) 1x)`, "background-image", "image-set(linear-gradient(red 40px, blue) 1x)"},
		{"other units stay", `background-image:linear-gradient(red 10px, blue 5vw)`, "background-image", "linear-gradient(red 10px, blue 5vw)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, dom+c.decl+`">`, ctx)
			if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
	t.Run("no sizes", func(t *testing.T) {
		doc, st := styled(t, dom+`background-image:linear-gradient(red 10cqw, blue)">`, onehtml.StyleContext{})
		if got, want := st.ComputedStyle(byID(t, doc, "x")).Get("background-image"), "linear-gradient(red 10cqw, blue)"; got != want {
			t.Errorf("background-image = %q, want %q", got, want)
		}
	})
}

// In an HTML document an attr() name matches an HTML element's attribute
// ignoring ASCII case, and nothing beyond ASCII (HTML, attribute names).
func TestAttrNameCase(t *testing.T) {
	for _, c := range []struct{ name, html, want string }{
		{"upper in attr()", `<style>a::after{content:attr(DATA-X)}</style><a id=x data-x=1>`, `"1"`},
		{"upper in markup", `<style>a::after{content:attr(data-x)}</style><a id=x DATA-X=1>`, `"1"`},
		{"not beyond ASCII", `<style>a::after{content:attr(data-ß)}</style><a id=x data-SS=1>`, `""`},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, onehtml.StyleContext{})
			if got := st.PseudoStyle(byID(t, doc, "x"), "after").Get("content"); got != c.want {
				t.Errorf("content = %q, want %q", got, c.want)
			}
		})
	}
}
