package validation_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

// realisticPage is a few hundred elements of the kind a content page has:
// navigation, a form, a table, images, links, ARIA and inline styles, with a
// handful of accessibility problems.
var realisticPage = buildPage(40)

func buildPage(sections int) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Example page</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>body{font:16px/1.5 sans-serif;color:#222;background:#fff} a{color:#06c} .muted{color:#999} .card{background:#f4f4f4;padding:1em}</style></head><body>
<header><nav aria-label="Main"><ul><li><a href="/">Home</a></li><li><a href="/about">About</a></li><li><a href="/contact">Contact</a></li></ul></nav></header><main>`)
	for i := 0; i < sections; i++ {
		fmt.Fprintf(&b, `<section class="card" aria-labelledby="h%[1]d"><h2 id="h%[1]d">Section %[1]d</h2>
<p>Some paragraph text with a <a href="/s/%[1]d">link</a> and <span class="muted">muted text</span>.</p>
<img src="/img/%[1]d.png" alt="Picture %[1]d"><img src="/img/d%[1]d.png">
<form><label for="n%[1]d">Name</label><input id="n%[1]d" autocomplete="name"><input type="email" autocomplete="mail">
<button type="submit">Send</button><button></button></form>
<table><tr><th>Item</th><th>Qty</th></tr><tr><td>Apples</td><td>%[1]d</td></tr></table>
<div role="button" tabindex="0" aria-pressed="false">Toggle</div></section>`, i)
	}
	b.WriteString(`</main><footer><p style="color:#777;background:#eee">Footer text</p></footer></body></html>`)
	return b.String()
}

// BenchmarkCheck runs every built-in rule over the realistic page, including
// building the cascade and the accessibility tree.
func BenchmarkCheck(b *testing.B) {
	doc, err := onehtml.ParseBytes([]byte(realisticPage))
	if err != nil {
		b.Fatal(err)
	}
	c, _ := validation.New()
	rep, err := c.Check(context.Background(), doc)
	if err != nil || rep.Count(validation.Failed) == 0 {
		b.Fatalf("check: %v, %d failures", err, rep.Count(validation.Failed))
	}
	b.SetBytes(int64(len(realisticPage)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := c.Check(context.Background(), doc); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCheckContrast isolates the contrast rules, the most style-hungry.
func BenchmarkCheckContrast(b *testing.B) {
	doc, _ := onehtml.ParseBytes([]byte(realisticPage))
	c, _ := validation.New(validation.WithRuleIDs("color-contrast"))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := c.Check(context.Background(), doc); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExportSARIF(b *testing.B) {
	doc, _ := onehtml.ParseBytes([]byte(realisticPage))
	rep, _ := validation.Check(doc)
	b.ReportAllocs()
	for b.Loop() {
		var sb strings.Builder
		if err := rep.WriteSARIF(&sb, validation.ExportOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}
