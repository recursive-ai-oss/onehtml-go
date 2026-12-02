package validation_test

import (
	"fmt"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

// Check a page with every built-in rule and list the failures.
func ExampleCheck() {
	doc, _ := onehtml.ParseBytes([]byte(`<!DOCTYPE html><html><head><title>Shop</title></head>
<body><main><h1>Shop</h1><img src="logo.png"><button></button></main></body></html>`))
	rep, err := validation.Check(doc)
	if err != nil {
		panic(err)
	}
	for res := range rep.WithOutcome(validation.Failed) {
		fmt.Println(res.RuleID, res.Target.Name())
	}
	// Output:
	// button-name button
	// html-has-lang html
	// image-alt img
}

// Select rules by profile: WCAG 2.1 AA is the profile ADA Title II and
// EN 301 549 cite.
func ExampleWithProfile() {
	c, _ := validation.New(validation.WithProfile(validation.ProfileWCAG21AA), validation.WithTags("cat.language"))
	for _, info := range c.Rules() {
		fmt.Println(info.ID, info.Criteria)
	}
	// Output:
	// element-lang-matches-content [3.1.2]
	// html-has-lang [3.1.1]
	// html-lang-matches-content [3.1.1]
	// html-lang-valid [3.1.1]
	// html-xml-lang-mismatch [3.1.1]
	// valid-lang [3.1.2]
}

// A rule of your own: report through the Reporter.
func ExampleNewRule() {
	rule := validation.NewRule(validation.Info{
		ID: "no-center", Description: "No center element.", Help: "Use CSS.", NoFixReason: "layout is a design choice",
		Sources: []validation.Source{{Kind: validation.SourceOwn, ID: "no-center"}},
	}, func(p *validation.Page, r *validation.Reporter) {
		for n := range p.Elements() {
			if n.Is("center") {
				r.Failed(n, "The center element is obsolete.")
			}
		}
	})
	c, _ := validation.New(validation.WithOnlyRules(rule))
	doc, _ := onehtml.ParseBytes([]byte(`<center>hi</center>`))
	rep, _ := validation.Check(doc, validation.WithOnlyRules(rule))
	_ = c
	for res := range rep.WithOutcome(validation.Failed) {
		fmt.Println(res.RuleID, res.Message)
	}
	// Output: no-center The center element is obsolete.
}

// Suggested edits are never applied by the library; apply them with Rewrite.
func ExampleReport_SuggestedEdits() {
	doc, _ := onehtml.ParseBytes([]byte(`<html lang="en"><title>t</title><body><div tabindex="2">x</div></body></html>`))
	rep, _ := validation.Check(doc, validation.WithRuleIDs("tabindex"))
	res := onehtml.Rewrite(doc, rep.SuggestedEdits())
	fmt.Println(string(res.Document))
	// Output: <html lang="en"><title>t</title><body><div tabindex="0">x</div></body></html>
}
