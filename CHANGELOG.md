# Changelog

All notable changes to this library are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project
follows [Semantic Versioning](https://semver.org/).

## [1.0.0] - 2026-12-02

First release.

### Added

- `onehtml/encoding`: the Encoding Standard as a package of its own. `Lookup`
  by label, `All`, `FromContentType`; `Encoding.Decode` (the standard's
  "decode" with error count, byte order mark handling and an `OffsetMap` between
  text and byte offsets) and `Encoding.Encode` (the "html" error mode);
  streaming `Decoder` and `Encoder` with `Bytes`, `String`, `Reader` and
  `Writer`, correct on any chunk boundary.
- `onehtml`: the WHATWG HTML parser (tokenizer, tree construction in full,
  fragments, foreign content, templates, parse errors, the Encoding Standard's
  detection and decoders), a read-only DOM in a flat arena with value
  handles, serialization, and iterator-based traversal.
- `onehtml/css`: the CSS Syntax tokenizer and parser as a public syntax tree
  (`ParseStylesheet`, `ParseBlockContents`, `ParseDeclarations`, `ParseRule`,
  `ParseDeclaration`, `ParseValue`, `ParseValues`, `ParseAnPlusB`) with exact
  byte ranges for every token, comment, rule and declaration, typed views of
  `@import`, `@layer`, `@namespace`, `@container` and `@charset`, canonical
  serialization (`SerializeIdent`, `SerializeString`, `ComponentValues.String`),
  and parse limits (`WithMaxInput`, `WithMaxTokens`, `WithMaxNesting`).
- `onehtml/css`: media query lists (`ParseMediaQueries`: canonical text, per-query
  facts, evaluation against an `Environment`) and `@supports` conditions
  (`ParseSupports`, `DeclarationSupported`, `WithSelectorSupport`).
- `WithSheetEnvironmentCharset`: the encoding of the linking document as the last
  resort when decoding a stylesheet's bytes.
- Selectors Level 4 (`CompileSelector`, `Select`, `Matches`, `Closest`, `:has()`,
  `:is()`, `:where()`, `:nth-child(… of S)` and the rest), with limits on
  selector size and complexity.
- The CSS cascade: CSS Syntax 3 parsing, `@media`, `@supports`, `@layer`,
  `@scope`, nesting, custom properties with `var()`, `calc()`, Color 4/5, the
  user-agent sheet from the HTML rendering section, and computed values
  serialized as `getComputedStyle` gives them. Linked sheets are supplied by
  the caller; the library never fetches.
- A mutable layer: immutable snapshots, `Editor`, `Document.Apply`, change sets,
  and `Styles.Restyle`, which follows an edit incrementally.
- Lossless editing: `Rewrite` splices only the edited byte ranges into the
  original document and verifies the result by parsing it again; the family
  edit-file format (`ReadEditFile`, `Replay`); `Stylesheet` for `<style>` and
  linked sheets.
- `onehtml/accessibility`: the accessibility tree a browser gives screen readers
  (WAI-ARIA 1.2, HTML-AAM, Accessible Name and Description 1.2, Core-AAM,
  SVG-AAM), a reading view and navigation lists.
- `onehtml/accessibility/validation`: an accessibility checker over every
  WCAG level (2.0, 2.1, 2.2; A, AA, AAA) with rules labelled by ACT rule,
  axe rule and WCAG criterion, suggested fixes as edits, and exports to native
  JSON, axe-compatible JSON, SARIF 2.1.0 and EARL.
- Limits on input size, nesting depth, attribute count, node count, selector
  complexity, stylesheet size and edit-file size, checked before the work
  they guard. No panic and no hang on any input; traversals use explicit
  stacks.
- Animations: `Styles.Keyframes` with `KeyframesRule` and `KeyframeBlock`, `Styles.ResolveAnimations` and
  `ResolveKeyframes` with `ResolvedKeyframes`, and `Styles.ChangedKeyframes` to tell which `@keyframes`
  rules an edit changed.
- The `animation` shorthand sets its longhands.
- `onehtml/css` values: `ParseQuantity` (numbers, percentages, dimensions and `calc()` and the other math
  functions, with `LengthContext`, `WithPercentBase` and the `Accept` kinds), `ParseColor` (every Color 4 and 5
  syntax; `Color` with `Convert`, gamut-mapped `NRGBA`, `String`; `NewColor`), `ExpandShorthand`,
  `ValidDeclaration`, the property table (`LookupProperty`, `Properties`) and `var()` substitution
  (`SubstituteVars`, `ResolveCustomProperties`).
- DOM reads: `Node.ChildElements`, `ChildElementCount`, `FirstElementChild`, `LastElementChild`,
  `NextElementSibling`, `PrevElementSibling`, `DescendantElements`, `TagName`, `ID`, `ClassName`,
  `Classes`, `HasClass`, `Contains`, `IsConnected`, `RootNode`, `ComparePosition` with
  `DocumentPosition`, `ElementsByTagName`, `ElementsByTagNameNS`, `ElementsByClassName`,
  `AttributeNS`, `Document.ElementByID`.
- Source map: `Attr.QualifiedName`, `Attr.NameSpan`, `Node.DataSpan`, `Node.AnchorSpan` and
  `Node.Provenance` with the `Provenance` flags (implied, cloned, reparented, attributes merged,
  self-closing, merged text, synthesized).
- Parsing: `WithContentType`, `WithDefaultEncoding` and `WithPrescanLimit`;
  `SniffEncoding` reports the encoding a parse starts with; the limits
  `MaxFormattingElements`, `MaxTotalAttributes` and `MaxOffsetRuns`;
  `FragmentContext.InsideForm`, `IntegrationPoint` and `QuirksMode`, and
  `FragmentContextOf` to take a context from an element; `ParseError.TreeConstruction`.
- Tokenizer: byte ranges for tag, doctype and processing-instruction names and
  for every attribute (`TokenAttr.Quote`, `Duplicates`), `SetForeignContent`,
  `Err`, and `WithLimits` for `NewTokenizer`.
- Editing: `WithMaxEdits`, `WithMaxInsertedLength` and `WithMaxVerifications`
  for `Rewrite` (and, through `WithRewriteOptions`, `Replay`);
  `RewriteResult.Verifications`, `Changes` and `SheetReports`;
  `ReplayResult.Details` and `Rewrite`; `NewEditFile` to save in-memory edits
  as an envelope; `Edit.WithMeta`; `SetStyleKeepImportant`;
  `MarshalEditFile` takes `WithEditFileIndent`.
- Locators: `LocatorIndex.Verify`, `Fingerprint.Compare`, `Fingerprint.PathText`,
  `NormalizeText`, `IsGeneratedName`, and `accessibility.Node.Locator`.
  Text and comment targets carry an anchor.
- Accessibility: `AXTree.Update`, `AXTree.WithContext` and `UpdateInfo`; `AXTree.Diff` and
  `ReadingView.Diff` with `TreeDiff` and `ReadingViewDiff`. Updating rebuilds the tree and reports why.
- Accessibility tree: `WithMaxNameLength`, `WithMaxIDReferences` and `WithMaxOwnsWork`;
  `Node.Autofocus`, `Labels`, `RoleOrigin`, `Relations`, `Focus` and `Diagnostics`;
  `AXTree.FocusOrder`, `Hidden`, `Diagnostics` and `ElementRole` (with `WithHasAccessibleName` and the
  `WithMaxRole…` options); the `url` property, resolved with the URL Standard (`LinkEntry.URL` too);
  `WriteChromeJSON` for a Chrome-shaped export; `ReadingView.Text`.
- Rendered facts: `ParseFacts` takes `FactsOption`s (`FactsLimits`); `FactsError` and `ErrFacts`;
  `Facts.Map` with `FactsMap`, `ParseBackgroundSamples` and `FactsFromBoxes`. With facts, date, time, month,
  week and datetime-local inputs, meters and image buttons get the nodes a browser draws inside them.
- The ARIA role, state and property tables of the tree and the checker now come from one table
  generated from WAI-ARIA 1.3, DPUB-ARIA and Graphics ARIA.

- Editor: `CreateFragment`, `Clone`, `ParseFragment`, `PrependChild`, `RemoveChild`,
  `ReplaceChild`, `ReplaceChildren` (all or nothing), `SetInnerHTML`, `SetAttributeNS`,
  `ToggleAttribute`, `AddClass`, `RemoveClass`, `ToggleClass`, `SetStyle` and
  `RemoveStyle`; fragment nodes insert their children; `EditError.Kind` with
  `EditKind`; `Document.Edit` takes `WithEditorLimits` (`EditorLimits`).
  `Change.Classes`, `Change.InlineStyle` (`StyleDelta`) and `Change.InTemplate`;
  `ChangeSet.Impact` (`StyleImpact`) and `ChangeSet.Merge`.

- Validation: 41 more rules (landmarks, `region`, `skip-link`, headings, lists,
  definition lists, `accesskeys`, `hidden-content`, `server-side-image-map`,
  `focus-order-semantics`, the role name rules, `aria-allowed-role`,
  `aria-text`, `aria-braille-equivalent`, `aria-roledescription`,
  `label-title-only`, `form-field-multiple-labels`, `image-redundant-alt`,
  `scope-attr-valid` with its fix, and the table rules); `target-size` asks
  for rendered facts. `Checker.Recheck` and `Report.Recheck`;
  `Report.SuggestedEditFile` and the `suggestedEdits` envelope in the native
  export; `Result.FactsUsed`; `WithTree`; `LookupProfile`, `Profiles`,
  `Profile.Criteria`, `Profile.Version`, `Profile.Level`; the WCAG, ACT and
  axe tables (`ACTRules`, `LookupACTRule`, `AxeRules`, `LookupAxeRule`,
  `ParseACTTestCases`, `Criterion.ID`, `Criterion.Guideline`,
  `Criterion.Automation`).
- `onehtml/accessibility/aria`: the WAI-ARIA taxonomy as a public package. `LookupRole`, `Roles`, `ParseRole`, `LookupProperty` and `Properties` return small read-only `Role` and `Property` handles: module (WAI-ARIA, Digital Publishing, Graphics), abstract roles, superclasses and `IsA`, required context and owned elements (`OwnedClosure`), required, supported, deprecated and prohibited attributes, name-from rules, implicit values, value types, tokens and defaults, and `Property.Valid` to check a value against its type.

### Notes

- One sentinel for limits: `onehtml.ErrLimit`, `css.ErrLimit` and `encoding.ErrLimit` are the
  same value, so `errors.Is(err, onehtml.ErrLimit)` matches every limit error of the
  module. Each package's `LimitError` has the same `{Limit, Max}` fields.
- Pure Go, standard library only, no cgo, no `unsafe`; Go 1.24 or newer.
- The library opens no files and makes no network requests, and it never
  runs script.
