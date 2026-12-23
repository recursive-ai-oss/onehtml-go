package accessibility_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// A custom element the host defined as form-associated is labelable, so a
// label names it (HTML 4.10.2); an undeclared one is not.
func TestFormAssociatedCustomElementIsLabelled(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<label for=c>Email</label><x-field id=c role=textbox></x-field>`))
	c, _ := doc.SelectFirst("#c")
	plain, _ := accessibility.Tree(doc)
	if got := plain.Name(c); got != "" {
		t.Errorf("undeclared custom element name = %q, want none", got)
	}
	tree, _ := accessibility.Tree(doc, accessibility.WithStyleContext(onehtml.StyleContext{Lists: &onehtml.ContextLists{FormAssociated: []onehtml.Node{c}}}))
	if got := tree.Name(c); got != "Email" {
		t.Errorf("form-associated custom element name = %q, want Email", got)
	}
}
