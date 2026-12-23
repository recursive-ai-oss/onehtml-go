package onehtml

import (
	"slices"
	"strings"

	"recursiveai.org/go/onehtml/internal/selector"
	"recursiveai.org/go/onehtml/internal/style"
)

// indexPseudo files the complex selectors of the rule that end in a
// pseudo-element under the pseudo-element's name, for [Styles.PseudoStyle].
func (rs *ruleSet) indexPseudo(r *rule) {
	for i, c := range r.sel.items {
		if c.never || c.pkey == "" {
			// A selector of ::slotted() or ::part() alone selects the elements
			// themselves, across a shadow boundary; the cascade matches it with
			// the element rules. One that goes on to a pseudo-element
			// (::slotted(b)::before) styles that pseudo-element of those elements.
			continue
		}
		if c.slotted != nil || c.part != nil {
			rs.crossPseudo = true
		}
		if rs.pseudo == nil {
			rs.pseudo = map[string][]entry{}
		}
		name := c.pkey
		rs.pseudo[name] = append(rs.pseudo[name], entry{r, int32(i), c.spec})
	}
}

// collectPseudoNames gathers the names of the pseudo-elements the rules of all
// sheets end in (always a non-nil map).
func (e *engine) collectPseudoNames() map[string]struct{} {
	m := map[string]struct{}{}
	for _, rs := range e.sets {
		for name := range rs.pseudo {
			m[name] = struct{}{}
		}
	}
	return m
}

// noRuleStyles reports that no rule can style the generated box of kind, so
// the answer is none without looking at the element. It holds for kinds that
// have a style only from rules: not ::marker (a list item has one anyway),
// highlights, chained or multi-column parts, which take other paths.
func (e *engine) noRuleStyles(kind string) bool {
	if e.pseudoNames == nil || kind == "marker" || strings.Contains(kind, "::") || isHighlight(kind) {
		return false
	}
	switch kind {
	case "slider-thumb", "slider-track", "slider-fill", "column":
		return false // also go by vendor names in selectors
	}
	_, ok := e.pseudoNames[kind]
	return !ok
}

// namesScrollButton reports whether a rule outside the user agent sheet has a
// selector ending in a ::scroll-button() pseudo-element. The user agent sheet
// styles every button, but a button has a style only when some other sheet
// styles it too (Overflow 5, section 3.2), so without such a rule the answer
// for every element and direction is none.
func (e *engine) namesScrollButton() bool {
	for _, rs := range e.sets {
		if rs.origin == OriginUserAgent {
			continue
		}
		for name := range rs.pseudo {
			if strings.HasPrefix(name, "scroll-button(") {
				return true
			}
		}
	}
	return false
}

// pseudoNames lists the names a pseudo-element kind goes by in selectors:
// the standard name and the vendor names pages use.
func pseudoNames(kind string) []string { return pseudoNamesFor(Node{}, kind) }

// pseudoNamesFor is pseudoNames for the pseudo-element of element n: a meter's
// parts also go by the names of the browsers, and its fill by the one of the
// region its value is in.
func pseudoNamesFor(n Node, kind string) []string {
	if n.doc != nil && n.Is("meter") {
		switch kind {
		case "slider-track":
			return []string{kind, "-webkit-meter-bar"}
		case "slider-fill":
			region := [...]string{"-webkit-meter-optimum-value", "-webkit-meter-suboptimum-value", "-webkit-meter-even-less-good-value"}
			return []string{kind, "-moz-meter-bar", region[meterRegionOfAttrs(func(name string) (string, bool) { return n.Get(name) })]}
		}
	}
	switch kind {
	case "slider-thumb":
		return []string{"slider-thumb", "-webkit-slider-thumb", "-moz-range-thumb"}
	case "slider-track":
		return []string{"slider-track", "-webkit-slider-runnable-track", "-moz-range-track"}
	case "slider-fill":
		return []string{"slider-fill", "-moz-range-progress"}
	}
	return []string{kind}
}

// pseudoExists says whether the element can have the pseudo-element at all,
// whatever the rules say: a placeholder needs a placeholder to show, the parts
// of a slider a range input.
func pseudoExists(n Node, kind string) bool {
	switch kind {
	case "placeholder":
		if !n.Is("input") && !n.Is("textarea") {
			return false
		}
		v, _ := n.Get("placeholder")
		return v != ""
	case "slider-track", "slider-fill":
		// A meter has a track and a fill as a range input does (CSS Forms 1).
		if n.Is("meter") {
			return true
		}
		fallthrough
	case "slider-thumb":
		if !n.Is("input") {
			return false
		}
		t, _ := n.Get("type")
		return asciiLowerString(strings.TrimSpace(t)) == "range"
	}
	return true
}

// highlightProps are the properties a highlight pseudo-element such as
// ::selection accepts (CSS Pseudo-Elements 4, section 3.2, "Styling
// highlights"), and custom properties.
var highlightProps = map[string]bool{
	"color": true, "background-color": true, "text-decoration": true, "text-decoration-line": true,
	"text-decoration-style": true, "text-decoration-color": true, "text-decoration-thickness": true,
	"text-decoration-skip-ink": true, "text-underline-offset": true, "text-underline-position": true,
	"text-shadow": true, "text-emphasis-color": true, "-webkit-text-fill-color": true,
	"-webkit-text-stroke": true, "-webkit-text-stroke-color": true, "-webkit-text-stroke-width": true,
	"fill": true, "stroke": true, "stroke-width": true, "caret-color": true, "paint-order": true,
}

// columnProps are the properties ::column accepts (CSS Multi-column 2,
// section 4.8, "Styling Columns"), and custom properties; the column boxes
// are anonymous, so only what concerns scrolling to a column applies.
var columnProps = map[string]bool{
	"scroll-margin": true, "scroll-margin-top": true, "scroll-margin-right": true,
	"scroll-margin-bottom": true, "scroll-margin-left": true, "scroll-margin-block": true,
	"scroll-margin-block-start": true, "scroll-margin-block-end": true, "scroll-margin-inline": true,
	"scroll-margin-inline-start": true, "scroll-margin-inline-end": true,
	"scroll-snap-align": true, "scroll-snap-stop": true,
}

// pseudoAllowed is the set of properties a pseudo-element of the kind takes,
// or nil when it takes all of them.
func pseudoAllowed(kind string) map[string]bool {
	if kind == "column" {
		return columnProps
	}
	return nil
}

// pseudoDecls collects the declarations of the rules whose selector ends in
// one of the pseudo-element names and matches n, in ascending precedence.
func (s *Styles) pseudoDecls(n Node, names []string, allow map[string]bool) []*style.Declaration {
	var es []sentry
	nr, host := s.shadowPlace(n.id)
	for _, rs := range s.eng.sets {
		applies := s.setApplies(rs, nr, host)
		if !applies && !rs.crossPseudo {
			continue
		}
		for _, name := range names {
			list := rs.pseudo[name]
			if len(list) == 0 {
				continue
			}
			base := len(es)
			for _, e := range list {
				if e.r.starting && !s.startMode {
					continue
				}
				if ps := e.r.sel.items[e.item].pseudo; ps != nil && !s.vtMatches(ps) {
					continue
				}
				if ps := e.r.sel.items[e.item].pseudo; ps != nil && !s.vtMatches(ps) {
					continue
				}
				var ok bool
				prox := int32(noScope)
				if c := e.r.sel.items[e.item]; c.slotted != nil {
					ok = s.slottedMatch(rs, &e, c, n, nr)
				} else if c.part != nil {
					ok = nr >= 0 && s.partMatch(rs, &e, c, n, nr)
				} else if applies {
					ok, prox = s.itemMatches(&e, n)
				}
				if !ok {
					continue
				}
				// A rule whose selector list matches through several items counts once,
				// with the strongest specificity.
				dup := false
				for j := base; j < len(es); j++ {
					if es[j].k.order == e.r.order && es[j].k.group == groupOf(rs.origin, false) {
						dup = true
						break
					}
				}
				if dup {
					continue
				}
				for _, d := range e.r.decls {
					if allow != nil && d.Custom == "" && !allow[d.Prop.Name()] {
						// A shorthand the pseudo-element does not take still sets
						// the longhands it does (background gives background-color).
						if d = d.Restrict(func(n string) bool { return allow[n] }); d == nil {
							continue
						}
					}
					es = append(es, sentry{d, skey{d.Group, d.Layer, false, e.spec, prox, e.r.order, s.eng.ctxRank(rs.tree, d.Important)}})
				}
			}
		}
	}
	if len(es) == 0 {
		return nil
	}
	slices.SortStableFunc(es, func(a, b sentry) int { return cmpKey(&a.k, &b.k) })
	decls := make([]*style.Declaration, len(es))
	for i := range es {
		decls[i] = es[i].d
	}
	return decls
}

// viewTransitionLevels are the view transition pseudo-elements from the
// root of their tree down (View Transitions 1 section 3.2).
var viewTransitionLevels = []string{"view-transition", "view-transition-group", "view-transition-image-pair", "view-transition-old"}

// parseViewTransitionKind reads a PseudoStyle kind that names a view
// transition pseudo-element: "view-transition", or one of
// "view-transition-group(name)", "view-transition-image-pair(name)",
// "view-transition-old(name)" and "view-transition-new(name)", where name is
// the view transition name optionally followed by .class for every class in
// the captured element's view-transition-class ("hero.card.wide").
func parseViewTransitionKind(kind string) (base, name string, classes []string, ok bool) {
	base = kind
	arg := ""
	if i := strings.IndexByte(kind, '('); i >= 0 {
		if !strings.HasSuffix(kind, ")") {
			return "", "", nil, false
		}
		base, arg = kind[:i], strings.TrimSpace(kind[i+1:len(kind)-1])
	}
	base = asciiLowerString(strings.TrimSpace(base))
	switch base {
	case "view-transition":
		return base, "", nil, arg == ""
	case "view-transition-group", "view-transition-image-pair", "view-transition-old", "view-transition-new":
	default:
		return "", "", nil, false
	}
	parts := strings.Split(arg, ".")
	if parts[0] == "" || parts[0] == "*" {
		return "", "", nil, false
	}
	for _, c := range parts[1:] {
		if c == "" {
			return "", "", nil, false
		}
	}
	return base, parts[0], parts[1:], true
}

// vtMatches reports whether a selector's view transition pseudo-element
// matches the one being styled: its name is * or the name, and every class
// it lists is among the classes. Other pseudo-elements always match. The
// caller holds s.mu.
func (s *Styles) vtMatches(ps *selector.Simple) bool {
	switch ps.Element {
	case selector.ElementViewTransitionGroup, selector.ElementViewTransitionImagePair,
		selector.ElementViewTransitionOld, selector.ElementViewTransitionNew:
	default:
		return true
	}
	if len(ps.Args) == 0 {
		return false
	}
	if a := ps.Args[0].Value; a != "*" && a != s.vtName {
		return false
	}
	for _, c := range ps.Args[1:] {
		if !slices.Contains(s.vtClasses, c.Value) {
			return false
		}
	}
	return true
}

// viewTransitionStyle computes a view transition pseudo-element of the root
// element. Each inherits from the one above it in the tree, from the root
// element down: ::view-transition, ::view-transition-group(), the image pair,
// then old or new.
func (s *Styles) viewTransitionStyle(n Node, base, name string, classes []string) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	if p := s.doc.nodes[n.id].parent; p < 0 || s.doc.nodes[p].kind != DocumentNode {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.vtName, s.vtClasses = name, classes
	defer func() { s.vtName, s.vtClasses = "", nil }()
	levels := viewTransitionLevels
	if base == "view-transition-new" {
		levels = append(slices.Clone(levels[:3]), base)
	}
	cur := s.get(n.id)
	for _, lv := range levels {
		cur = s.computeFor(n.id, cur, s.pseudoDecls(n, []string{lv}, nil), true)
		if lv == base {
			break
		}
	}
	return &ComputedStyle{cur}
}

// normalKind strips the colons of a pseudo-element kind and folds its case,
// except for the name inside ::highlight(), which is a case-sensitive
// identifier (CSS Pseudo-Elements 4, section 3.1).
func normalKind(kind string) string {
	k := strings.TrimSpace(strings.TrimLeft(kind, ":"))
	if len(k) > len("highlight()") && asciiLowerString(k[:len("highlight(")]) == "highlight(" && k[len(k)-1] == ')' {
		if inner := k[len("highlight(") : len(k)-1]; strings.TrimSpace(inner) != inner {
			return "highlight(" + strings.TrimSpace(inner) + ")"
		}
		return k
	}
	return asciiLowerString(k)
}

// PseudoStyle returns the computed style of a pseudo-element of an element,
// or nil when the element has none. kind is the pseudo-element's name without
// colons: "before", "after", "marker", "selection", "placeholder",
// "slider-thumb", "slider-track" or "slider-fill" (the vendor names of the
// slider parts in selectors, such as ::-webkit-slider-thumb, count too), or
// "before::marker" or "after::marker" for the marker of a ::before or ::after
// (CSS Pseudo-Elements 4, section 4.1; it inherits from that pseudo-element),
// or "scroll-button(direction)" for one of the ::scroll-button() pseudo-elements
// (up, down, left, right, block-start, block-end, inline-start, inline-end,
// prev or next; see the rules below). Only
// rules whose selector ends in exactly that pseudo-element apply, and the
// pseudo-element inherits from its element. A pseudo-element that generates
// no box (its content is none or normal) still has a style here; the caller
// reads the content property.
//
// ::slotted(compound)::before and ::part(name)::after rules style the
// pseudo-element of the slotted or exported element they select, in the
// stylesheet of the tree they are written in.
//
// A ::before or ::after has a style only when a rule styles it. A ::marker
// also has one on a list item (an li element or display: list-item) that no rule styles, and
// a ::placeholder only on an input or textarea with a non-empty placeholder
// attribute, the slider parts only on an input of type range. A highlight
// pseudo-element ("selection", "target-text", "spelling-error", "grammar-error"
// the custom "highlight(name)" of the CSS Custom Highlight API, whose name is case-sensitive,
// and the find-in-page "search-text", whose current match is
// "search-text:current", as :current after ::search-text selects it) takes only the properties highlights accept, and inherits from the
// ::selection of its parent element, so it has a style when any ancestor
// does. The user agent sheet gives ::search-text and ::search-text:current
// the colors browsers paint find matches with, so they have a style on every
// element.
//
// ::column (Multi-column 2, section 4.8) has a style on a multi-column
// container: all of its column boxes share it, and only scroll-margin,
// scroll-snap-align, scroll-snap-stop and custom properties apply; other
// declarations are ignored. It is nil on an element that is not a multicol
// container.
//
// ::scroll-button(dir) takes the rules written for dir, for '*', and for the
// same direction in the other vocabulary (physical or flow-relative, by the
// element's writing mode and direction); prev and next match only rules
// written with that keyword, since which axis they mean depends on layout.
//
// The view transition pseudo-elements (CSS View Transitions 1 and 2) are named
// "view-transition", "view-transition-group(name)",
// "view-transition-image-pair(name)", "view-transition-old(name)" and
// "view-transition-new(name)", where name is the view transition name, followed
// by .class for each class of the captured element's view-transition-class
// ("view-transition-group(hero.card.wide)"). They belong to the root element
// and are nil for any other. A rule applies when its pseudo-element selector
// is of that kind and its argument is * or the name, with each class it lists
// among the classes. Unlike ::before, they have a style whether or not a rule
// styles them, since the renderer that captured the transition decides they
// exist; each inherits from the pseudo-element above it (the group from
// ::view-transition, the pair from the group, old and new from the pair) and
// ::view-transition from the root element.
func (s *Styles) PseudoStyle(n Node, kind string) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	if base, name, classes, ok := parseViewTransitionKind(strings.TrimSpace(strings.TrimLeft(kind, ":"))); ok {
		return s.viewTransitionStyle(n, base, name, classes)
	} else if strings.HasPrefix(asciiLowerString(strings.TrimLeft(kind, ":")), "view-transition") {
		return nil // a view transition pseudo-element needs its name
	}
	kind = normalKind(kind)
	if strings.HasPrefix(kind, "scroll-button(") && strings.HasSuffix(kind, ")") {
		if !s.eng.buttonRules {
			return nil
		}
		return s.scrollButtonStyle(n, strings.TrimSpace(kind[len("scroll-button("):len(kind)-1]))
	}
	if s.eng.noRuleStyles(kind) {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pseudoLocked(n, kind)
}

// StartingPseudoStyle returns the starting style of a pseudo-element: the style
// [Styles.PseudoStyle] gives it, with the rules inside @starting-style
// applied in addition (CSS Transitions 2, section 3.3), for a renderer that
// starts a transition on a ::before, ::after or ::marker that was not
// rendered at the previous style change. kind is as for PseudoStyle, and the
// result is nil in the same cases. The pseudo-element inherits from its
// element's computed style, not the element's starting style, and a
// pseudo-element no @starting-style rule matches has the style PseudoStyle
// gives. Highlight pseudo-elements, which never transition, and the view
// transition and scroll button pseudo-elements have no starting style here:
// the result is nil.
func (s *Styles) StartingPseudoStyle(n Node, kind string) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	kind = normalKind(kind)
	if isHighlight(kind) || strings.HasPrefix(kind, "view-transition") || strings.HasPrefix(kind, "scroll-button(") {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.get(n.id) // computed and cached before the starting rules apply
	s.startMode = true
	defer func() { s.startMode = false }()
	return s.pseudoLocked(n, kind)
}

// pseudoLocked is PseudoStyle for the kinds that have no entry point of their
// own. The caller holds s.mu.
func (s *Styles) pseudoLocked(n Node, kind string) *ComputedStyle {
	if !pseudoExists(n, kind) {
		return nil
	}
	if isHighlight(kind) {
		if st := s.highlight(n.id, kind); st != nil {
			return &ComputedStyle{st}
		}
		return nil
	}
	if (kind == "column" || strings.HasPrefix(kind, "column::")) && !s.isMulticol(n.id) {
		return nil
	}
	if i := strings.LastIndex(kind, "::"); i > 0 {
		// A chained pseudo-element (::before::marker) inherits from the
		// pseudo-element it hangs on, or from the element when no rule styles
		// that one (Pseudo-Elements 4, section 4.1).
		decls := s.pseudoDecls(n, []string{kind}, nil)
		if len(decls) == 0 {
			return nil
		}
		parent := s.get(n.id)
		if pd := s.pseudoDecls(n, pseudoNamesFor(n, kind[:i]), nil); len(pd) > 0 {
			parent = s.computeFor(n.id, parent, pd, true)
		}
		return &ComputedStyle{s.computeFor(n.id, parent, decls, true)}
	}
	decls := s.pseudoDecls(n, pseudoNamesFor(n, kind), pseudoAllowed(kind))
	if len(decls) == 0 {
		if kind != "marker" || !n.Is("li") && s.get(n.id).Get("display") != "list-item" {
			return nil
		}
	}
	return &ComputedStyle{s.computeFor(n.id, s.get(n.id), decls, true)}
}

// isMulticol reports whether the element is a multi-column container: any of
// column-width, column-count and column-height is not auto (Multicol 2,
// section 3). The caller holds s.mu.
func (s *Styles) isMulticol(id int32) bool {
	cs := s.get(id)
	for _, p := range []string{"column-width", "column-count", "column-height"} {
		if v := cs.Get(p); v != "auto" && v != "" {
			return true
		}
	}
	return false
}

// isHighlight reports whether kind is a highlight pseudo-element that takes
// the properties of CSS Pseudo-Elements 4, section 3.2 and inherits from the
// same pseudo-element of the parent.
func isHighlight(kind string) bool {
	if strings.HasPrefix(kind, "highlight(") && strings.HasSuffix(kind, ")") {
		return true
	}
	switch kind {
	case "selection", "target-text", "spelling-error", "grammar-error", "search-text", "search-text:current":
		return true
	}
	return false
}

// highlight computes the style of a highlight pseudo-element: it inherits from
// the same pseudo-element of the parent element, or from the parent element
// when none has one. It is nil when neither the element nor any ancestor has a
// rule for it. The caller holds s.mu.
func (s *Styles) highlight(id int32, kind string) *style.Style {
	d := s.doc
	if s.hl == nil {
		s.hl = map[string]*highlightStyles{}
	}
	hl := s.hl[kind]
	if hl == nil {
		hl = &highlightStyles{styles: map[int32]*style.Style{}}
		s.hl[kind] = hl
	}
	if hl.absent(id) {
		return nil
	}
	if st, ok := hl.styles[id]; ok {
		return st
	}
	// ::search-text:current is the highlight of the match the user is on: the
	// rules of ::search-text apply, and :current matches while it is computed.
	base := strings.TrimSuffix(kind, ":current")
	names := []string{base}
	s.searchCur = base != kind
	defer func() { s.searchCur = false }()
	var chain []int32
	for x := id; x >= 0 && d.nodes[x].kind == ElementNode; x = s.flatParent(x) {
		if hl.known(x) {
			break
		}
		chain = append(chain, x)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		x := chain[i]
		var parentHL *style.Style
		var parent *style.Style
		if p := s.flatParent(x); p >= 0 && d.nodes[p].kind == ElementNode {
			parentHL = hl.styles[p]
			parent = s.get(p)
		}
		decls := s.pseudoDecls(d.h(x), names, highlightProps)
		switch {
		case len(decls) == 0 && parentHL == nil:
			hl.setAbsent(x)
		default:
			if parentHL != nil {
				parent = parentHL
			}
			hl.styles[x] = s.computeFor(x, parent, decls, true)
		}
	}
	return hl.styles[id]
}

// highlightStyles holds the styles of one highlight pseudo-element by element.
// An element known to have no style is one bit; only styles that exist are
// kept as entries, so asking about every element costs a few bytes each
// however few have a rule.
type highlightStyles struct {
	styles map[int32]*style.Style
	none   []uint64
}

func (h *highlightStyles) absent(id int32) bool {
	w := int(id) >> 6
	return w < len(h.none) && h.none[w]&(1<<(uint(id)&63)) != 0
}

func (h *highlightStyles) known(id int32) bool {
	_, ok := h.styles[id]
	return ok || h.absent(id)
}

func (h *highlightStyles) setAbsent(id int32) {
	w := int(id) >> 6
	for len(h.none) <= w {
		h.none = append(h.none, 0)
	}
	h.none[w] |= 1 << (uint(id) & 63)
}

// scrollButtonStyle computes ::scroll-button(dir) of n (CSS Overflow 5,
// "Scroll Buttons"). The rules that apply are those written for the
// direction itself, for the same direction in the other vocabulary (a
// physical one for a flow-relative one under n's writing mode and direction,
// and the reverse), and for '*'. prev and next depend on how far each axis
// scrolls, which only layout knows; they match only rules written with that
// very keyword, so a renderer that has resolved them asks for the direction
// they chose and for prev or next separately. Like ::before, it has a style
// only when a rule styles it.
func (s *Styles) scrollButtonStyle(n Node, dir string) *ComputedStyle {
	if !selector.IsScrollButtonDirection(dir) {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	names := []string{"scroll-button(*)", "scroll-button(" + dir + ")"}
	if alt := s.scrollButtonAlias(n.id, dir); alt != "" {
		names = append(names, "scroll-button("+alt+")")
	}
	s.buttonOff = s.buttonDisabled(n, dir)
	defer func() { s.buttonOff = false }()
	decls := s.pseudoDecls(n, names, nil)
	// The user agent sheet gives every button the defaults of a button, but
	// like ::before it exists only when a style sheet of the page or the user
	// styles it.
	styled := false
	for _, d := range decls {
		if d.Group != groupUANormal && d.Group != groupUAImportant {
			styled = true
			break
		}
	}
	if !styled {
		return nil
	}
	return &ComputedStyle{s.computeFor(n.id, s.get(n.id), decls, true)}
}

// buttonDisabled reports whether the caller listed the scroll button of n in
// direction dir (or the same direction in the other vocabulary) as unable to
// scroll. The caller holds s.mu.
func (s *Styles) buttonDisabled(n Node, dir string) bool {
	for _, b := range s.ctx.lists().DisabledScrollButtons {
		if b.Element != n {
			continue
		}
		d := asciiLowerString(strings.TrimSpace(b.Direction))
		if d == "*" || d == dir || (d != "" && d == s.scrollButtonAlias(n.id, dir)) {
			return true
		}
	}
	return false
}

// scrollButtonAlias names direction dir in the other vocabulary for element
// id: the physical direction of a flow-relative one and the other way round.
// It is empty for prev and next, and for a direction that no flow-relative
// one maps to.
func (s *Styles) scrollButtonAlias(id int32, dir string) string {
	st := s.get(id)
	wm, rtl := st.Get("writing-mode"), st.Get("direction") == "rtl"
	// Physical sides in order block-start, block-end, inline-start, inline-end.
	var phys [4]string
	switch {
	case strings.HasPrefix(wm, "vertical-rl") || wm == "sideways-rl":
		phys = [4]string{"right", "left", "up", "down"}
		if rtl {
			phys[2], phys[3] = "down", "up"
		}
	case strings.HasPrefix(wm, "vertical-lr") || wm == "sideways-lr":
		phys = [4]string{"left", "right", "up", "down"}
		if wm == "sideways-lr" {
			phys[2], phys[3] = "down", "up"
		}
		if rtl {
			phys[2], phys[3] = phys[3], phys[2]
		}
	default:
		phys = [4]string{"up", "down", "left", "right"}
		if rtl {
			phys[2], phys[3] = "right", "left"
		}
	}
	logical := [4]string{"block-start", "block-end", "inline-start", "inline-end"}
	for i := range logical {
		switch dir {
		case logical[i]:
			return phys[i]
		case phys[i]:
			return logical[i]
		}
	}
	return ""
}
