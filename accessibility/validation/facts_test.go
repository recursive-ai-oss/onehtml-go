package validation_test

import (
	"errors"
	"fmt"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

// boxFacts gives every element listed in sizes (by id) a box of that width
// and height, laid out left to right with the gap between boxes.
func boxFacts(t *testing.T, doc *onehtml.Document, sizes map[string][2]float64, order []string, gap float64) *accessibility.Facts {
	t.Helper()
	x := 0.0
	var boxes []accessibility.BoxFact
	byID := map[string]onehtml.Node{}
	for n := range doc.Root().Descendants() {
		if v, ok := n.Get("id"); ok {
			byID[v] = n
		}
		if n.Is("html") || n.Is("body") {
			boxes = append(boxes, accessibility.BoxFact{Element: n, BorderBox: [4]float64{0, 0, 1000, 100}})
		}
	}
	for _, id := range order {
		s := sizes[id]
		boxes = append(boxes, accessibility.BoxFact{Element: byID[id], BorderBox: [4]float64{x, 0, s[0], s[1]}})
		x += s[0] + gap
	}
	f, err := accessibility.FactsFromBoxes(doc, boxes)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func outcomes(t *testing.T, doc *onehtml.Document, opts ...validation.Option) map[string]validation.Outcome {
	t.Helper()
	rep, err := validation.Check(doc, append(opts, validation.WithRuleIDs("target-size"))...)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]validation.Outcome{}
	for _, r := range rep.Results {
		if r.Target.Valid() {
			id, _ := r.Target.Get("id")
			out[id] = r.Outcome
			if r.Outcome != validation.CantTell && len(r.FactsUsed) == 0 {
				t.Errorf("%s: a verdict from facts must name them", id)
			}
		}
	}
	return out
}

func TestWithFactsTargetSize(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<!DOCTYPE html><title>t</title><button id=a>a</button><button id=b>b</button><button id=c>c</button>`))
	// Without facts a target is only a render check.
	got := outcomes(t, doc)
	for id, o := range got {
		if o != validation.CantTell {
			t.Errorf("%s without facts: %v", id, o)
		}
	}
	sizes := map[string][2]float64{"a": {20, 20}, "b": {20, 20}, "c": {30, 30}}
	got = outcomes(t, doc, validation.WithFacts(boxFacts(t, doc, sizes, []string{"a", "b", "c"}, 0), accessibility.WithAttributeCheck(accessibility.AttrNone)))
	if got["a"] != validation.Failed || got["b"] != validation.Failed || got["c"] != validation.Passed {
		t.Errorf("touching small targets: %v", got)
	}
	got = outcomes(t, doc, validation.WithFacts(boxFacts(t, doc, sizes, []string{"a", "b", "c"}, 60), accessibility.WithAttributeCheck(accessibility.AttrNone)))
	if got["a"] != validation.Passed || got["b"] != validation.Passed {
		t.Errorf("spaced small targets: %v", got)
	}
}

func TestWithFactsWrongDocument(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<button id=a>a</button>`))
	other, _ := onehtml.ParseBytes([]byte(`<button id=a>a</button><p>more</p>`))
	f := boxFacts(t, other, map[string][2]float64{"a": {10, 10}}, []string{"a"}, 0)
	_, err := validation.Check(doc, validation.WithFacts(f, accessibility.WithAttributeCheck(accessibility.AttrNone)))
	if !errors.Is(err, accessibility.ErrFacts) {
		t.Errorf("facts of another document: %v", err)
	}
}

func ExampleWithFacts() {
	doc, _ := onehtml.ParseBytes([]byte(`<!DOCTYPE html><title>t</title><button id=a>a</button>`))
	var boxes []accessibility.BoxFact
	for n := range doc.Root().Descendants() {
		if n.IsElement() {
			boxes = append(boxes, accessibility.BoxFact{Element: n, BorderBox: [4]float64{0, 0, 40, 40}})
		}
	}
	facts, _ := accessibility.FactsFromBoxes(doc, boxes)
	// A 40 by 40 box is large enough; without the facts the same check could
	// only ask for a render.
	rep, _ := validation.Check(doc, validation.WithRuleIDs("target-size"),
		validation.WithFacts(facts, accessibility.WithAttributeCheck(accessibility.AttrNone)))
	for _, r := range rep.Results {
		fmt.Println(r.Outcome, r.FactsUsed)
	}
	// Output: passed [border box]
}
