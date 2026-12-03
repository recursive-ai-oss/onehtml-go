package onehtml_test

import (
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

const exampleStyled = `<!DOCTYPE html>
<style>
  body { color: #333; font-size: 20px }
  h1 { color: navy }
  .note { color: gray; margin-left: 2em }
  @media (min-width: 800px) { .note { color: black } }
</style>
<h1 id=title>Title</h1><p class=note id=n style="padding-top: 1em">A note</p>`

// The happy path: style the document and read computed values, as
// getComputedStyle gives them.
func ExampleDocument_Style() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleStyled))
	styles := doc.Style()
	title, _ := doc.SelectFirst("#title")
	note, _ := doc.SelectFirst("#n")
	fmt.Println(styles.ComputedStyle(title).Get("color"), styles.ComputedStyle(title).Get("font-weight"))
	fmt.Println(styles.ComputedStyle(note).Get("margin-left"), styles.ComputedStyle(note).Get("padding-top"))
	// Output:
	// rgb(0, 0, 128) 700
	// 40px 20px
}

// Media features and the viewport come from the StyleContext.
func ExampleStyleContext() {
	doc, _ := onehtml.Parse(strings.NewReader(exampleStyled))
	note, _ := doc.SelectFirst("#n")
	for _, width := range []float64{500, 1000} {
		styles := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{ViewportWidth: width}))
		fmt.Println(width, styles.ComputedStyle(note).Get("color"))
	}
	// Output:
	// 500 rgb(128, 128, 128)
	// 1000 rgb(0, 0, 0)
}

// Linked style sheets come from the caller, by absolute URL. The library never
// fetches; a sheet the caller lacks is a diagnostic.
func ExampleWithStylesheets() {
	doc, _ := onehtml.Parse(strings.NewReader(`<link rel=stylesheet href=site.css><link rel=stylesheet href=gone.css><p id=p>`))
	styles := doc.Style(onehtml.WithBaseURL("https://example.com/docs/page.html"),
		onehtml.WithStylesheets(map[string]string{"https://example.com/docs/site.css": "p { color: green }"}))
	p, _ := doc.SelectFirst("#p")
	fmt.Println(styles.ComputedStyle(p).Get("color"))
	for _, d := range styles.Diagnostics() {
		fmt.Println(d.Kind, d.URL)
	}
	// Output:
	// rgb(0, 128, 0)
	// missing-stylesheet https://example.com/docs/gone.css
}

// Interaction state is part of the context; changing it keeps the parsed rules.
func ExampleStyles_WithContext() {
	doc, _ := onehtml.Parse(strings.NewReader(`<style>a { color: blue } a:hover { color: red }</style><a id=a href=x>x</a>`))
	styles := doc.Style()
	a, _ := doc.SelectFirst("#a")
	fmt.Println(styles.ComputedStyle(a).Get("color"))
	hovered := styles.WithContext(onehtml.StyleContext{Hover: a})
	fmt.Println(hovered.ComputedStyle(a).Get("color"))
	// Output:
	// rgb(0, 0, 255)
	// rgb(255, 0, 0)
}

// The low level: which rules matched, in cascade order, with their origin,
// layer, specificity and declarations.
func ExampleStyles_MatchedRules() {
	doc, _ := onehtml.Parse(strings.NewReader(`<!DOCTYPE html><style>@layer base { p { color: red } } p.k { color: blue; margin: 0 !important }</style><p class=k id=p>`))
	styles := doc.Style()
	p, _ := doc.SelectFirst("#p")
	for _, r := range styles.MatchedRules(p) {
		if r.Origin != onehtml.OriginAuthor {
			continue
		}
		fmt.Printf("%q layer=%q specificity=%v", r.Selector, r.Layer, r.Specificity)
		for _, d := range r.Declarations {
			fmt.Printf(" %s:%s", d.Name, d.Value)
			if d.Important {
				fmt.Print("!")
			}
		}
		fmt.Println()
	}
	// Output:
	// "p" layer="base" specificity={0 0 1} color:red
	// "p.k" layer="" specificity={0 1 1} color:blue margin:0!
}

func ExampleStyles_Registrations() {
	doc, _ := onehtml.Parse(strings.NewReader(`<!DOCTYPE html>
<style>
  @property --gap { syntax: "<length>"; inherits: false; initial-value: 4px }
  .box { margin-left: var(--gap) }
  .wide { --gap: calc(2px + 1em) }
</style>
<div class=box id=a><p class="box wide" id=b>`))
	styles := doc.Style()
	for _, r := range styles.Registrations() {
		fmt.Printf("%s %s inherits=%v initial=%s\n", r.Name, r.Syntax, r.Inherits, r.InitialValue)
	}
	for _, id := range []string{"a", "b"} {
		cs := styles.ComputedStyle(doc.ElementByID(id))
		fmt.Println(id, cs.Get("--gap"), cs.Get("margin-left"))
	}
	// Output:
	// --gap <length> inherits=false initial=4px
	// a 4px 4px
	// b 18px 18px
}

func ExampleWithFontMetrics() {
	doc, _ := onehtml.Parse(strings.NewReader(`<!DOCTYPE html>
<p id=a style="font: 20px Inter; margin-left: 2ex; padding-left: 3ch">`))
	// The library has no fonts: the caller says how big the x-height and the
	// zero are in the face it will draw the text with.
	inter := func(q onehtml.FontQuery) onehtml.FontMetrics {
		if q.Families[0] == "Inter" {
			return onehtml.FontMetrics{XHeight: 0.55, ZeroAdvance: 0.62}
		}
		return onehtml.FontMetrics{}
	}
	for _, styles := range []*onehtml.Styles{doc.Style(), doc.Style(onehtml.WithFontMetrics(inter))} {
		cs := styles.ComputedStyle(doc.ElementByID("a"))
		fmt.Println(cs.Get("margin-left"), cs.Get("padding-left"))
	}
	// Output:
	// 20px 30px
	// 22px 37.2px
}

func ExampleStyles_InvalidDeclarations() {
	doc, _ := onehtml.Parse(strings.NewReader(`<!DOCTYPE html>
<style>
  p { --pad: 4px; padding: var(--pad) var(--missing); width: var(--pad) var(--pad) }
</style>
<p id=a>`))
	for n, d := range doc.Style().InvalidDeclarations() {
		id, _ := n.Get("id")
		fmt.Printf("%s %s: %s (%s)\n", id, d.Property, d.Value, d.Source.Selector)
	}
	// Output:
	// a padding: var(--pad) var(--missing) (p)
	// a width: var(--pad) var(--pad) (p)
}
