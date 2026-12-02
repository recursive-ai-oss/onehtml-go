package validation_test

import (
	"context"
	"fmt"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

// Look up a profile by name and list what it includes.
func ExampleLookupProfile() {
	p, ok := validation.LookupProfile("wcag-2.1-aa")
	fmt.Println(ok, p.Version(), p.Level(), len(p.Criteria()))
	// Output: true 2.1 AA 50
}

// The axe-core rule table the library follows, and the ACT rules it names.
func ExampleLookupAxeRule() {
	a, _ := validation.LookupAxeRule("image-alt")
	fmt.Println(a.Impact, a.Criteria(), a.ACTRules)
	r, _ := validation.LookupACTRule(a.ACTRules[0])
	fmt.Println(r.Name)
	// Output:
	// critical [1.1.1] [23a2a8]
	// Image has non-empty accessible name
}

// Read the index of ACT test cases the caller has downloaded.
func ExampleParseACTTestCases() {
	cases, err := validation.ParseACTTestCases([]byte(`{"testcases":[{"testcaseId":"c1","ruleId":"5f99a7","expected":"failed"}]}`))
	fmt.Println(len(cases), cases[0].RuleID, cases[0].Expected, err)
	// Output: 1 5f99a7 failed <nil>
}

// After an edit, Recheck gives the report a fresh check would.
func ExampleChecker_Recheck() {
	doc, _ := onehtml.ParseBytes([]byte(`<!doctype html><html lang=en><title>t</title><main><img id=a src=x></main>`))
	c, _ := validation.New(validation.WithRuleIDs("image-alt"))
	before, _ := c.Check(context.Background(), doc)
	img, _ := doc.Select("#a")
	_, changes, _ := doc.Apply(onehtml.SetAttribute(img[0], "alt", "logo"))
	after, _ := c.Recheck(context.Background(), before, changes)
	fmt.Println(before.Count(validation.Failed), after.Count(validation.Failed), after.Count(validation.Passed))
	// Output: 1 0 1
}

// Every suggested edit of a report as one envelope that replay applies.
func ExampleReport_SuggestedEditFile() {
	doc, _ := onehtml.ParseBytes([]byte(`<html lang=en><title>t</title><body aria-hidden="true"><p>x</p>`))
	rep, _ := validation.Check(doc, validation.WithRuleIDs("aria-hidden-body"))
	res := onehtml.Replay(doc, rep.SuggestedEditFile())
	fmt.Println(res.Applied(), string(res.Document))
	// Output: true <html lang=en><title>t</title><body><p>x</p>
}
