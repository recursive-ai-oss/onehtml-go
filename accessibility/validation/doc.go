// Package validation checks a document against the accessibility rules of
// every WCAG version and level, plus best practices, and reports labelled
// results that point at elements.
//
// The happy path is [Check]:
//
//	doc, _ := onehtml.Parse(r)
//	rep, err := validation.Check(doc)
//	for res := range rep.WithOutcome(validation.Failed) {
//		fmt.Println(res.RuleID, res.Message)
//	}
//
// # Rules and labels
//
// A [Rule] describes itself with an [Info]: its sources (a W3C ACT rule, an
// axe-core rule id, a WCAG failure technique, or the library's own), the
// success criteria it checks (see [Criteria]), its impact, whether it needs
// rendered facts and what suggested edit it names, or why it has none.
// [Info.AllTags] gives the axe-style labels ("wcag2aa", "wcag143",
// "best-practice", "ACT"). A [Checker] runs a selection of rules: by
// [Profile] (WCAG 2.0, 2.1, 2.2 AA, or all), by tag, by criterion or by id.
// Private rules are built with [NewRule] and added with [WithExtraRules].
//
// # Results
//
// Each [Result] has an [Outcome] (the outcomes of ACT and EARL: failed,
// passed, cantTell, inapplicable), a message, the target element with its
// source range and a locator through the [Report], findings that name the
// attribute at fault, and, where a rule names exactly one judgement-free
// fix, [Suggestion]s. The library never applies a suggestion; hand the edits
// to [onehtml.Rewrite]. A rule that needs rendered facts (layout, painted
// pixels) says cantTell and lists what is missing; the checker never guesses
// a background colour. Results are ordered by rule id, then document order
// of the target, then outcome, whatever the order rules were registered in.
//
// # Exports
//
// [Report.WriteJSON] writes the native results document, [Report.WriteAxeJSON]
// the shape axe-core's results object has, [Report.WriteSARIF] SARIF 2.1.0 with
// fixes, and [Report.WriteEARL] the ACT implementation report as JSON-LD. All
// are deterministic.
//
// # What the rules read
//
// The rules read the DOM, the cascade (computed colours, display, position)
// and the accessibility tree of package accessibility. Nothing runs script
// or fetches anything: linked stylesheets reach the cascade through
// [WithStyleOptions].
package validation
