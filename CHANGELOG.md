# Changelog

All notable changes to this library are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project
follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- `accessibility.WithCancel` lets a context stop the build of a tree; the page checker passes its own to the tree it builds.
- `WithRegisteredProperties` registers custom properties from the host, as `CSS.registerProperty` does: it wins over an `@property` rule of the same name, and refuses invalid registrations with a `*PropertyError` (`ErrPropertySyntax`, `ErrPropertyRegistered`).
- Registered properties take the `<string>` syntax component.
- `WithStyleCancel` and `Styles.SetCancel` let a `context.Context` stop the matching of user and author rules.
- `StyleLimits.MaxMatchSteps` (no limit by default) bounds the work of matching the selectors of user and author rules over one `Styles`; past it no such rule matches and `Styles.Diagnostics` reports a `DiagLimit`.
- The pseudo-elements `::-webkit-color-swatch-wrapper`, `::-webkit-color-swatch`, `::-webkit-scrollbar`, `::-webkit-scrollbar-thumb`, `::-webkit-scrollbar-track` and `::-webkit-scrollbar-corner` are read, so rules that name them are no longer dropped.
- `StyleContext.Scripting` (`ScriptingEnabled`, `ScriptingNone`, or as parsed) sets the `scripting` media feature of a loaded document; the default style sheet's hiding of `noscript` follows. The document is not parsed again. When no media query of the user's or the page's sheets names `scripting`, `Styles.WithContext` keeps every style but those of `noscript` elements and below, and `Styles.ReachSince` reports them.

### Changed
- Accessibility: the names and descriptions of a tree are limited by `WithMaxNameWork` together, also in a lazily built tree, and their bytes by the new `WithMaxTotalNameLength` (default 32 MiB); past either, names read as empty or cut and `AXTree.LimitReached` reports true.

### Fixed
- Parser: pages that nest thousands of elements and then repeat a tag that looks down through all of them (an unmatched end tag, list items, tables, `</body>`, SVG or MathML content and more) took seconds of CPU per megabyte of input.
- Parser: pages with many `<selectedcontent>` elements in a select got a copy of the selected option for each, past the node and attribute limits, gigabytes from about 100 KB. The copies now count against `MaxNodes` and `MaxTotalAttributes`, checked before any is made.
- Parser: pages with a very long element name and many declarative shadow root templates in it took seconds of CPU per megabyte.
- Parser: pages that repeat `<body>` or `<html>` tags with new attribute names took memory that grew with the square of their number, gigabytes from about 100 KB. The limit on the attributes of one element now also covers what such tags give an element together.
- Checker: tables with very wide rows, many header cells or cells spanning every row took minutes; the table rules now lay a table out once and compare cells by row and column instead of in pairs.
- Accessibility: tables with very wide rows, many header cells or cells spanning many rows and columns took seconds to minutes of CPU in the tree, its diagnostics and the reading view.
- Checker: deeply nested pages with many findings or texts walked up the page for each, taking minutes; what the ancestors decide is now looked for once.
- Checker exports and locators: pages with many sibling elements, long IDs above many findings or many suggested edits took minutes to export. A locator is no longer anchored on an attribute value over 1,024 bytes, and writes a tag name over 128 characters as `*:nth-child(n)`; a finding shortens an accessible name to 1,024 characters; one export saves suggested edits up to 16 MiB of target paths and text, and writes SARIF fixes up to 128 MiB of document rewrites.
- Accessibility: deeply nested elements named from their contents, and many references to one large element, took minutes of CPU or gigabytes of memory; what an element adds to a name is now worked out once.
- Style: nested style rules that name their parent several times, or many rules nested under one long selector list, took seconds of CPU and gigabytes of memory in a few hundred bytes. The parent is now shared by the rules under it, and the new `StyleLimits.MaxNestedSelectorLength` (default 4,194,304, and never less than four times the CSS read) bounds what nested selectors come to; rules past it are dropped with a `DiagLimit` diagnostic.
- Style: a page with a large set of custom properties on `:root` and many elements that each set one of their own copied the whole set for every such element, gigabytes of memory for a megabyte of input. Elements now share what they inherit.
- Style: a list of thousands of selectors in `:is()`, `:where()` or `:not()`, or as the parent of many nested rules, was read through for every element, which took seconds to minutes; a long list is now looked up by id, class and element name.
- Style: thousands of rules that each match thousands of like elements spent most of their time ordering the same declarations once per element (most of all `!important` declarations in many layers); it is now done once for a run of elements matched alike.
- Style: an element with tens of thousands of class names under as many class rules read the attribute through for every rule; it is now read once.
- Style: a small style sheet that imports itself or others many times over took gigabytes of memory. The new `StyleLimits.MaxImportedBytes` (default 4,194,304) bounds what `@import` brings in; later imports are skipped with a `DiagLimit`.
- Style: `:nth-child(… of S)`, `:has()` with sibling or descendant chains, and many `@container` names over large documents took minutes; their answers are now worked out once per element.
- Style: selectors with several descendant or `~` combinators over deep or wide documents took from seconds to minutes. What matching finds above and before one element now serves the next, and rules with the same left part share it. `QuerySelector` queries gain the same.
- Style: many rules with `[attribute*=value]` over long attribute values took minutes; the search is now linear and equal selectors in a row are matched once.
- Accessibility: the items of a list with `role=region` (or `form`) and no name are list items, as the list itself is a list again; the same holds for items and options inside an unnamed `section`. Such a change of the `role` attribute is now patched by `AXTree.Update` instead of building afresh.
- A registration whose syntax names a CSS-wide keyword or `default` is invalid (CSS Properties and Values API 1).
- `flex-wrap` and `flex-flow` accept `balance` together with `wrap` or `wrap-reverse`, in either order (CSS Flexbox 2).

## [1.7.0] - 2026-12-24

### Added
- `StyleContext.Lists` (a `*ContextLists`) holds what a context says as a list or a map: the elements in the states a host keeps (`PopoverOpen`, `Modal`, the media states, `Open`, `TargetCurrent`, `Visited`, `Autofill`, `DisabledScrollButtons`, `FormAssociated`), `SystemColors`, `Environment` and `ViewTransitionTypes`. `StyleContext` therefore stays comparable, as in 1.6: `==` and map keys compare the pointer, while `Styles.WithContext` compares the contents. The cascade copies the lists it is given, so the caller may change them and pass them again.
- `Styles.PositionTryFor` looks a `@position-try` name up the way `KeyframesFor` looks up `@keyframes`: from the tree of the declaration that gave the element its `position-try-fallbacks`, then the trees of the shadow hosts outwards (CSS Anchor Positioning 1 section 6.4, CSS Scoping 1 section 3.5). A shadow tree's rule wins inside that tree whatever the order of the rules. `Styles.PositionTry` is unchanged.
- `Document.ElementByID` and every ID lookup in the library (`label for`, the `form` attribute's owner, the accessibility tree's `aria-labelledby`, `aria-owns`, `for` and `list` references) read an ID index the document builds the first time it is asked, in tree order, so the first element with an ID is found without walking the page (50,000 nodes: 0.8 ms to 74 ns, indicative). A snapshot made by an edit gets the table of the one before it with the edit's added, removed and changed IDs applied, unless the edit touches an ID several elements share or gives an element an ID another has, in which case the next lookup rebuilds it (a table is also rebuilt after 24 edits in a row). A snapshot still being edited keeps no index. `Document.HasDuplicateIDs` says whether two elements share an ID. Answers equal the walk (randomized edits compared with it).
- `accessibility.WithLazyBuild` and `DefaultLazyBuildThreshold` (8,192): a document of at least that many nodes gets its structure, hidden status and roles when `Tree` returns, and each node's name, description, value and properties the first time it is read; set positions and table facts are made, for the whole tree, at the first read of one. Every answer equals a whole build's (random pages, reads in any order, several goroutines, and after patched updates). Calls that read the whole tree (`WriteChromeJSON`, `NavigationLists`, `ReadingView`, `Diagnostics`, `LimitReached`, `Diff`) make everything first. A tree is built whole when rendered facts are given or when the work limit is below 16 steps per document node. `Update` carries unread nodes over unread: a first look at a 50,000-node page costs 65 ms where a whole build took 114 ms, and an update after it patches without making the rest (indicative).

### Fixed
- An accessibility tree updated after an edit states the same row and column facts as a fresh build for rows, cells and grids outside a table, shown or hidden by the edit, or inside a hidden table.
- In a document parsed with `WithXML`, type selectors compare element names exactly (Selectors 4 section 5.1): `DIV` no longer selects a `div`, in `Select`, `Matches`, `:is()` and the cascade. Names stay in lower case, as the HTML parser makes them.
- `image-set()` accepts a `calc()` (or other math function) resolution, which is range-checked when computed: a result of zero or less makes the image `none` and keeps the declaration instead of falling back to an earlier one; a positive result computes to a `dppx` number (`calc(0.5x * 2)` is `1dppx`). A written `0x` computes to `none`; a written negative resolution is still invalid when parsed.
- `AXTree.Update` built from a page with `aria-owns` no longer patches an edit that removes an owner, or an element an owner took, and now builds afresh: the owned elements are returned to their DOM parents by a whole build.

### Changed
- `AXTree.UpdateWithChanges` and `AXTree.ChangesTo` leave a change of position alone out of the records: the position in set and set size of the members of a list, menu or tab list, and the row and column indexes, counts and spans of the rows and cells of a table or grid, that only moved because a sibling came, went or moved are no longer listed under `Changes.Changed`, and are no longer made by the patch. A node that is new, or changed in another way, is reported with everything that differs, positions included. `AXTree.Diff` is unchanged. The positions of the sets and tables an edit reached are worked out at the first read of one (`Node.Position`, `Node.Grid`, `Node.Properties`, `Diff`, the whole-tree calls) for just those sets and tables, and later reads are lookups, so an item added to a list of 20,000 costs what the item costs and not the length of the list. Random edit sequences check the records against the full comparison without position-only changes, and every position against a fresh build.
- `AXTree.Update` patches an item added to or removed from a list or table of tens of thousands of rows (it built afresh once the block holding them had more than about 16,000 children): the texts a change can reach are the run of inline-level siblings around it, up to the blocks on either side, instead of every child of the parent block. Random edits on pages that mix blocks, inline text, floats and inline blocks equal fresh builds.
- Pinned: a commit that changes only text or attribute values, or inserts or removes one subtree, already makes its snapshot with one copy of the node records and shares the text, source map, attribute storage and ID table of the one before; tests check that, that a commit's allocations do not follow the size of the document, and that the snapshots equal a fresh parse of the same markup over random edit sequences.
- A row or cell in a grid that holds rows inside its cells finds its row through a stack of open rows instead of scanning back, so placing cells is linear in the table's size, not rows times cells.
- `Styles.Restyle` follows an inserted, removed or moved element to the siblings whose place its type can change: a `:first-child`, `:last-child`, `:only-child`, `:nth-*` or `-of-type` compound that names an element type (`li:nth-child(odd)`, the built-in `summary:first-of-type`) is looked at only for siblings of that type, so a row added to a flat list of 100,000 children no longer restyles every child because some other rule reads positions of another kind of element.
- `AXTree.Update` also patches edits inside tables, grids and their rows and cells (rows added, removed or changed, `colspan`, `rowspan`, `scope` and the `aria-*index`, `-count` and `-span` attributes): the row and column facts are worked out again for the touched table alone. A row added to a table of 1,500 rows, and removed again, takes 11 ms with the patch where building afresh took 51 ms (indicative). It patches edits that show or hide a subtree (`hidden`, `aria-hidden`, `inert`, `display`, `visibility`, `content-visibility`), selects and their options, fieldsets, `details`, figures, and pages that use `aria-owns` as long as the edit adds or removes no element, changes no ID and does not change what hides an element. Elements an `aria-owns` moved to another parent still send an edit to a full build.
- `AXTree.Update` patches the tree instead of rebuilding it: only the touched nodes and the nodes that read them (parents, `aria-labelledby`, `aria-describedby` and `aria-controls` referrers, labels and their controls, the position in set and set size of siblings when rows come, go or move) are built again, and every other node is carried over. The result equals a fresh `Tree` in everything it states and answers; a page with `aria-owns`, shadow trees, fragments, CSS counters in names or rendered facts, or an edit that reaches too many nodes, is built afresh. One attribute or text edit on a 5,400-node page: 4.0 ms to 0.8 ms; one row insert 4.4 ms to 2.8 ms (indicative).
- `:hover` and `:active` stop at the top layer: the chain from the hovered or active element ends at the first element listed in `ContextLists.PopoverOpen` or `ContextLists.Modal`, that element included, so its DOM ancestors and the page behind a modal dialog no longer match (HTML Standard, the top layer; Selectors 4 section 11). Elements outside the top layer, a non-modal dialog for one, keep their whole chain. `:focus-within` is unchanged.
- Accessibility: `time`, `month`, `week` and `datetime-local` inputs keep their Chrome roles (`InputTime`, `DateTime`) and now expose the sanitized value: an invalid string is no value, and a local date and time is normalized (`T`, no zero seconds).
- `Styles.WithContext` returns the receiver when the new context equals its own in every field the cascade reads (interaction state, form overrides, media and viewport values); a host that asks again after every key press no longer recomputes every element (8,000 paragraphs: 5.6 ms to 0.2 ms, indicative). A context that carries a `ContainerSizer` is never treated as equal. A restyle after a change of character data already revisits only the elements `:empty`, `:has()` and `:dir()` can see; that is now pinned by a randomized comparison with a fresh cascade.
- `Styles.WithContext` under a context that differs only in element states (hover, active, focus, open, popover, modal, media states) keeps every computed style the change cannot reach: the elements whose state flipped, and those a selector reads it from through descendant, child or sibling combinators (when the compound holding the state changes its truth for the flipped element) and `:has()`. A sheet that names no pseudo-class of a state pays nothing when that state changes. Media, viewport, form, target and container changes still recompute everything. Moving the hover over 8,000 paragraphs under 300 rules: about 300 ms to 0.4 ms per move with every style read again, indicative.
- `appearance` takes `base` and `base-select` (CSS Forms 1) and `position-anchor` takes `match-parent` (CSS Anchor Positioning 1); the grammar check added for both properties had rejected them.
- `Styles.PseudoStyle` answers a generated-box kind (`::first-letter`, `::picker-icon` and the like) without matching or locking when no rule of any sheet ends in that pseudo-element; the set of names is gathered once per rule set. `::marker`, highlights, chained and multi-column kinds still take the full path.
- `ruby-overhang` takes `none` (CSS Ruby 1 section 4.2) and `flex-wrap` takes `balance` (CSS Flexbox 2), also in `flex-flow`; both used to be dropped.
- `image-set()` with a negative resolution, an option that is neither an image nor a string, a repeated resolution or type, or a nested `image-set()` is invalid (CSS Images 4 section 2.4), so the declaration is dropped.
- `sibling-index()` and `sibling-count()` (CSS Values 5 section 7) are evaluated at computed-value time, inside `calc()` too, counting the element among its parent's element children. A style that reads them is shared only between elements with the same place, and a restyle after an element is inserted, removed or moved recomputes everything once any style has read them.
- More properties are checked against their value grammar, in the cascade and in `css.DeclarationSupported` and `@supports`, where they used to accept anything: `anchor-name`, `anchor-scope`, `position-anchor`, `position-area`, `position-try`, `position-try-order`, `position-try-fallbacks`, `position-visibility`, `object-view-box`, `column-span` (`none | all | auto | <integer [1,inf]>`: zero and negative integers are invalid), `fill` and `stroke` (`<paint>`), `stroke-width`, `stroke-miterlimit`, `stroke-dasharray`, `marker` and `marker-start`/`-mid`/`-end`, `mask-image` (a list of images, as `background-image`), `rotate`, `hyphenate-limit-chars`, `interest-delay` and its longhands, `appearance` (and `-webkit-appearance`; `base` is not accepted, as in Chrome), the logical border radii (`border-start-start-radius` and the rest) and logical border colours, and `x`, `y`, `cx`, `cy`, `r`, `rx` and `ry`, which also take a bare number as browsers do. A value outside the grammar is dropped like any invalid declaration; values that were valid compute as before. The gap-decoration properties, `container`, `overscroll-behavior*`, `outline-color` and `outline-offset` already had their grammars and are now pinned by tests.
- The highlight pseudo-element styles (`::selection`, `::target-text`, `::spelling-error`, `::grammar-error`, `::highlight()`) remember "no style" for an element as one bit per element and kind, and keep an entry only for a style that exists. Asking every highlight kind of every element of a 5,000-row list kept about 160 bytes per element; it now keeps a fraction of a byte, and asking again for an absent style allocates nothing.
- `Styles.PseudoStyle` answers `scroll-button(direction)` without locking, scanning rule sets or allocating when no style sheet other than the user agent's has a rule that ends in `::scroll-button()`; the answer is the same as before (none, since a button has a style only when a sheet styles it). Looking up a property by name, which `ComputedStyle.Get` and `GetExact` do, is one hash lookup instead of a binary search.

### Tests
- The randomized accessibility patch test also runs over tables and grids, over selects, fieldsets, details and figures, and over a page with `aria-owns`, with rows, cells, options, legends and summaries coming and going and the placing attributes edited. A randomized restyle test includes position rules on element types (`span:nth-of-type()`, `b:last-of-type`, `input:only-child`, `:is(span, b):nth-last-child(1)`).
- A randomized test applies attribute, text, insert, remove, move and ID or label edits to pages with references, tables, lists and grids, and checks that every updated tree and its change records equal those of fresh trees.
- Every pseudo-class the selector parser lists, with each functional form, runs through `Select`, `SelectFirst`, `Matches` and `Closest` on the parsed tree, an editor's pending tree and its committed snapshot, alone, in a compound, in a list and inside `:is()`, `:where()`, `:not()` and `:has()`: no panic, no error for an accepted selector and the same answer on every tree. A pseudo-class added to the parser without a form in the sweep fails it. Interaction states are checked through `WithState`. It found nothing to fix.

### Added
- `AXTree.UpdateWithChanges(cs, styles)` updates an accessibility tree after an edit and returns `*Changes`: nodes added and removed (all of them, and the roots of those subtrees), nodes moved to another parent (`Move`), parents whose children changed (`ChildListChange`, with gained, lost and reordered), and nodes whose role, name, description, state, value or text changed (a position in set or set size that moved only because of siblings is left out, as under Changed). `AXTree.ChangesTo(later, cs)` gives the same records for any two trees, and `UpdateWithChanges` equals `ChangesTo` on fresh builds.
- `Styles.ReachSince(prev)` and `StyleReach` say which elements a restyle may have changed (an over-approximation, false when every style was dropped), and `ComputedStyle.Same` tells whether two elements share one computed style. The accessibility update reads them to leave nodes whose style is untouched alone.
- `UpdateInfo` gains `Examined` (nodes read again) and `PatchDeclined` (why a fresh build was used).
- `SanitizeTemporalValue(typ, value)` applies the value sanitization algorithm of the date, month, week, time and datetime-local input types (HTML Standard section 4.10.5).
- Accessibility: `Node.Grid` and `GridPosition` give the row index, column index, row and column count and row and column span of tables, grids, tree grids, their rows and cells, as properties `rowindex`, `colindex`, `rowcount`, `colcount`, `rowspan` and `colspan` (so `TreeDiff` sees them; the Chrome-shaped export does not carry them). Values come from `aria-rowindex`, `aria-colindex`, `aria-rowcount`, `aria-colcount`, `aria-rowspan` and `aria-colspan` when valid, otherwise from the HTML table model (spans, `thead`/`tbody`/`tfoot` with the footer last, `rowspan="0"`, rows adopted by `aria-owns` last); a row or cell without an index counts on from the one before. Nested tables count apart.
- `env(name)` and `env(name, fallback)` (CSS Environment Variables 1) substitute at computed-value time like `var()`, in any property, in shorthands, inside `calc()` and other functions, in fallbacks and in custom property values; an unknown name without a fallback makes the declaration invalid at computed-value time, and a malformed `env()` drops it at parse time. The values come from the new `ContextLists.Environment` (variable name to CSS text; indexed variables as `"viewport-segment-width 0 0"`), laid over the user agent's variables: `safe-area-inset-*` and `safe-area-max-inset-*` (`0px`), `keyboard-inset-*` (`0px`) and `preferred-text-scale` (`1`); `titlebar-area-*` and `viewport-segment-*` have no value until set. `EnvironmentDefaults()` returns them. Media queries and container queries do not read `env()`.
- `Styles.WithEnvironment(values)` changes the environment and computes again only the elements whose declarations read `env()` (and what inherits from them), returning the new styles and the elements whose style was replaced; the result equals a fresh cascade under the new values.
- `Styles.PseudoStyle` takes `highlight(name)` for the custom highlight pseudo-element `::highlight(name)`: the name is case-sensitive, it takes the highlight properties (shorthands such as `background` expand there as in `::selection`) and inherits from the same highlight of the parent element (CSS Pseudo-Elements 4, section 3.1).
- `StyleContext.AnyPointers` (a `PointerCapabilities` set of `PointerCapFine` and `PointerCapCoarse`) states every pointer accuracy the host has, so with a mouse and a touchscreen both `(any-pointer: fine)` and `(any-pointer: coarse)` match and `none` matches nothing (Media Queries 4 section 5.3). Left empty, `AnyPointer` still says what any-pointer is. `css.Environment` gains `AnyFine` and `AnyCoarse` for the same. `any-hover` answers for the host as a whole through `NoAnyHover`, independent of `NoHover`.
- Accessibility: a `button` (or an `input` button for `popovertarget`) with `popovertarget`, or with `command` `show-popover`, `hide-popover` or `toggle-popover` and `commandfor`, states `expanded` true or false from the target's `ContextLists.PopoverOpen` state, whatever `aria-expanded` says, and has a `details` relation to its popover while it shows unless `aria-details` is set. A disabled button, an id that names nothing and other commands state nothing.
- `Styles.VisitedPseudoStyle(n, kind)` is `Styles.VisitedStyle` for a pseudo-element: the style `::before`, `::after`, `::marker` and the other pseudo-elements `Styles.PseudoStyle` names paint with when their element, or a link above it, is in `ContextLists.Visited`. A rule such as `a:visited::before { color: green }` applies to it, and it inherits from the visited style of its element. As for `VisitedStyle`, read only `VisitedColorProperties` from it.
- Media feature values take every math function of CSS Values 4: `round()` with its strategies, `mod()`, `rem()`, `sin()`, `cos()`, `tan()`, `asin()`, `acos()`, `atan()`, `atan2()`, `pow()`, `sqrt()`, `hypot()`, `log()` and `exp()`, the constants `e`, `pi`, `infinity`, `-infinity` and `NaN`, and angle units, with the type rules of section 10 (a number, length, angle or resolution each where the grammar says so). A length that comes out NaN is zero and an infinite one the largest length.
- `ComputedStyle.Specified(name)` says how the winning declaration of a longhand specified its value: a CSS-wide keyword (`revert` and `revert-layer` included), a system color keyword, `currentcolor`, an ordinary value, or nothing (`Specified`, `SpecifiedKind`, with `Origin` and `Important`). A computed value cannot tell `color: CanvasText` from `color: inherit`, which forced colors treat differently. Reading allocates nothing.
- `::search-text`, the highlight of find-in-page matches, and `::search-text:current` for the match the user is on (Selectors 4 time-dimensional `:current`, valid only after `::search-text`). `Styles.PseudoStyle` takes `search-text` and `search-text:current`; both take the highlight properties and inherit from the parent's highlight like `::selection`. The user agent sheet paints matches yellow (`#ffff00`) and the current one orange (`#ff9632`), with black text.
- `:autofill` and `:-webkit-autofill` match the `input`, `textarea` and `select` elements the caller lists in `ContextLists.Autofill` (new `StateAutofill` for `WithState`). The user agent sheet gives them Chrome's autofill look: a `#e8f0fe` background with no image and `fieldtext` text, all `!important`.
- `ComputedStyle.UsedDirection` gives the direction an element lays out in: the computed `direction`, except `ltr` in a vertical writing mode with `text-orientation: upright` (CSS Writing Modes 4, section 5.1). `Get("direction")` still reads the computed value that children inherit.
- `:popover-open` and `:modal` match the elements the caller lists in `ContextLists.PopoverOpen` and `ContextLists.Modal` (or answer for through `WithState` with the new `StatePopoverOpen` and `StateModal`), as the popover and modal dialog states of the HTML Standard (sections 6.12 and 4.16.3). The user-agent sheet then shows a showing popover and places a modal dialog and its `::backdrop`; without them a popover stays hidden. A restyle after a change of either list recomputes the document.
- `ComputedStyle.GetExact` reads a computed value with resolved lengths and numbers at full float64 precision. `Get` keeps the CSSOM serialization (six significant digits for px lengths), so a consumer that lays text out no longer loses sub-pixel amounts from `em`, `ch` and `calc()` lengths.

- `Styles.StartingStyle` computes an element's starting style: its style with the rules inside `@starting-style` applied in addition (CSS Transitions 2, section 3.3). Those rules, written at the top level, inside `@media` and `@supports`, or nested in a style rule, take part in no other style, so `ComputedStyle` never shows them.
- View transition pseudo-elements: `Styles.PseudoStyle` takes `view-transition`, `view-transition-group(name)`, `view-transition-image-pair(name)`, `view-transition-old(name)` and `view-transition-new(name)` for the root element, with `.class` after the name for each class of the element's `view-transition-class`. Rules written with a name, `*` or classes (`::view-transition-group(*.card)`, CSS View Transitions 1, section 3.2, and 2) match by name and class and cascade with the specificity the specification gives them. Each inherits from the pseudo-element above it.
- `:active-view-transition` and `:active-view-transition-type()` match the root element of a document with an active view transition. The caller says so through `StyleContext.ViewTransition` and `ContextLists.ViewTransitionTypes`, or `WithViewTransition` for a `Matcher`.
- `Styles.StartingPseudoStyle` computes the starting style of a `::before`, `::after`, `::marker` or other pseudo-element that `PseudoStyle` names: its style with the rules inside `@starting-style` applied in addition (CSS Transitions 2, section 3.3).
- `FormStates` carries the value state a form's user changes: `WithPlaceholderShown` (`:placeholder-shown`), `WithValid` (`:valid` and `:invalid`), `WithInRange` (`:in-range` and `:out-of-range`), `WithUserValid` and `WithUserInvalid` (`:user-valid` and `:user-invalid`, which never matched before), with the new kinds `FormPlaceholderShown`, `FormValid`, `FormInRange`, `FormUserValid` and `FormUserInvalid`. Through `StyleContext.Forms` or `WithFormStates` they replace what the markup says. `Styles.Restyle` carries the overrides to the new snapshot and computes the styles again.
- `::target-text`, `::spelling-error` and `::grammar-error` take only the properties of a highlight and inherit from the same pseudo-element of the parent, as `::selection` does.
- Media states: `:playing`, `:paused`, `:seeking`, `:buffering`, `:stalled`, `:muted` and `:volume-locked` match the `audio` and `video` elements the caller lists in `ContextLists.Playing`, `Paused`, `Seeking`, `Buffering`, `Stalled`, `Muted` and `VolumeLocked` (Selectors 4, section 11.3), or answer for through `WithState` with the new `StatePlaying` to `StateVolumeLocked`. `:open` and `:closed` also cover a `select` and an `input` with a picker (date, time, datetime-local, month, week, color) whose picker the caller lists in `ContextLists.Open` (`StateOpen`); `details` and `dialog` still follow their `open` attribute.
- Forced colors mode (CSS Color Adjust 1, section 3): with `StyleContext.ApplyForcedColors` set, elements whose `forced-color-adjust` is `auto` compute every colour that is not a system colour to one (`color` and the other foreground colours to CanvasText, `background-color` to the opposite of the element's colour with its own alpha), `box-shadow` and `text-shadow` to `none`, `background-image` to `none` unless it holds a `url()`, `color-scheme` to `light dark`, and `accent-color` and `scrollbar-color` to `auto`; `forced-color-adjust: none` and `preserve-parent-color` opt out. `mark` uses Mark and MarkText. The system colors default to the emulation palettes of section 5.2, light or dark by `StyleContext.DarkScheme`.
- `ContextLists.SystemColors` replaces system colors by keyword (for example `"Canvas": "#202124"`); deprecated keywords follow the keyword they stand for. It works with or without forced colors.
- `app-region` (`none`, `drag`, `no-drag`; also `-webkit-app-region`) is computed, not inherited.
- `ContextLists.FormAssociated` lists custom elements the host defined as form-associated: they are labelable elements, so a label's `for` attribute or first labelable descendant can name them (`:hover` and `:active` on a label reach them) and the accessibility tree names them from their labels.
- The `corner` shorthand and the per-corner and per-side shorthands (`corner-top-left`, `corner-block-end`, and the rest) set a corner shape and a radius together (CSS Borders 4, section 3.9); what a value leaves out resets.
- `ContextLists.Visited` lists the links the user has visited, and `Styles.VisitedStyle` gives the style a visited link paints with: `:visited` matches the listed links and `:link` the others, and what a link sets is inherited by the elements inside it. `Styles.ComputedStyle` and every selector API answer as if nothing were visited, as HTML and Selectors 4 require, so `:visited` matches nothing there. A renderer reads only `VisitedColorProperties` from the visited style. Under forced colors a visited link takes `VisitedText`.
- `accessibility.Node.LiveRegion` gives the live region a node belongs to (`Root`, `Live`, `Atomic`, `Relevant`: WAI-ARIA 1.2 container-live, container-atomic and container-relevant), and `Node.ContainerBusy` is container-busy. A role-less `div` or `span` with `aria-live` is a node of its own that states `live`, `atomic` and `relevant`.
- `ContextLists.DisabledScrollButtons` (a list of `ScrollButton`) names the scroll buttons that cannot scroll. `::scroll-button(*):disabled` and `:enabled` are valid selectors (CSS Overflow 5, section 3.4); a listed button matches `:disabled` and every other `:enabled`. The user-agent sheet gives `::scroll-button(*)` the defaults of a button, which only show when a style sheet of the page styles the button.
- `ContextLists.TargetCurrent` lists the elements that are the active scroll target of their scroll marker group, one per group. Each matches `:target-current` and so does its `::scroll-marker`, which may be followed by `:target-current` (`::scroll-marker:target-current`). `:target-before` and `:target-after` are valid and match nothing. `::column::scroll-marker` and `::column::scroll-marker-group` take a style from `Styles.PseudoStyle` on a multicol container. `scroll-marker-group` is validated: `none` or a placement and a kind, in either order.
- `:optimum`, `:suboptimum` and `:even-less-good` match a `meter` by the region its value falls in, from `value`, `min`, `max`, `low`, `high` and `optimum` with the HTML defaults and clamping. `meter::slider-track` and `meter::slider-fill` have a style through `Styles.PseudoStyle`, with the CSS Forms base-appearance defaults, and go by the browsers' names `::-webkit-meter-bar`, `::-webkit-meter-optimum-value`, `::-webkit-meter-suboptimum-value`, `::-webkit-meter-even-less-good-value` and `::-moz-meter-bar`.
- A missing (`none`) colour component carries into the component of the same role when a colour changes space, and an analogous set (the components with no counterpart) carries together, before `color-mix()` interpolates (CSS Color 4, section 13.4): `lab(50% none none)` converts to `lch(50 none none)`. `css.ComponentRole` and `css.ColorComponentRole` expose the table.
- `ContextLists.Open` also opens `details` and `dialog` elements: a listed one matches `:open` whatever its `open` attribute says.

### Fixed
- `text-emphasis` and `-webkit-text-stroke` expand to their longhands (`text-emphasis-style` and `-color`, `-webkit-text-stroke-width` and `-color`) on every element and in the highlight pseudo-elements, which take `text-emphasis-color` and the stroke through them; before, the shorthand set nothing (CSS Text Decoration 4, section 4.1).
- The basic shapes of `shape-outside` and `offset-path` compute their lengths to px, as `clip-path` does: `em`, `rem`, `ex`, `ch`, viewport and container units, and every `calc()`, `min()` or `max()` that has a value now (`calc(1em + 10%)` computes to `calc(10% + 16px)`). A `shape-outside` image or gradient stays as written.
- `ComputedStyle.Specified` describes the declaration as the author wrote it, also under forced colors, where it used to report the forced `CanvasText`. New `Specified.Forced` says forcing replaced the value.
- Forced colors (`StyleContext.ApplyForcedColors`) now force a color that an element inherits through an ancestor opted out with `forced-color-adjust: none` (CSS Color Adjust 1 section 3.1). It used to keep the ancestor plain color. A system color the author wrote still stays on every adjusted property.
- A slider keeps the author's `background-color` where `forced-color-adjust` is `none` or `preserve-parent-color`; the forced colors rule that keeps its box transparent applies only to adjusted elements (CSS Color Adjust 1, section 3.2).
- Corner radii (`border-*-radius`) and the lengths of the basic shapes of `clip-path` compute to absolute lengths: `em`, `rem`, `ch`, viewport, container and absolute units read as `px`, and a negative radius is invalid (CSS Backgrounds 3, section 5.1; CSS Shapes 1, section 3). Two equal radii read as one.
- In forced colors mode the dark palette's `ButtonBorder` is white, as the other dark system colours are light on dark.
- In forced colors mode an `input[type=range]` keeps a transparent background in the dark scheme too, instead of having its scheme-dependent fill forced to opaque `Canvas`.
- In forced colors mode the initial `fill` of an element computes to `CanvasText` (stroke starts as `none` and is left alone), `svg` takes `forced-color-adjust: preserve-parent-color` and `foreignObject` takes `auto` (CSS Color Adjust 1, sections 3.1 and 3.3).
- The accessibility checker's label rules treat custom elements listed in `ContextLists.FormAssociated` as labelable.
- A shorthand in a highlight pseudo-element applies the longhands the pseudo-element takes: `::selection { background: yellow }` sets `background-color`, and `text-emphasis` sets `text-emphasis-color` (CSS Pseudo-Elements 4, section 3.2). The declaration used to be dropped whole.
- `animation-range`, `scroll-timeline` and `view-timeline` expand to their longhands (CSS Scroll-driven Animations 1, sections 2.3.3, 3.3.3 and 4.2): `animation-range: entry` sets `animation-range-start: entry 0%` and `animation-range-end: entry 100%`, and `view-timeline` also sets `view-timeline-inset`. They used to leave the longhands at their initial values.
- The `animation` shorthand takes the timeline (`animation: a 1s linear scroll()`, `view()` or a `--name`) and resets `animation-timeline` and `animation-range-*` when it does not (CSS Animations 2, section 3.9). It used to drop the whole declaration when it held a timeline.
- `animation-timeline`, `animation-range-start`, `animation-range-end`, `scroll-timeline-name`, `scroll-timeline-axis`, `view-timeline-name`, `view-timeline-axis`, `view-timeline-inset`, `timeline-scope`, `view-transition-name`, `view-transition-class` and `transition-behavior` are validated, with lengths resolved to px, so an invalid value drops the declaration instead of being kept as written.
- `currentcolor` inside `color-mix()` or as the origin of a relative colour stays tied to the element that inherits the value: `background-color: inherit` under a parent whose colour is `color-mix(in srgb, currentcolor, green)` mixes with the child's own `color` (CSS Color 4, section 4.4; CSS Color 5, sections 3 and 4).
- `filter()` is accepted as an image in `background-image`, `background` and the other image properties (Filter Effects 1, section 13). The declaration used to be dropped.
- `-webkit-user-select` is an alias of `user-select`; it used to be a separate property.
- `corner-shape` and the side and logical shorthands (`corner-top-shape`, `corner-block-start-shape`, and the rest) expand to the corner longhands, the logical `corner-start-end-shape` forms follow the writing mode and direction, and values are checked: a keyword (round, scoop, bevel, notch, square, squircle) or `superellipse()` with a number or an infinity (CSS Borders 4, section 4.2). Any text used to be accepted.
- An `@import` is honoured after rules that were dropped at parse time: an unknown at-rule, `@media;`, `@page;` or `@keyframes k;` without a block, and a style rule with an invalid selector. Only an honoured rule ends the place where an import may stand (CSS Cascade 4, section 2).
- `counter()` and `counters()` validate their style argument: `none`, a string, a number, a CSS-wide keyword, `default`, a malformed `symbols()` and a trailing comma make the `content` declaration invalid, so an earlier valid declaration stands (CSS Counter Styles 3, section 3.1).
- `overflow: overlay` (and `overflow-x`, `-y`, `-block` and `-inline`) is accepted and computes as `auto`; it used to drop the declaration.
- A list box `select` with `size=0` has four rows, as with no `size` attribute; its `block-size` used to compute to 0.

## [1.6.1] - 2026-12-09

Bug fixes only; the exported API is unchanged.

### Fixed
- `--x: inherit` on a custom property registered with `inherits: false` takes the parent's computed value. It used to compute to the initial value. `unset` on such a property still gives the initial value (CSS Cascade 5, section 7.3).
- `display: math` computes to `math` (an inline-level math box), and to `block math` when blockified, instead of `block math` always (CSS Display 3, section 2).
- The `background` shorthand accepts `text` and `border-area` as the clip, before or after an origin box. A lone clip-only value sets `background-origin` to `border-box` (CSS Backgrounds 4). The whole declaration used to be dropped.
- With `text-orientation: upright` in `vertical-rl` or `vertical-lr` the used direction is `ltr`, so logical properties, including logical keyframe properties, map as for `ltr` there whatever `direction` computes to (CSS Writing Modes 4, section 5.1). Children still inherit the computed `direction`.
- A gradient that does not match its grammar drops the declaration, in `background`, `background-image`, `mask-image` and the other image properties, so an earlier declaration stands: unknown angle units such as `90degree`, `to` with two sides on one axis, a hint first, last or next to another hint, more than two positions on a stop, a bad `in` interpolation, and the like (CSS Images 3 and 4, section 3). A single colour stop is valid.
- `url()` written with an escaped name (`U\72 l("a.png")`) is `url()`, and the computed value is written `url("a.png")` in either case. A `url()` or other block left open at the end of the style sheet is closed in the computed value.
- `letter-spacing` accepts a percentage of the font size and keeps it in the computed value (CSS Text 4, section 7.2).
- `animation-name: ''`, and an empty string in the `animation` shorthand, are invalid: an empty string is not a keyframes name (CSS Animations 1, section 3.2).
- An important `revert-layer` rolls back by layer order, so it also skips the important declarations of later layers, which rank below it (CSS Cascade 5, section 7.3). In a keyframe, `revert-layer` gives the element's author-level value and `revert` the user-level one, instead of the initial value.
- `@supports at-rule(@name)` is supported for the at-rules the library reads, escapes in the name included. `selector()` is unsupported when a forgiving `:is()`, `:where()`, `:has()` or `:not()` holds an invalid item (CSS Conditional 4 and 5, section 2.3).
- Media queries take calculations for `resolution` (`calc(2x - 96dpi)`), for ratios (`calc(2 * 59) / 79`) and for `grid` and other integer features, and `sign()` and `abs()` work in them, with font-relative lengths at the initial font size (Media Queries 4, section 2.4.3).
- Nesting: a forgiving list that names `&` in an item it dropped (`:is(.a, !&)`) still makes the selector contain a nesting selector, so it is not made relative to the parent; a nesting selector inside `:has()` is invalid when the parent selector itself holds `:has()` (CSS Nesting 1, section 3); and `&` in `@scope (&)` inside a style rule is that rule's selector instead of the document element.
- `:lang(0)`, and a `:lang()` list holding a bare number, are invalid selectors (Selectors 4, section 9.1).
- `css.Color.NRGBA` returns white or black for a `lab()` or `lch()` colour at 100% or 0% lightness (and beyond) whatever its chroma, as for `oklab()` and `oklch()` (CSS Color 4, section 13.2).

## [1.6.0] - 2026-12-09

### Added
- Declarative shadow roots: a `<template shadowrootmode>` attaches a shadow root to its host while parsing (`WithDeclarativeShadowRoots`, on by default). `Node.ShadowRoot`, `Node.Host`, `Node.ShadowRootInfo` (a `ShadowRootInfo` with `Mode`, `DelegatesFocus`, `Clonable`, `Serializable` and `ManualSlots`; `ShadowMode` is `ShadowOpen` or `ShadowClosed`), `Node.ContainingShadowRoot`, `Document.ShadowRoots`, `Document.HasShadowRoots`, and the node kind `ShadowRootNode`, which has no parent and is reached only through its host.
- Slots and the flat tree: `Node.IsSlot`, `Node.AssignedSlot`, `Node.AssignedNodes`, `Node.FlatParent`, `Node.FlatChildren`, `Node.FlatDescendants`.
- Shadow-scoped cascade: per-tree style sheets, `:host`, `:host()`, `:host-context()`, `::slotted()`, `::part()` with `exportparts`, `:has-slotted`, context ordering, and inheritance through the flat tree.
- `@scope (:host)` in a shadow root: the host is the scoping root, so `:scope` styles it and rules inside the scope reach the tree.
- `Node.FlatNextSibling` and `Node.FlatPrevSibling`: constant-time steps along the flat tree.
- The accessibility tree follows the flat tree: shadow content appears under its host, slotted nodes where their slot is, and light nodes no slot takes are left out. The checker's own DOM walks are not yet flat.
- `Styles.FirstLineStyle`: the style an element has on the first line of its block, so `em` resolves against the `::first-line` font size.
- Chained pseudo-elements (CSS Pseudo-Elements 4, section 4.1): `::before::marker` and `::after::marker` are valid selectors, and `Styles.PseudoStyle(n, "before::marker")` returns the marker's style, which inherits from the `::before` (or from the element when no rule styles it). `::slotted(<compound>)::before`, `::slotted(...)::after` and `::part(name)::before` style that pseudo-element of the slotted or exported element, in the tree the rule is written in; `Selector.PseudoElement` reports a chain as `before::marker`.
- Tree-scoped names (CSS Shadow 1, section 4.2): a `@keyframes` rule in a shadow root's sheet belongs to that tree and no longer leaks into `Styles.Keyframes`, which now answers for the document's own tree. `Styles.KeyframesFor(n, name)` and `Styles.KeyframesIn(tree, name)` resolve a name from the tree of the declaration that set it, then the tree of the shadow host, outwards; `ResolveAnimations` and `ResolveKeyframes` use that lookup, and `ChangedKeyframes` reports shadow-tree changes too.
- For tree-scoped `@font-face`, `@counter-style` and the like, which a renderer reads from the sheets: `Styles.ReferenceTree(n, prop)` names the tree a reference such as `font-family` belongs to (inherited references keep the tree they were set in), `Document.TreeScopes(n)` lists the trees to search in order, and `Document.StylesheetsIn(root)` returns the `<style>` sheets of a shadow tree, which `Document.Stylesheets` leaves out.

### Changed
- `Styles.Keyframes` now answers only for the document's own tree: `@keyframes` rules in a shadow root's style sheets no longer leak into it. Use `Styles.KeyframesFor` or `Styles.KeyframesIn` to find a name from a shadow tree.

### Fixed
- `flex-basis` with a unitless non-zero number or a negative length, and a negative `flex-grow` or `flex-shrink`, are invalid and dropped.
- A `flex` shorthand with an invalid component is dropped whole (`flex: 0 0 4` is two factors and a bad basis), and a `calc()` that resolves to a number is a flex factor: a negative result clamps to zero and `calc(infinity)` to the largest supported value (CSS Values 4, section 10.7).
- A declaration with a bad `var()` fallback is now invalid, as the CSS specifications say, so an earlier declaration of the property wins and `@supports` reports it unsupported. Bad means a top-level `;` or `!`, a bad string or url, or `!important` inside the fallback. An empty fallback, or a `;` or `!` inside brackets, stays valid. `var(1px)` parses and names no custom property, so its fallback applies; `--` alone is not a custom property name.
- A registered `<color>` custom property that holds `light-dark()` now follows the element's used `color-scheme`, including a scheme the element sets itself.

## [1.5.0] - 2026-12-08

### Added

- `FontQuery` carries `WritingMode` and `TextOrientation`. In upright vertical text `ch` is the advance of "0" down the column (CSS Values 4, section 6.1.1), so a `FontMetricsFunc` that has both advances can answer with the vertical one when the query says so. Without a measurement, `ch` there is 1em (the zero is 0.5em wide by 1em tall) instead of half an em.

### Fixed

- The fallback of `anchor()` and `anchor-size()` may hold anchor functions of its own, also inside `calc()`, to a nesting of 8; `top: anchor(top, anchor(--a1 bottom))` was dropped (CSS Anchor Positioning 1, sections 3.2 and 5.1). A deeper one is invalid.
- `font-synthesis` sets `font-synthesis-position` with the other three, so `font-synthesis: none` turns the position synthesis off too (CSS Fonts 4, section 7).
- The one-side border shorthands, `border-block-start`, `border-inline-end` and the rest, take width, style and colour in any order, as `border` does (CSS Logical Properties 1, section 4.4); only the order width, style, colour worked.
- A position set through the `background` shorthand reads back from `background-position` as the pair of its axes (`calc(100% - 358px) 8px`); it read as empty (CSS Backgrounds 3, section 3.6).
- `currentcolor` inside a colour function is the element's `color`: `color-mix(in oklab, currentColor 10%, #0000)` and `rgb(from currentcolor r g b / 50%)` were invalid. A `border` or `border-right` declaration with such a colour was dropped whole, width and style included, and the border vanished; `border-inline-end: 1px dashed color-mix(...)` kept its width and style but fell back to `currentcolor` (CSS Color 5, sections 3 and 4). In `color` itself it is the inherited color.

## [1.4.0] - 2026-12-08

### Added

- The `::column` pseudo-element (CSS Multi-column 2, section 4.8). The selector is valid, `@supports selector(::column)` is true, and `Styles.PseudoStyle(n, "column")` returns the style the column boxes of a multi-column container share. Only `scroll-margin` (and its longhands), `scroll-snap-align`, `scroll-snap-stop` and custom properties apply; other declarations are ignored. An element that is not a multi-column container has none.
- Anchor functions survive the cascade (CSS Anchor Positioning 1, sections 3.2 and 5.1). `anchor()` is a value of the inset properties (`top`, `left`, `right`, `bottom` and the logical insets, `inset` and its shorthands), `anchor-size()` of those, the margin properties and the sizing properties (`width`, `height`, `min-*`, `max-*` and the logical sizes). They are operands of `calc()`, `min()`, `max()` and `clamp()`, and the computed value keeps them as text with the arguments normalised (`calc(anchor(--a right) + 5px)`, `anchor(--a 50%, 16px)`); the fallback length is computed, the function is not, since it needs layout. A bad argument, or a function in another property, drops the declaration.
- `Styles.PositionTry(name)` returns the winning `@position-try` rule of a dashed name as a `PositionTryRule`: its declarations of the properties the draft allows (position-anchor, position-area, insets, margins, sizes and the self-alignment properties) with shorthands split into longhands, its origin and layer. `!important` declarations and other properties are left out. `anchor-name`, `anchor-scope`, `position-anchor`, `position-area`, `position-try-*` and `position-visibility` were already known properties.
- `line-clamp` and `-webkit-line-clamp` expand to `max-lines`, `block-ellipsis` and `continue` (CSS Overflow 4, sections 5.1 and 5.1.1), so when both are set the one later in the cascade order decides all three, and either reads back from the longhands. `max-lines` and `block-ellipsis` are typed.

### Fixed

- `Styles.WithContext` reused the shared styles when only the viewport size changed while a media size was set, so `vw` and `vh` kept the old viewport. The viewport size now counts as a change of context (Values 4 section 6.1.2).
- `currentcolor` inherits as the keyword for `outline-color`, and for the entries of a rule colour list (`column-rule-color: currentcolor, red` and the row and `rule-color` forms): a child that says `inherit` resolves the keyword against its own `color` rather than taking the parent's resolved colour (Color 4 section 4.4).
- `list-style-type` is validated (CSS Lists 3 section 3.3; Counter Styles 3 section 6): `none`, a string, a counter style name, or `symbols()` with a valid type and enough symbols. An invalid value, such as `symbols(a b c)` or `symbols(numeric '0')`, is dropped, so the earlier declaration stands; the `list-style` shorthand checks its type the same way.
- The `background` shorthand checks its position with the grammar of `background-position`: `0 0 1em` and the like (a third value after lengths) drop the declaration, and the four-value form `right 10px bottom 20px` expands to the right edge offsets (Backgrounds 3 section 3.6).
- `currentcolor` in `box-shadow` and `text-shadow`, written or implied by an omitted colour, inherits as the keyword: a child that says `inherit` resolves it against its own `color`. A colour property whose parent had been read first kept the parent's resolved colour for `inherit`; the keyword form is now kept with each style.

## [1.3.0] - 2026-12-08

### Added

- `light-dark()` takes images: `background-image: light-dark(url(a), url(b))`, and in `mask-image`, `border-image-source`, `list-style-image` and the `background` shorthand. The color scheme in use picks the first or the second image; `light-dark()` inside a gradient resolves too.
- `::scroll-button()` pseudo-elements: the selector takes `*` or a direction (`up`, `down`, `left`, `right`, `block-start`, `block-end`, `inline-start`, `inline-end`, `prev`, `next`) and is otherwise invalid. `Styles.PseudoStyle(n, "scroll-button(block-end)")` returns the style. A direction also matches the rules written for it in the other vocabulary (physical or flow-relative, by the element's writing mode and direction) and for `*`.
- The `grid-lanes` shorthand (an optional area string, a track list and the orientation, in any order) expands to `grid-template-columns`, `grid-template-rows`, `grid-template-areas` and `grid-lanes-direction`, and reads back from them.
- `WithXML` and `Document.XML`: for an XML document (XHTML) read with the HTML algorithm, attribute names keep their case and every lookup by name (`Node.Attribute`, `Node.Get`, attribute selectors, `attr()`) is exact. The library still has no XML parser: element names stay lower case and namespace prefixes are not resolved.
- `column-height` is typed (`auto` or a non-negative length), and `columns` takes a column height after a slash (`columns: 2 / 30px`, Multi-column 2).
- CSS Gap Decorations: `column-rule-width`, `-style` and `-color`, and the `row-rule-*` forms, are lists with `repeat(<integer>, ...)` and `repeat(auto, ...)` (at most one auto repeater, counts fold from `calc()` and are bounded at 1048576). The shorthands `column-rule`, `row-rule`, `rule`, `rule-width`, `rule-style`, `rule-color`, `rule-break` and `rule-visibility-items` expand to the longhands and read back when the longhands agree. The inset family (`column-rule-inset`, `-cap`, `-junction`, `-start`, `-end` and the `row-` and axis-less forms) accepts a length, a percentage or `overlap-join`, with the draft's one-slash two-part form. Typed reads: `ComputedStyle.GapRuleWidths`, `GapRuleStyles`, `GapRuleColors` (generic `GapList` with `Expand(n)`, the draft's assignment of values to gaps), `GapRules(axis, n)` (width, style and color of each gap) and `GapRuleInsets`. Rule lists do not interpolate item by item in keyframes yet.

### Changed

- `tab-size` given as a length computes to an absolute length (Text 3 section 6.2): `tab-size: 2em` at a 16px font size computes to `32px`, where 1.2.0 kept `2em`.

### Fixed

- `tab-size` takes only a non-negative number or length (Text 3 section 6.2): a percentage, a negative value or a keyword is invalid, so `tab-size: 0; tab-size: 100%` computes to 0.
- `StyleContext.MediaWidth` and `MediaHeight` give the width and height media features a size of their own, so a paged output can show media queries the default page area while `vw` and `vh` measure the actual page area (Paged Media 3 section 6). Zero keeps the viewport for both.
- Container query units in the length of an `@container` condition (`@container (min-width: 30cqw)`) measure the nearest container above the queried one, or the small viewport when there is none, instead of failing the condition.
- `calc()` multiplies and divides values of different dimensions as Values 4 §10.9 asks: `calc(1px * atan2(1, 1) / 1rad)` is `0.785398px`. A product that no division brings back to a single dimension or a number is invalid.

## [1.2.0] - 2026-12-07

### Added

- Container queries and container query units. `@container` rules (size, named, `not`/`and`/`or`, comma-separated lists of conditions, and `style()` queries) and the units `cqw`, `cqh`, `cqi`, `cqb`, `cqmin` and `cqmax` work once the host says how big each container is: `StyleContext.Containers` takes a `ContainerSizer` (`ContainerSizes` adapts a function) that gives a container's content-box size. `Styles.WithContainerSizes` restyles below the containers whose size changed and returns the elements whose style differs, so a layout loop can repeat until nothing changes. Without sizes a container query never matches and a container unit measures the small viewport. `container`, `container-name` and `container-type` are typed.
- Typed `attr()`: `type(<syntax>)`, a unit keyword, `number` and `raw-string`, substituted per element. `attr(<name> url)` is a `<url>` as the first argument of `target-counter()`, `target-counters()` and `target-text()`.
- Sizing functions: `fit-content(<length-percentage>)`, `-webkit-fill-available` and `calc-size()` on the sizing properties.
- Grid lanes: `display: grid-lanes` and `inline-grid-lanes` (also as `block grid-lanes` and `inline grid-lanes`), `fit-tolerance` and its older name `flow-tolerance`, `grid-lanes-direction` (`normal | [ row | column ] [ fill-reverse || track-reverse ]?`, computed in canonical order) and `grid-lanes-pack` (`normal | dense`). The `grid-lanes` shorthand of the older drafts is not read.
- The legacy `-webkit-device-pixel-ratio` media feature with its `-webkit-min-` and `-webkit-max-` forms, and `@supports font-tech()` and `font-format()`.

### Changed

- `text-transform` accepts `full-width` and `full-size-kana` (Text 3), in canonical order.
- `column-count` and `column-width` have typed grammars: zero, negative and non-integer counts are invalid, so `columns: 8 normal` is dropped.
- `column-rule-color: inherit` (and the other color properties whose initial value is `currentcolor`) inherits the keyword and resolves against the child's `color`.
- `grid-template-columns: masonry` is invalid.
- The default style sheet no longer carries the rules for a drop-down `select` with base appearance (minimum sizes from `calc-size()`, `::picker(select)`): base appearance is opt-in through `appearance: base-select`, which no selector can see, and the rules reshaped every select.

### Fixed

- A `style()` container query naming `--` alone no longer panics.
- A `select` is no longer 96px tall: the default sheet's list box rule (`block-size` from `size`, `overflow: auto`) applies only to a `select` rendered as a list box (`multiple`, or a `size` above 1), and its drop-down rules only to the others, as the HTML Rendering section says.
- `content: target-counter(attr(href url), page)` computes instead of being dropped.
- `@container (a), (b)` matches when any condition in the list holds (Conditional 5); each item may name its own container.
- Container query units inside gradients and other image values (`background-image`, `mask-image`, `border-image-source`, `list-style-image`) are resolved against the element's containers when their sizes are known.
- A container query unit in `font-size` measures the element's containers instead of the small viewport.
- `css.ParseColor` no longer panics on a font- or viewport-relative length in a
  color channel (`lch(0em 0 0)`, `rgb(1rem 0 0)`, `lch(1vw 0 0)`, or a unit
  written with an escape). A length is not valid in a color channel (CSS Color
  4 section 4), so the call returns an error, as the cascade already treats
  the same text in a stylesheet or style attribute as an invalid declaration.
  The same fix covers the color reader the accessibility checker uses.

## [1.1.1] - 2026-12-03

### Added

- `ComputedStyle.SpecifiedDisplay`: the element's `display` as declared, in the
  short form `Get` uses, before blockification. A float, an absolutely
  positioned element, the root element and a flex or grid item compute to a
  block-level `display` (CSS Display 3 section 2.7), so `Get("display")` on a
  float declared `inline-flex` reads `flex`; `SpecifiedDisplay` still reads
  `inline-flex`, which tells a caller the inner display type.

### Fixed

- `steps()` keeps `jump-start`, `jump-none` and `jump-both` as written when
  serialized (`steps(2, jump-start)`, no longer `steps(2, start)`); `jump-end`
  and `end` still read as `steps(2)`.
- `object-position` takes a unitless `0` as the offset in its three- and
  four-value forms (`top 0 right 1px` is `calc(100% - 1px) 0px`, no longer
  refused and reset to `50% 50%`).
- `background-size` computes as browsers report it: a single value is the value
  and `auto` (`10px` is `10px auto`), two `auto`s are `auto`, and lengths are in px
  (`1em` is `16px auto`). A negative or malformed size is invalid.
- The `background-*` longhand lists (`background-position-x` and `-y`, `-size`,
  `-repeat`, `-clip`, `-origin`, `-attachment`, `-blend-mode`) read back as long
  as the `background-image` list: a longer list is cut, and a shorter one repeats
  from its start (`background-position: left, right` with one image reads `0%`
  for `background-position-x`).

### Notes

- The initial `font-family` stays `serif`. Browsers take it from the platform's
  default font settings, so it is not fixed by a standard; callers that need
  another default set `font-family` on the root.

## [1.1.0] - 2026-12-03

### Added

- `Styles.Registrations` and `PropertyRegistration`: the document's `@property`
  rules (CSS Properties and Values API 1). A registered custom property now takes
  its initial value when nothing sets it, does not inherit when `inherits` is
  false, and has a value that does not match its syntax treated as unset; a
  matching value is computed to its canonical form (`calc(1px + 2px)` is `3px`).
  `ResolveAnimations` reports a registered custom property that a keyframe sets,
  so a caller can interpolate it by its syntax.
- `font` takes the system font keywords (`caption`, `icon`, `menu`,
  `message-box`, `small-caption`, `status-bar`), as Chrome reports them on Linux:
  a 16px Arial in the normal style and weight.
- The `table` element's `border` attribute sets the four border widths (1px when
  the value does not parse).
- `WithFontMetrics`, `FontQuery`, `FontMetrics` and `FontMetricsFunc`: the caller
  measures the primary font, and the `ex`, `ch`, `cap` and `ic` units (and the
  root-relative `rex`, `rch`, `rcap` and `ric`) take its x-height, zero advance,
  cap height and ideograph advance. Without it, or for a measurement the
  function leaves at zero, the estimates stay (half an em, 0.7 em, one em).
  `font-size` in `ex` is relative to the parent's font.
- `ComputedStyle.InvalidDeclarations` and `Styles.InvalidDeclarations`, with
  `InvalidDeclaration`: the declarations that won the cascade but are invalid at
  computed-value time (a `var()` that does not fit the property, a shorthand
  that does not expand after substitution, a custom property that refers to
  nothing or does not fit its registered syntax), with their source.

### Changed

- Several computed values now read back in the forms browsers report, so code
  that compared serialized values from 1.0.0 sees new strings: multi-word
  `font-family` names are quoted, `font-stretch` is a percentage, a numeric
  `line-height` reads as px through `Get` (descendants still inherit the
  number), animation times are in seconds, `object-position` and
  `background-position-x`/`-y` keywords become percentages, and px lengths are
  written with six significant digits. Details under Fixed.

### Fixed

- Media features with a length now match in `vw`, `vh`, `vmin`, `vmax` (and the
  small, large and dynamic forms) and with `calc()`, `min()`, `max()` and
  `clamp()`, including on the left of a range: `(min-width: 50vw)`,
  `(min-width: calc(400px + 400px))`.
- `width: calc(50% - 10px)` no longer drops the length term of a sum with a
  percentage in a non-negative property.
- The default style sheet no longer sets `unicode-bidi: bidi-override` on every
  element: that block applies to ISO-8859-8 documents only. Block elements are `isolate`
  and `bdo` is `isolate-override`, as the HTML Standard's rules say.
- The default style sheet's table rules apply "only if border is not equivalent
  to zero": cells of `table[border=0]` no longer get a 1px inset border.
- Medium `monospace` is 13px: a font family list that is the generic `monospace`
  alone uses the fixed default size (`pre`, `code`, `kbd`, `samp`, `tt`), with the
  keyword scale of that size, and `em`, `larger`, `smaller` and inheritance
  under a parent that is not monospace start from the parent's size scaled to
  it. `ui-monospace`, named families and lists with other families keep 16px.
- `columns`, `grid-area`, `grid-row` and `grid-column` set their longhands.
  `place-content`, `place-items` and `place-self` keep `safe` and `unsafe`.
  `font-variant` and `font-synthesis` are expanded, and `font` resets the
  `font-variant-*` longhands instead of inheriting them. `column-width` has the
  initial value `auto`.
- `var()` in `padding-inline`, `padding-block`, `margin-inline`, `margin-block`,
  `inset-inline`, `inset-block` and the `border-inline-*` and `border-block-*`
  shorthands now substitutes into the physical longhands.
- A quoted `url('...')` in the `background` shorthand (a data: URL included)
  no longer makes `background-image` compute to `none`.
- `animation-delay` reads back the delay list, also when set through the
  `animation` shorthand.
- In `ResolveAnimations`, `box-shadow` is one animated property (not its
  `box-shadow-*` longhands) and `font-stretch` keeps that name (not `font-width`).
- The default style sheet is regenerated from the current HTML Standard text.
- `word-spacing` takes a percentage and keeps it in the computed value.
- `border-*-width: inherit` takes the width the parent specified, not the 0 the
  parent reads when it has no border style (the child's own style still decides
  whether the width applies); with nothing specified above it is `medium`, 3px.
- `align-items` and `justify-items` refuse `anchor-center` (`align-self` and
  `justify-self` keep it); `page` takes an identifier and refuses a string;
  `text-transform` takes `none`, `capitalize`, `uppercase` and `lowercase`
  alone, so `full-width` and `full-size-kana` are invalid, as in Chrome 156.
- An unquoted `font-family` name of several words that starts with a generic
  family or a CSS-wide keyword (`serif x`) is invalid, and the declaration is
  dropped; `x serif` is still a family name.
- Easing functions serialize as browsers do: `steps(4, end)` is `steps(4)`,
  `step-start` is `steps(1, start)`, `step-end` is `steps(1)`, and `linear()`
  lists every stop with its input (`linear(0 0%, 0.5 50%, 1 100%)`; a stop with
  two inputs becomes two stops).
- `object-position` computes as a position: keywords become percentages, an
  offset from the right or bottom edge becomes `calc(100% - 10px)`, lengths are
  in px, and a `calc()` sum puts the percentage first.
- `text-align` takes `-webkit-left`, `-webkit-center` and `-webkit-right`; the
  default sheet makes `center` and `caption` `-webkit-center`, and `th` centred
  unless its parent aligns text some other way. The engine keyword
  `-internal-center` stands for that last rule and is accepted from any source.
- `text-indent` takes `hanging` and `each-line`, in either order, and computes
  them after the length.
- The color scheme of an element decides its system colors and `light-dark()`:
  `color-scheme` is read (`normal` is light; `dark` is dark; `light dark` follows
  the host's preference; `only` is kept and serialized last). An element without
  `color-scheme` stays light under a dark host, as Chrome does. The initial
  `color` follows the scheme of the root element.
- The system colors have Chrome's values (`ButtonBorder` black, `Highlight`
  `rgba(0, 65, 198, 0.8)`, `SelectedItem` `#1967d2`, `GrayText` gray), and the
  deprecated system colors compute as CSS Color 4 section 6.3 maps them
  (`Menu`, `Window`, `InfoBackground`, `Background` are `Canvas`; `ThreeDFace`
  and `ButtonHighlight` are `ButtonFace`; `ActiveBorder` and `WindowFrame` are
  `ButtonBorder`; `WindowText` is `CanvasText`), in the light and dark scheme.
- The default style sheet's `table[border]` rules read the attribute as an
  integer: `border=05` is a border of 5, `border=" 0"` and `border=0px` are
  none. Their specificity is that of `table[border]`, so `table[frame]` rules
  after them win again.
- `font-family` prints a family name that is more than one word, or that needs
  escaping, as a quoted string (`"Open Sans", fantasy`, `"Times New Roman"`),
  as browsers do; a single identifier stays bare, also when it was quoted.
- `font-stretch` computes to a percentage (`condensed` is `75%`, `normal` is
  `100%`), also through the `font` shorthand.
- A numeric `line-height` reads as the length it multiplies out to under the
  element's font size (`1.5` at 16px is `24px`), also through the `font`
  shorthand; descendants still inherit the number.
- `animation-duration` with no duration computes to `0s` for an animation on
  the document timeline (it stays `auto` with a scroll, view or `none`
  timeline), and `animation-delay` is written in seconds (`100ms` is `0.1s`).
- `background-position-x` and `-y` compute as positions: keywords are
  percentages, `0` is `0px`, an offset from the right or bottom edge is
  `calc(100% - 10px)`, and a sum puts the percentage first.
- Registered custom properties compute `<angle>` to `deg`, `<time>` to `s` and
  `<resolution>` to `dppx`, and resolve font-relative lengths against the
  element's own font size.
- Lengths in px are written with six significant digits, as browsers do
  (`13.3333px`, `37.7953px`).
- The default style sheet gives text inputs `1px 2px` padding, a 2px inset border
  and the text cursor, buttons `1px 6px` padding and the default cursor,
  `textarea` the monospace font and `resize: both`, `label` the default cursor,
  and `meter` and `progress` `display: inline-block`.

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
