package validation_test

import (
	"bytes"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

// FuzzCheck feeds arbitrary bytes through the whole checker and every export.
// Nothing may panic or hang, and the exports must always be written.
func FuzzCheck(f *testing.F) {
	f.Add([]byte(realisticPage[:2000]))
	f.Add([]byte(`<html lang="x"><meta http-equiv=refresh content="5"><p style="color:red;background:linear-gradient(red,blue)">a<div role=button aria-pressed=mixed id=a id=a>`))
	f.Add([]byte(`<svg role=img><circle role=graphics-symbol></svg><input type=image autocomplete="work email"><a href=#><img></a>`))
	f.Add([]byte(`<table><tr><th headers=x><td headers="x y"></table><label for=q><input id=q aria-labelledby=q aria-owns=q>`))
	f.Add([]byte(`<table><tr><th colspan=1000 rowspan=0>h<td rowspan=65534>d<tr role=row><td aria-colspan=3></table><div role=list><div role=group><span role=listitem>x<iframe tabindex=-1 srcdoc="<a href=/>x">`))
	f.Fuzz(func(t *testing.T, data []byte) {
		doc, err := onehtml.ParseBytes(data, onehtml.WithLimits(onehtml.Limits{MaxNodes: 20000, MaxDepth: 256}))
		if err != nil {
			return
		}
		rep, err := validation.Check(doc)
		if err != nil {
			t.Fatalf("check failed: %v", err)
		}
		var buf bytes.Buffer
		opts := []validation.ExportOption{validation.WithPassedResults(true), validation.WithInapplicableResults(true)}
		if err := rep.WriteJSON(&buf, opts...); err != nil {
			t.Fatal(err)
		}
		if err := rep.WriteAxeJSON(&buf, opts...); err != nil {
			t.Fatal(err)
		}
		if err := rep.WriteSARIF(&buf, opts...); err != nil {
			t.Fatal(err)
		}
		if err := rep.WriteEARL(&buf, opts...); err != nil {
			t.Fatal(err)
		}
	})
}
