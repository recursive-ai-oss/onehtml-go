package onehtml

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml/internal/atom"
	"recursiveai.org/go/onehtml/internal/selector"
)

// pseudo matches a pseudo-class against element id. Pseudo-classes that
// depend on state a static document cannot have (playback, fullscreen,
// user history) never match.
func (m *matcher) pseudo(s *cSimple, id int32) bool {
	d := m.d
	r := &d.nodes[id]
	switch s.Class {
	case selector.PseudoIs, selector.PseudoWhere:
		return m.list(s.sub, id)
	case selector.PseudoNot:
		return !m.list(s.sub, id)
	case selector.PseudoHas:
		return m.has(s, id)
	case selector.PseudoHost, selector.PseudoHostContext:
		return m.hostPseudo(s, id)
	case selector.PseudoHasSlotted:
		return m.hasSlotted(s, id)

	case selector.PseudoAnyLink:
		// HTML, "Pseudo-classes": a and area elements that have an href.
		return m.isLink(id)
	case selector.PseudoLink:
		// A link is :link or :visited, never both (HTML Standard, "Pseudo-classes").
		return m.isLink(id) && !m.interaction(id, StateVisited)
	case selector.PseudoVisited:
		// Whether a link was visited is history, which a document does not hold:
		// the caller says, and the style of a visited link is asked for apart.
		return m.isLink(id) && m.interaction(id, StateVisited)
	case selector.PseudoTargetCurrent:
		// The active scroll target of a group (CSS Overflow 5 section 3.3).
		return m.interaction(id, StateTargetCurrent)
	case selector.PseudoTargetBefore, selector.PseudoTargetAfter:
		// They need the scroll marker group's layout order, and match nothing.
		return false
	case selector.PseudoAutofill:
		// HTML Standard, "Pseudo-classes": a control the browser filled in; the
		// host knows which.
		if r.ns != HTML {
			return false
		}
		switch d.atomString(r.name) {
		case "input", "textarea", "select":
			return m.interaction(id, StateAutofill)
		}
		return false
	case selector.PseudoCurrent:
		// After ::search-text, the match the user is on; the caller asks for the
		// style of that highlight. Elsewhere the time-dimensional :current needs
		// a playing timeline, which a document has not.
		return s.afterElement && s.Sub == nil && m.interaction(id, StateSearchCurrent)
	case selector.PseudoOptimum, selector.PseudoSuboptimum, selector.PseudoEvenLessGood:
		reg, ok := m.meterRegion(id)
		return ok && reg == meterRegionOf(s.Class)
	case selector.PseudoBorderAttr:
		// HTML, "Rendering", tables: a border attribute whose value is not
		// equivalent to zero. A value that does not parse as a number counts
		// as a border of 1.
		v, ok := m.attrStr(r, "border")
		if !ok {
			return false
		}
		digits, ok := nonNegativeInteger(v)
		return !ok || digits != "0"
	case selector.PseudoZeroSize:
		v, ok := m.attrStr(r, "size")
		if !ok {
			return false
		}
		digits, ok := nonNegativeInteger(v)
		return ok && digits == "0"
	case selector.PseudoListBox:
		// HTML, "Rendering", the select element: a select with multiple, or
		// whose display size (a size attribute that parses to a positive
		// integer, otherwise 1) is above 1, renders as a list box.
		if r.ns != HTML || d.atomString(r.name) != "select" {
			return false
		}
		if m.hasAttr(r, "multiple") {
			return true
		}
		v, ok := m.attrStr(r, "size")
		if !ok {
			return false
		}
		digits, ok := nonNegativeInteger(v)
		return ok && digits != "0" && digits != "1"
	case selector.PseudoTarget:
		return id == m.targetEl()
	case selector.PseudoTargetWithin:
		t := m.targetEl()
		for ; t >= 0; t = d.nodes[t].parent {
			if t == id {
				return true
			}
		}
		return false
	case selector.PseudoScope:
		return id == m.scope
	case selector.PseudoActiveViewTransition, selector.PseudoActiveViewTransitionType:
		// View Transitions 2 section 4.3: the root element of a document with
		// an active transition, for the second one when it has one of the types.
		if !m.cfg.vtActive || r.parent < 0 || d.nodes[r.parent].kind != DocumentNode {
			return false
		}
		if s.Class == selector.PseudoActiveViewTransition {
			return true
		}
		for _, a := range s.Args {
			if slices.Contains(m.cfg.vtTypes, a.Value) {
				return true
			}
		}
		return false

	case selector.PseudoHover:
		return m.interaction(id, StateHover)
	case selector.PseudoActive:
		return m.interaction(id, StateActive)
	case selector.PseudoFocus:
		return m.interaction(id, StateFocus)
	case selector.PseudoFocusVisible:
		return m.interaction(id, StateFocusVisible)
	case selector.PseudoFocusWithin:
		return m.interaction(id, StateFocusWithin)

	case selector.PseudoPopoverOpen:
		// HTML Standard 6.12.3: a popover in the showing state. A dialog
		// shown as a popover has the attribute too.
		return r.ns == HTML && m.hasAttr(r, "popover") && m.interaction(id, StatePopoverOpen)
	case selector.PseudoModal:
		// HTML Standard 4.16.3: an element in the top layer with its modal
		// flag set.
		return m.interaction(id, StateModal)

	case selector.PseudoRoot:
		p := r.parent
		return p >= 0 && d.nodes[p].kind == DocumentNode
	case selector.PseudoEmpty:
		for c := r.first; c >= 0; c = d.nodes[c].next {
			switch d.nodes[c].kind {
			case ElementNode:
				return false
			case TextNode:
				if d.nodes[c].data.n > 0 {
					return false
				}
			}
		}
		return true

	case selector.PseudoFirstChild, selector.PseudoFirstOfType:
		return m.position(id, s.ntype, false, nil) == 1
	case selector.PseudoLastChild, selector.PseudoLastOfType:
		return m.position(id, s.ntype, true, nil) == 1
	case selector.PseudoOnlyChild, selector.PseudoOnlyOfType:
		return m.position(id, s.ntype, false, nil) == 1 && m.position(id, s.ntype, true, nil) == 1
	case selector.PseudoNthChild, selector.PseudoNthOfType:
		if s.sub != nil && !m.list(s.sub, id) {
			return false
		}
		return nthMatches(s.A, s.B, m.position(id, s.ntype, false, s.sub))
	case selector.PseudoNthLastChild, selector.PseudoNthLastOfType:
		if s.sub != nil && !m.list(s.sub, id) {
			return false
		}
		return nthMatches(s.A, s.B, m.position(id, s.ntype, true, s.sub))

	case selector.PseudoDefined:
		return !(r.ns == HTML && validCustomElementName(d.atomString(r.name)))
	case selector.PseudoLang:
		return m.langMatches(s, id)
	case selector.PseudoDir:
		return len(s.Args) == 1 && m.direction(id) == s.Args[0].Value
	case selector.PseudoHeading:
		if r.ns != HTML {
			return false
		}
		n := d.atomString(r.name)
		if len(n) != 2 || n[0] != 'h' || n[1] < '1' || n[1] > '6' {
			return false
		}
		if len(s.Args) == 0 {
			return true
		}
		for _, a := range s.Args {
			if a.Int == int(n[1]-'0') {
				return true
			}
		}
		return false
	case selector.PseudoOpen, selector.PseudoClosed:
		if r.ns != HTML {
			return false
		}
		switch d.atomString(r.name) {
		case "details", "dialog":
			// The open attribute says it is open, and so does the host: a
			// listed element is open whatever its markup says.
			return (m.hasAttr(r, "open") || m.interaction(id, StateOpen)) == (s.Class == selector.PseudoOpen)
		case "select":
			return m.interaction(id, StateOpen) == (s.Class == selector.PseudoOpen)
		case "input":
			// Only the types with a picker have an open state (HTML 4.16.3).
			switch m.inputType(id) {
			case "date", "time", "datetime-local", "month", "week", "color":
				return m.interaction(id, StateOpen) == (s.Class == selector.PseudoOpen)
			}
		}
		return false
	case selector.PseudoPlaying, selector.PseudoPaused, selector.PseudoSeeking, selector.PseudoBuffering,
		selector.PseudoStalled, selector.PseudoMuted, selector.PseudoVolumeLocked:
		// Selectors 4 section 11.3: states of an element that represents a media
		// resource; the host knows them.
		if r.ns != HTML {
			return false
		}
		if n := d.atomString(r.name); n != "audio" && n != "video" {
			return false
		}
		return m.interaction(id, mediaStateOf(s.Class))

	case selector.PseudoEnabled, selector.PseudoDisabled:
		if s.afterElement {
			// After ::scroll-button() the state is the button's own, which the
			// caller says (CSS Overflow 5 section 3.4).
			return m.interaction(id, StateScrollButtonDisabled) == (s.Class == selector.PseudoDisabled)
		}
		if r.ns != HTML {
			return false
		}
		switch d.atomString(r.name) {
		case "button", "input", "select", "textarea", "fieldset", "optgroup", "option":
			return m.disabled(id) == (s.Class == selector.PseudoDisabled)
		}
		return false
	case selector.PseudoChecked:
		return r.ns == HTML && m.checked(id)
	case selector.PseudoDefault:
		return r.ns == HTML && m.isDefault(id)
	case selector.PseudoIndeterminate:
		return r.ns == HTML && m.indeterminate(id)
	case selector.PseudoRequired, selector.PseudoOptional:
		if r.ns != HTML || !m.requirable(id) {
			return false
		}
		return m.hasAttr(r, "required") == (s.Class == selector.PseudoRequired)
	case selector.PseudoReadWrite:
		return r.ns == HTML && m.readWrite(id)
	case selector.PseudoReadOnly:
		return r.ns == HTML && !m.readWrite(id)
	case selector.PseudoPlaceholderShown:
		return r.ns == HTML && m.placeholderShown(id)
	case selector.PseudoValid, selector.PseudoInvalid:
		v, ok := m.validity(id)
		return ok && v == (s.Class == selector.PseudoValid)
	case selector.PseudoUserValid, selector.PseudoUserInvalid:
		// The user's interaction is not in the markup: the caller says.
		kind := FormUserValid
		if s.Class == selector.PseudoUserInvalid {
			kind = FormUserInvalid
		}
		v, _ := m.override(id, kind)
		if !v {
			return false
		}
		valid, ok := m.validity(id)
		return ok && valid == (s.Class == selector.PseudoUserValid)
	case selector.PseudoInRange, selector.PseudoOutOfRange:
		v, ok := m.rangeState(id)
		return ok && v == (s.Class == selector.PseudoInRange)
	}
	// :visited, :local-link, :current, :past, :future, media and fullscreen
	// states and the rest need state a parsed document lacks.
	return false
}

// mediaStateOf is the interaction state a media pseudo-class asks about.
func mediaStateOf(c selector.PseudoClass) InteractionState {
	switch c {
	case selector.PseudoPlaying:
		return StatePlaying
	case selector.PseudoPaused:
		return StatePaused
	case selector.PseudoSeeking:
		return StateSeeking
	case selector.PseudoBuffering:
		return StateBuffering
	case selector.PseudoStalled:
		return StateStalled
	case selector.PseudoMuted:
		return StateMuted
	}
	return StateVolumeLocked
}

func (m *matcher) interaction(id int32, st InteractionState) bool {
	return m.cfg.state != nil && m.cfg.state(m.d.h(id), st)
}

func (m *matcher) hasAttr(r *node, name string) bool {
	_, ok := m.attrStr(r, name)
	return ok
}

// attrStr returns the value of the no-namespace attribute with the given
// lower-case name. HTML parsing has already folded HTML attribute names.
func (m *matcher) attrStr(r *node, name string) (string, bool) {
	d := m.d
	for i := int32(0); i < int32(r.nattr); i++ {
		at := &d.attrs[r.attr+i]
		if at.ns == NoNamespace && d.atomString(at.name) == name {
			return d.str(at.value), true
		}
	}
	return "", false
}

// --- position ---

func nthMatches(a, b, pos int) bool {
	if a == 0 {
		return pos == b
	}
	diff := int64(pos) - int64(b)
	if diff%int64(a) != 0 {
		return false
	}
	return diff/int64(a) >= 0
}

type typeKey struct {
	name atom.Atom
	ns   Namespace
}

// posCache holds sibling positions for whole parents, filled when a matcher
// finds that walking siblings per element is costing it too much. Positions
// are 1-based; zero means not yet filled.
type posCache struct {
	fwd, bwd, tfwd, tbwd []int32
}

func (m *matcher) position(id int32, ofType, fromEnd bool, of *cList) int {
	d := m.d
	nodes := d.nodes
	if of == nil && m.slow && nodes[id].parent >= 0 {
		pc := m.pos
		if pc == nil {
			n := len(nodes)
			pc = &posCache{make([]int32, n), make([]int32, n), make([]int32, n), make([]int32, n)}
			m.pos = pc
		}
		if pc.fwd[id] == 0 {
			m.fillPositions(nodes[id].parent)
		}
		switch {
		case ofType && fromEnd:
			return int(pc.tbwd[id])
		case ofType:
			return int(pc.tfwd[id])
		case fromEnd:
			return int(pc.bwd[id])
		}
		return int(pc.fwd[id])
	}
	if of != nil && m.slow && nodes[id].parent >= 0 {
		return m.positionOf(id, fromEnd, of)
	}
	n := 1
	r := &nodes[id]
	step := func(s int32) int32 {
		if fromEnd {
			return nodes[s].next
		}
		return nodes[s].prev
	}
	for s := step(id); s >= 0; s = step(s) {
		sn := &nodes[s]
		if sn.kind != ElementNode {
			continue
		}
		m.work++
		if ofType && (sn.name != r.name || sn.ns != r.ns) {
			continue
		}
		if of != nil && !m.list(of, s) {
			continue
		}
		n++
	}
	return n
}

// ofKey names the positions among the siblings that match a selector list.
// Lists of one selector that read the same share them.
type ofKey struct {
	sel             *cCompound
	list            *cList
	scope, treeRoot int32
	fromEnd         bool
}

// positionOf is position for :nth-child(An+B of S) in slow mode: all the
// children of the parent are numbered at once, so that asking it of each does
// not read the others again.
func (m *matcher) positionOf(id int32, fromEnd bool, of *cList) int {
	k := ofKey{list: of, scope: m.scope, treeRoot: m.treeRoot, fromEnd: fromEnd}
	if len(of.items) == 1 && !of.items[0].never {
		if c := of.items[0].comps; len(c) > 0 {
			k.sel, k.list = c[len(c)-1].canon, nil
		}
	}
	pos := m.ofPos[k]
	if n, ok := pos[id]; ok {
		return int(n)
	}
	if pos == nil || m.ofCount > maxMemo {
		if m.ofPos == nil || m.ofCount > maxMemo {
			m.ofPos, m.ofCount = map[ofKey]map[int32]int32{}, 0
		}
		pos = map[int32]int32{}
		m.ofPos[k] = pos
	}
	nodes := m.d.nodes
	parent := &nodes[nodes[id].parent]
	s := parent.first
	if fromEnd {
		s = parent.last
	}
	n := int32(1)
	for s >= 0 {
		if nodes[s].kind == ElementNode {
			m.work++
			pos[s] = n
			m.ofCount++
			if m.list(of, s) {
				n++
			}
		}
		if fromEnd {
			s = nodes[s].prev
		} else {
			s = nodes[s].next
		}
	}
	return int(pos[id])
}

// fillPositions numbers the element children of parent: from the start and
// the end, among all siblings and among siblings of the same type.
func (m *matcher) fillPositions(parent int32) {
	nodes := m.d.nodes
	pc := m.pos
	// Most parents have a handful of distinct element types, so the counts
	// live in a small array searched linearly; a parent with more spills into
	// a map.
	type count struct {
		k typeKey
		n int32
	}
	var small [16]count
	nsmall := 0
	var spill map[typeKey]int32
	counter := func(k typeKey) *int32 {
		for i := 0; i < nsmall; i++ {
			if small[i].k == k {
				return &small[i].n
			}
		}
		if nsmall < len(small) {
			small[nsmall] = count{k: k}
			nsmall++
			return &small[nsmall-1].n
		}
		return nil
	}
	n := int32(0)
	for c := nodes[parent].first; c >= 0; c = nodes[c].next {
		if nodes[c].kind != ElementNode {
			continue
		}
		n++
		k := typeKey{nodes[c].name, nodes[c].ns}
		pc.fwd[c] = n
		if p := counter(k); p != nil {
			*p++
			pc.tfwd[c] = *p
		} else {
			if spill == nil {
				spill = make(map[typeKey]int32)
			}
			spill[k]++
			pc.tfwd[c] = spill[k]
		}
	}
	for c := nodes[parent].first; c >= 0; c = nodes[c].next {
		if nodes[c].kind != ElementNode {
			continue
		}
		k := typeKey{nodes[c].name, nodes[c].ns}
		total := spill[k]
		if p := counter(k); p != nil {
			total = *p
		}
		pc.bwd[c] = n - pc.fwd[c] + 1
		pc.tbwd[c] = total - pc.tfwd[c] + 1
	}
}

// --- :target ---

func (m *matcher) targetEl() int32 {
	if m.targetOK {
		return m.target
	}
	m.targetOK = true
	m.target = -1
	if !m.cfg.hasFragment || m.cfg.fragment == "" {
		return -1
	}
	frag := m.cfg.fragment
	if t := m.findFragment(frag); t >= 0 {
		m.target = t
	} else if dec, ok := percentDecode(frag); ok && dec != frag {
		m.target = m.findFragment(dec)
	}
	return m.target
}

// findFragment is the HTML "find a potential indicated element": the first
// element with that id, else the first a element with that name.
func (m *matcher) findFragment(f string) int32 {
	d := m.d
	nameHit := int32(-1)
	for n := range d.Root().Descendants() {
		r := n.rec()
		if r.kind != ElementNode {
			continue
		}
		if v, ok := m.attrStr(r, "id"); ok && v == f {
			return n.id
		}
		if nameHit < 0 && r.ns == HTML && r.name == atom.A {
			if v, ok := m.attrStr(r, "name"); ok && v == f {
				nameHit = n.id
			}
		}
	}
	return nameHit
}

func percentDecode(s string) (string, bool) {
	if !strings.Contains(s, "%") {
		return s, false
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			b = append(b, unhex(s[i+1])<<4|unhex(s[i+2]))
			i += 2
			continue
		}
		b = append(b, s[i])
	}
	return string(b), true
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func unhex(c byte) byte {
	switch {
	case c <= '9':
		return c - '0'
	case c >= 'a':
		return c - 'a' + 10
	}
	return c - 'A' + 10
}

// validCustomElementName is the HTML "valid custom element name" production.
// Such an element is not :defined: no script upgrades it.
func validCustomElementName(n string) bool {
	if len(n) < 2 || n[0] < 'a' || n[0] > 'z' || !strings.Contains(n, "-") {
		return false
	}
	switch n {
	case "annotation-xml", "color-profile", "font-face", "font-face-src", "font-face-uri",
		"font-face-format", "font-face-name", "missing-glyph":
		return false
	}
	for _, c := range n {
		switch {
		case c == '-' || c == '.' || c == '_' || c == 0xB7 || '0' <= c && c <= '9' || 'a' <= c && c <= 'z':
		case 0xC0 <= c && c <= 0xD6, 0xD8 <= c && c <= 0xF6, 0xF8 <= c && c <= 0x37D,
			0x37F <= c && c <= 0x1FFF, 0x200C <= c && c <= 0x200D, 0x203F <= c && c <= 0x2040,
			0x2070 <= c && c <= 0x218F, 0x2C00 <= c && c <= 0x2FEF, 0x3001 <= c && c <= 0xD7FF,
			0xF900 <= c && c <= 0xFDCF, 0xFDF0 <= c && c <= 0xFFFD, 0x10000 <= c && c <= 0xEFFFF:
		default:
			return false
		}
	}
	return true
}

// isLink reports whether the element is a link: an a or area element with an
// href attribute (HTML Standard, "Pseudo-classes").
func (m *matcher) isLink(id int32) bool {
	r := &m.d.nodes[id]
	return r.ns == HTML && (r.name == atom.A || m.d.atomString(r.name) == "area") && m.hasAttr(r, "href")
}

// The regions of a meter (HTML Standard, "Rendering": the meter element).
const (
	meterOptimum = iota
	meterSuboptimum
	meterEvenLessGood
)

func meterRegionOf(c selector.PseudoClass) int {
	switch c {
	case selector.PseudoOptimum:
		return meterOptimum
	case selector.PseudoSuboptimum:
		return meterSuboptimum
	}
	return meterEvenLessGood
}

// meterRegion says which region of its gauge a meter element's value falls
// in. The attributes read as the HTML Standard says: min defaults to 0, max to
// 1 (and is at least min), value to 0 clamped between them, low to min and
// high to max, each clamped to the range and high at least low, optimum to the
// middle of the range clamped likewise. ok is false for any other element.
func (m *matcher) meterRegion(id int32) (region int, ok bool) {
	r := &m.d.nodes[id]
	if r.ns != HTML || m.d.atomString(r.name) != "meter" {
		return 0, false
	}
	return meterRegionOfAttrs(func(name string) (string, bool) { return m.attrStr(r, name) }), true
}

// meterRegionOfAttrs is the region of a meter whose attributes get reads.
func meterRegionOfAttrs(get func(name string) (string, bool)) int {
	num := func(name string, def float64) float64 {
		if v, has := get(name); has {
			if f, good := parseFloatLenient(v); good {
				return f
			}
		}
		return def
	}
	clamp := func(v, lo, hi float64) float64 { return math.Min(math.Max(v, lo), hi) }
	min := num("min", 0)
	max := math.Max(num("max", 1), min)
	value := clamp(num("value", 0), min, max)
	low := clamp(num("low", min), min, max)
	high := clamp(num("high", max), low, max)
	opt := clamp(num("optimum", min+(max-min)/2), min, max)
	switch {
	case opt >= low && opt <= high:
		if value >= low && value <= high {
			return meterOptimum
		}
		return meterSuboptimum
	case opt < low:
		switch {
		case value < low:
			return meterOptimum
		case value <= high:
			return meterSuboptimum
		}
		return meterEvenLessGood
	}
	switch {
	case value > high:
		return meterOptimum
	case value >= low:
		return meterSuboptimum
	}
	return meterEvenLessGood
}

// parseFloatLenient is HTML's "rules for parsing floating-point number
// values": leading white space is skipped, the longest number at the start is
// taken and anything after it is ignored. It fails when none starts the text
// or the number is not finite.
func parseFloatLenient(s string) (float64, bool) {
	i := 0
	for i < len(s) && isASCIISpace(s[i]) {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		i++
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '-' || s[j] == '+') {
			j++
		}
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			i = j
		}
	}
	f, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil && !math.IsInf(f, 0) {
		return 0, false
	}
	if math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}
