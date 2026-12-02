package validation_test

import (
	"bytes"
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

// A report is written in four shapes with the same call and the same options:
// the native results document, the shape of axe-core's results, SARIF 2.1.0
// and the EARL implementation report. Options an export has no use for are
// ignored, and each export gives the same bytes every time.
func ExampleReport_WriteJSON() {
	doc, _ := onehtml.ParseBytes([]byte(`<!DOCTYPE html><html lang=en><head><title>T</title></head><body><img src=a.png></body></html>`))
	rep, _ := validation.Check(doc, validation.WithRuleIDs("image-alt"))

	opts := []validation.ExportOption{validation.WithExportURL("https://example.com/")}
	exports := []struct {
		name  string
		write func(*bytes.Buffer) error
		has   string
	}{
		{"native", func(b *bytes.Buffer) error { return rep.WriteJSON(b, opts...) }, `"format":"onehtml-results"`},
		{"axe", func(b *bytes.Buffer) error { return rep.WriteAxeJSON(b, opts...) }, `"violations":[{`},
		{"sarif", func(b *bytes.Buffer) error { return rep.WriteSARIF(b, opts...) }, `"version":"2.1.0"`},
		{"earl", func(b *bytes.Buffer) error { return rep.WriteEARL(b, opts...) }, `"outcome":"earl:failed"`},
	}
	for _, e := range exports {
		var buf bytes.Buffer
		if err := e.write(&buf); err != nil {
			panic(err)
		}
		fmt.Println(e.name, strings.Contains(buf.String(), e.has), strings.Contains(buf.String(), "https://example.com/"))
	}
	// Output:
	// native true true
	// axe true true
	// sarif true true
	// earl true true
}
