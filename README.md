# onehtml

A pure-Go HTML and CSS library. It parses HTML the way a browser does, matches
Selectors Level 4, computes the CSS cascade, edits HTML and CSS without
disturbing a byte the edit didn't touch, builds the accessibility tree a browser
gives screen readers, and checks pages against the WCAG success criteria.

- **Parser:** the WHATWG tokenizer and tree builder in full: every insertion
  mode, fragments, foreign content, templates, the adoption agency algorithm,
  parse errors, and the Encoding Standard's detection and decoders. Original
  bytes are kept, and every node and attribute knows its byte range.
- **Selectors and cascade:** Selectors Level 4 compiled once and matched without
  recursion; origins, layers, `@scope`, nesting, `@media`, `@supports`,
  `var()`, `calc()` and every known property, with computed values serialized as
  `getComputedStyle` gives them. No layout, no painting.
- **Editing:** `Rewrite` splices edits into the original bytes and verifies the
  result by parsing it again; with no edits the output is byte-identical to the
  input. An immutable snapshot layer with change sets lets the cascade follow
  edits incrementally.
- **Accessibility:** the tree (WAI-ARIA 1.2, HTML-AAM, Accessible Name and
  Description 1.2, Core-AAM, SVG-AAM), a reading view and navigation lists.
- **Checker:** rules for WCAG 2.0, 2.1 and 2.2 at levels A, AA and AAA, labelled
  with their ACT rule, axe rule and success criterion, with suggested fixes and
  exports to JSON, axe-compatible JSON, SARIF 2.1.0 and EARL.
- **Safe on hostile input:** no panic and no hang on any bytes. Limits on size,
  depth, counts and selector and stylesheet complexity are checked before the
  work they guard, and nothing recurses on input depth.
- **Never fetches, never executes:** the library opens no files and makes no
  network requests; linked stylesheets are supplied by the caller; scripts are
  inert text.
- Standard library only, no cgo, no `unsafe`. Go 1.24 or newer.

## Install

```
go get recursiveai.org/go/onehtml
```

## Parse, select, style

```go
import "recursiveai.org/go/onehtml"

doc, err := onehtml.Parse(r) // or onehtml.ParseBytes(b)
if err != nil {
	return err
}
links, _ := doc.Select("nav a[href^='https://']")
for _, a := range links {
	href, _ := a.Get("href")
	fmt.Println(a.TextContent(), href)
}

styles := doc.Style(onehtml.StyleContext{})
fmt.Println(styles.ComputedStyle(links[0]).Get("color"))
```

Parse errors the standard lists are recorded in `doc.Errors()`, never returned as
failures. Errors that `Parse` does return are I/O errors and exceeded limits
(`errors.Is(err, onehtml.ErrLimit)`).

## Edit without disturbing a byte

```go
res := onehtml.Rewrite(doc, []onehtml.Edit{
	onehtml.SetAttribute(link, "rel", "noopener"),
	onehtml.AppendHTML(list, "<li>new</li>"),
})
if res.Applied() {
	os.Stdout.Write(res.Document) // the original bytes, changed only at the edits
}
```

## The accessibility tree

```go
import "recursiveai.org/go/onehtml/accessibility"

tree, err := accessibility.Tree(doc)
for n := range tree.Walk() {
	if !n.Ignored() && n.Role() != "" {
		fmt.Printf("%s %q\n", n.Role(), n.Name())
	}
}
fmt.Println(tree.ReadingView())
```

## Check a page

```go
import "recursiveai.org/go/onehtml/accessibility/validation"

rep, err := validation.Check(doc)
for res := range rep.WithOutcome(validation.Failed) {
	fmt.Println(res.RuleID, res.Message)
}
```

`validation.New` takes options for the profile (WCAG version and level), rule
tags, custom rules and rendered facts; reports export as JSON, axe-compatible
JSON, SARIF and EARL.

## The low level

Everything above is built on the same public data. A `Node` is a small value
handle into a flat arena, and each node and attribute carries its byte range in
the original input (`Node.Span`, `Attr.ValueSpan`). `NewTokenizer` runs the
tokenizer alone. Compiled selectors (`CompileSelector`, `Matcher`) are reusable
and safe for concurrent use. `Document.Edit` and `Document.Apply` make new
snapshots and report exactly what changed (`ChangeSet`), which `Styles.Restyle`
and the accessibility tree consume. `Limits`, `SelectorLimits` and `EditLimits`
set the bounds; `StyleContext` carries the viewport, media features and
interaction state. Each package's documentation has the details, and each public
feature has an example in its `Example` functions.

## Conformance

The library is checked against the onehtml conformance kit, a language-neutral
suite of cases taken from the specifications' own test suites (html5lib-tests,
WHATWG and CSS working group tests, WPT, W3C ACT rules, axe-core outcomes,
Chrome accessibility captures) and our own. Results of this library through the
kit's adapter, with the C# onehtml library for comparison. A case the library
does not follow is a recorded deviation with its reason; "unsupported" means the
case needs something the library by design does not do (running script, layout,
a rendered page).

| Suite | Cases | Pass | Partial | Deviation | Unsupported | Fail | C# library: pass |
|---|---:|---:|---:|---:|---:|---:|---:|
| parse (tree construction, tokenizer, encoding) | 8888 | 8882 | 0 | 0 | 6 | 0 | 8882 |
| select | 1931 | 1931 | 0 | 0 | 0 | 0 | 1920 |
| css-syntax | 305 | 305 | 0 | 0 | 0 | 0 | 304 |
| cascade | 1113 | 1092 | 0 | 1 | 20 | 0 | 903 |
| edit | 156 | 156 | 0 | 0 | 0 | 0 | 153 |
| a11y-tree | 2700 | 2636 | 0 | 44 | 20 | 0 | 2571 |
| reading-view | 16 | 16 | 0 | 0 | 0 | 0 | 15 |
| validate | 1168 | 680 | 227 | 32 | 229 | 0 | 672 |

No case fails. A *partial* validate case is one where the library reports
"cannot tell" and the expected answer is a verdict (ACT Rules Format 1.1,
section 4.14). The six unsupported parse cases run script. Unsupported cascade
cases need layout or container-query sizes. Unsupported validate cases are for
rules the library does not implement or that need a rendered page, script,
frames or several pages.

## Performance

BENCH_TABLE

## Licence

Licensed under either of MIT or Apache-2.0 at your option
(`LICENSE-MIT`, `LICENSE-APACHE`). Third-party data is listed in
`THIRD-PARTY-NOTICES.md`. Copyright Recursive AI, LLC.
