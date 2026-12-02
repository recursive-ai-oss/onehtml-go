# Changelog

All notable changes to this library are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project
follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Animations: `Styles.Keyframes` with `KeyframesRule` and `KeyframeBlock`, `Styles.ResolveAnimations` and
  `ResolveKeyframes` with `ResolvedKeyframes`, and `Styles.ChangedKeyframes` to tell which `@keyframes`
  rules an edit changed.
- The `animation` shorthand sets its longhands.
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

### Changed

- `Editor.InsertBefore` with the node itself as the reference inserts before its next
  sibling, as the DOM does, instead of refusing. `Commit` publishes a snapshot when edits
  only made detached nodes, so their handles stay usable.
- An axe rule's impact, criteria and tags are axe's published ones.
- SARIF regions count characters of the decoded file (lone CR ends a line, a
  byte order mark is no column), results carry logical locations and
  fingerprints, URLs are percent-encoded; the native export writes
  `reducedMotion` and `contrast` as media-feature values.
- The `tabindex` fix is offered only when zero keeps the focus order.

### Changed

- The default `MaxDepth` is 4096 (it was 1024) and counts only open elements;
  the list of active formatting elements has its own limit,
  `MaxFormattingElements`, default 1024.

### Fixed

- Inserting a rule at the end of a rule whose last declaration has no semicolon adds the semicolon.
- The ISO-2022-JP decoder gives half-width katakana, as the Encoding Standard
  says, and re-reads the byte after an escape that input ends inside. The
  gb18030 decoder reports input that ends inside a four-byte sequence as one
  error.
- `ReadEditFile` refuses an envelope that is not valid UTF-8.
- A saved `setStyle` with no `important` member keeps the declaration's
  `!important`.
- Edits inside a synthesized `selectedcontent` clone are invalid.
- A `selectedcontent` element in a parsed fragment mirrors the selected option, as in a document.
- The end tag `</html>` after the body is recorded as the html element's end tag; an end tag
  `</br>` makes a `br` element with no start tag of its own (no start tag span).

## [1.0.0] - 2026-12-01

First release.

### Added

- `onehtml`: the WHATWG HTML parser (tokenizer, tree construction in full,
  fragments, foreign content, templates, parse errors, the Encoding Standard's
  detection and decoders), a read-only DOM in a flat arena with value
  handles, serialization, and iterator-based traversal.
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

### Notes

- Pure Go, standard library only, no cgo, no `unsafe`; Go 1.24 or newer.
- The library opens no files and makes no network requests, and it never
  runs script.
