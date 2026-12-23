package validation_test

import (
	"context"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

// A label of a custom element the host declared form-associated labels a
// field (HTML 4.10.2, labelable elements); without the declaration it does not.
func TestFormAssociatedCustomElementLabel(t *testing.T) {
	doc := parse(t, `<label for=c>Email</label><x-field id=c role=textbox tabindex=0></x-field>`)
	c, _ := doc.SelectFirst("#c")
	count := func(opts ...validation.Option) int {
		chk, err := validation.New(append(opts, validation.WithRuleIDs("label-descriptive"))...)
		if err != nil {
			t.Fatal(err)
		}
		rep, err := chk.Check(context.Background(), doc)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, r := range rep.Results {
			if r.Outcome == validation.CantTell {
				n++
			}
		}
		return n
	}
	if got := count(); got != 0 {
		t.Errorf("undeclared custom element: %d label results, want 0", got)
	}
	if got := count(validation.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{FormAssociated: []onehtml.Node{c}}})); got != 1 {
		t.Errorf("form-associated custom element: %d label results, want 1", got)
	}
}
