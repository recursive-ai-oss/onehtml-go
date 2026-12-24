package onehtml

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"recursiveai.org/go/onehtml/internal/atom"
	"recursiveai.org/go/onehtml/internal/cond"
	"recursiveai.org/go/onehtml/internal/css"
	"recursiveai.org/go/onehtml/internal/selector"
	"recursiveai.org/go/onehtml/internal/style"
)

// Contrast is the value of the prefers-contrast media feature.
type Contrast string

// The values of prefers-contrast. The zero value is no preference.
const (
	ContrastNoPreference Contrast = ""
	ContrastMore         Contrast = "more"
	ContrastLess         Contrast = "less"
	ContrastCustom       Contrast = "custom"
)

// FocusSource says how the focused element got focus, which decides
// :focus-visible.
type FocusSource uint8

// Focus sources.
const (
	// FocusKeyboard is focus by keyboard (or any non-pointer means): the
	// element matches :focus-visible.
	FocusKeyboard FocusSource = iota
	// FocusPointer is focus by mouse, touch or pen: the element matches
	// :focus-visible only when it takes text input (a text field, a textarea
	// or an editing host), as browsers document it.
	FocusPointer
)

// PointerKind is the value of the pointer and any-pointer media features.
type PointerKind string

// The values of pointer and any-pointer. The zero value is a fine pointer, as
// on a desktop.
const (
	PointerFine   PointerKind = ""
	PointerCoarse PointerKind = "coarse"
	PointerNone   PointerKind = "none"
)

// PointerCapabilities is a set of pointer accuracies, the input devices a host
// has (Media Queries 4 section 5.3). The zero value is the empty set.
type PointerCapabilities uint8

// The members of a PointerCapabilities set.
const (
	// PointerCapFine is a pointer with fine accuracy, such as a mouse.
	PointerCapFine PointerCapabilities = 1 << iota
	// PointerCapCoarse is a pointer with coarse accuracy, such as a finger on
	// a touchscreen.
	PointerCapCoarse
)

// Scripting is the value of the scripting media feature (Media Queries 5
// section 11.1) for a host that runs a page's scripts, or does not, whatever
// the document was parsed with.
type Scripting string

// The values of a StyleContext's Scripting. The zero value, and any value not
// listed here, follows [Document.Scripting].
const (
	ScriptingAsParsed Scripting = ""
	ScriptingEnabled  Scripting = "enabled"
	ScriptingNone     Scripting = "none"
)

// StyleContext is what the cascade needs to know about the output and the
// user: the media features that @media rules read, and the interaction state
// that :hover, :focus and the like read. The zero value is a 1280 x 720
// light-scheme screen with no preferences and nothing hovered, focused or
// active.
type StyleContext struct {
	// Print evaluates media queries for the print media type instead of screen.
	Print bool
	// ViewportWidth and ViewportHeight are the viewport in CSS px (default
	// 1280 x 720). They decide the width and height media features and the
	// viewport units.
	ViewportWidth, ViewportHeight float64
	// MediaWidth and MediaHeight, when positive, are the size the width and
	// height media features (and lengths inside a media query) see instead of
	// the viewport. A paged output sets them to the default page area, the
	// page size less the default margins, while ViewportWidth and
	// ViewportHeight stay the actual page area that vw, vh and the other
	// viewport units resolve against (Paged Media 3 section 6). Zero, the
	// default, uses the viewport for both.
	MediaWidth, MediaHeight float64
	// DarkScheme is prefers-color-scheme: dark; it also selects the dark side
	// of light-dark().
	DarkScheme bool
	// Scripting is the scripting media feature: whether the host runs scripts.
	// It decides which @media (scripting) rules apply, the default style
	// sheet's hiding of noscript elements among them. It does not parse the
	// document again: what a noscript element holds stays as
	// [WithScripting] made it, so in a document parsed with scripting on, a
	// noscript element shown later holds text, not elements. The default,
	// [ScriptingAsParsed], follows [Document.Scripting].
	Scripting Scripting
	// ReducedMotion is prefers-reduced-motion: reduce.
	ReducedMotion bool
	// Contrast is prefers-contrast.
	Contrast Contrast
	// ForcedColors is forced-colors: active. It only makes the media feature
	// match; ApplyForcedColors adjusts the colours.
	ForcedColors bool
	// ApplyForcedColors is forced colors mode for computed values (CSS Color
	// Adjust 1 section 3), normally set together with ForcedColors: on every
	// element whose forced-color-adjust is auto, colours that are not system
	// colors compute to system colors (CanvasText for foreground colours; the
	// background takes the colour opposite the element's own and keeps its
	// alpha), box-shadow, text-shadow and background images without a url()
	// compute to none, and color-scheme, accent-color and scrollbar-color
	// compute to "light dark", auto and auto. The system colors then default to
	// the emulation palettes of section 5.2, and the preferred scheme follows
	// DarkScheme. forced-color-adjust: none and preserve-parent-color opt an
	// element out. The UA sheet already colours links with the link system
	// colors, and with this mode set it colours mark with Mark and MarkText.
	ApplyForcedColors bool
	// DevicePixelRatio is the resolution in device pixels per CSS px, which
	// the resolution media feature reads (default 1).
	DevicePixelRatio float64
	// ReducedTransparency and ReducedData are prefers-reduced-transparency:
	// reduce and prefers-reduced-data: reduce.
	ReducedTransparency, ReducedData bool
	// NoHover and NoAnyHover make the hover and any-hover media features
	// "none" instead of "hover".
	NoHover, NoAnyHover bool
	// Pointer and AnyPointer are the pointer and any-pointer media features
	// (default fine).
	Pointer, AnyPointer PointerKind
	// AnyPointers states every pointer accuracy the host has. When it is not
	// empty it replaces AnyPointer: with a mouse and a touchscreen both
	// (any-pointer: fine) and (any-pointer: coarse) match, and none matches
	// nothing. Left empty, AnyPointer alone says what any-pointer is (a
	// one-device set; use PointerNone for no device). Pointer and hover stay the
	// primary device.
	AnyPointers PointerCapabilities
	// ColorBits is the display's bits per colour component, which the color
	// media feature reads (default 8). Monochrome makes the display
	// monochrome: color is 0 and monochrome is 8.
	ColorBits  int
	Monochrome bool

	// Focus is the focused element, and FocusSource how it got focus. The
	// element matches :focus, and it and its ancestors match :focus-within.
	Focus       Node
	FocusSource FocusSource
	// Hover is the hovered element. It and its ancestors match :hover, and so
	// does the control a hovered <label> labels.
	Hover Node
	// Active is the element being activated, matched by :active like :hover.
	Active Node
	// TargetFragment is the fragment of the document's URL, without "#", which
	// :target and :target-within read.
	TargetFragment string
	// ViewTransition says the document has an active view transition: its
	// root element then matches :active-view-transition, and
	// :active-view-transition-type() for each of [ContextLists].ViewTransitionTypes.
	ViewTransition bool
	// Forms overrides what the markup says about checked, disabled and
	// indeterminate controls, as the user's changes to a form would.
	Forms FormStates
	// Containers measures query containers for @container rules and the
	// container query units (cqw, cqh, cqi, cqb, cqmin, cqmax). The default,
	// nil, knows no sizes: size conditions never match and the units measure
	// the small viewport; style() container queries need no sizes and work
	// either way. See [ContainerSizer] and [Styles.WithContainerSizes].
	Containers ContainerSizer
	// Lists holds what is a list or a map: the elements in the states a host
	// keeps (open popovers, media states, visited links and so on), the system
	// colours and the environment variables. Nil, the default, is the same as
	// an empty ContextLists.
	//
	// It is a pointer so that a StyleContext can be compared with == and used
	// as a map key. Those compare the pointer, not what it points to: equal
	// lists at two addresses make the contexts unequal, and a change made
	// through the pointer does not. [Styles.WithContext] compares the contents.
	//
	// The ContextLists stays the caller's. [Document.Style] (when it is called,
	// not [WithStyleContext]) and [Styles.WithContext] copy it, with its slices
	// and maps, so afterwards the caller may change it and pass it again; the
	// styles already made do not see the change. It must not be changed while
	// such a call is running.
	Lists *ContextLists
}

// numHostStates is the number of interaction states the host lists per state:
// the media states, open, the active scroll targets and the visited links.
const numHostStates = int(StateAutofill-StatePlaying) + 1

// hostNodes lists the nodes of each of those states, in StatePlaying order.
func (c *StyleContext) hostNodes() [numHostStates][]Node {
	l := c.lists()
	return [numHostStates][]Node{l.Playing, l.Paused, l.Seeking, l.Buffering, l.Stalled, l.Muted, l.VolumeLocked, l.Open, l.TargetCurrent, l.Visited, l.Autofill}
}

// systemColors parses the caller's palette.
func (c *StyleContext) systemColors() map[string]style.Color {
	var out map[string]style.Color
	for k, v := range c.lists().SystemColors {
		col, ok := style.ParseColor(v)
		if !ok {
			continue
		}
		if out == nil {
			out = map[string]style.Color{}
		}
		out[asciiLowerString(k)] = col
	}
	return out
}

func (c *StyleContext) env(scripting bool) cond.Env {
	switch c.Scripting {
	case ScriptingEnabled:
		scripting = true
	case ScriptingNone:
		scripting = false
	}
	w, h := c.ViewportWidth, c.ViewportHeight
	if c.MediaWidth > 0 {
		w = c.MediaWidth
	}
	if c.MediaHeight > 0 {
		h = c.MediaHeight
	}
	return cond.Env{
		Print: c.Print, Width: w, Height: h, Dark: c.DarkScheme,
		ReducedMotion: c.ReducedMotion, Contrast: string(c.Contrast), ForcedColors: c.ForcedColors,
		Scripting: scripting, DevicePixelRatio: c.DevicePixelRatio,
		ReducedTransparency: c.ReducedTransparency, ReducedData: c.ReducedData,
		HoverNone: c.NoHover, AnyHoverNone: c.NoAnyHover,
		Pointer: string(c.Pointer), AnyPointer: string(c.AnyPointer), AnyFine: c.AnyPointers&PointerCapFine != 0, AnyCoarse: c.AnyPointers&PointerCapCoarse != 0,
		ColorBits: c.ColorBits, Monochrome: c.Monochrome,
	}
}

// engine is everything about a document's styles that does not depend on the
// interaction state: the rules, and the shared table of computed styles.
type engine struct {
	maxSteps int // StyleLimits.MaxMatchSteps, 0 for no limit
	env      cond.Env
	// vw and vh are the viewport the table measures vw and vh units against;
	// they differ from the media size when that is set.
	vw, vh float64
	cfg    *styleConfig // how the sources were gathered, for gathering them again after an edit
	sheets []SheetInfo
	diags  []StyleDiagnostic
	sets   []*ruleSet
	author *ruleSet
	table  *style.Table
	cq     bool // some rule is inside an @container rule
	// scriptingRules is set when a media query of the user or an author sheet
	// names the scripting feature, or might.
	scriptingRules bool
	// buttonRules is set when a rule of the user or an author sheet names a
	// ::scroll-button() pseudo-element; without one no scroll button has a style.
	buttonRules bool
	// pseudoNames holds the name of every pseudo-element some rule of any sheet
	// ends in. A kind named by none has no style from rules, so a query for it
	// answers without matching anything. Nil means unknown: every query matches.
	pseudoNames map[string]struct{}

	// shadow is true for a document with shadow roots. ntree counts the trees
	// (the document and every root), and rootRank gives each root its rank in
	// shadow-including tree order.
	shadow   bool
	ntree    int32
	rootRank map[int32]int32

	mu     sync.Mutex
	inline map[string][]*style.Declaration
	hints  map[string]*style.Declaration

	kfOnce sync.Once
	kf     map[string]*kfRule           // winning @keyframes rule of each name in the document tree, built on first use
	kfTree map[int32]map[string]*kfRule // the same for each shadow root, by root id

	ptOnce sync.Once
	pt     map[string]*ptRule           // winning @position-try rule of each name over every tree, built on first use
	ptTree map[int32]map[string]*ptRule // the winning rule of each name within one tree, by shadow root id (-1 for the document)

	sensOnce sync.Once
	// sibTree is set once some style read sibling-index() or sibling-count():
	// from then on an inserted, removed or moved element restyles everything.
	sibTree atomic.Bool
	sens    *sensitivity // what the rules read; built by the first restyle
}

// Styles is the cascade of one document under one [StyleContext]: it gives
// every element its computed style, and the rules that matched it. Elements
// are computed on first use, with their ancestors, and kept. A Styles is safe
// for concurrent use.
type Styles struct {
	doc *Document
	ctx StyleContext
	eng *engine

	mu       sync.Mutex
	sibPlace map[int32][2]int32 // index and count among sibling elements, for sibling-index() and sibling-count()
	styles   []*style.Style
	matcher  *Matcher
	stamps   [][]int32
	// steps counts towards StyleLimits.MaxMatchSteps; over is set once it is
	// passed, and no user or author rule matches from then on.
	steps int
	over  bool
	// cancelled is why a context stopped matching, and nextCancelCheck the
	// count of steps at which it is looked at again.
	cancelled       error
	nextCancelCheck int
	gen             int32
	cand            [][]entry
	matched         []matchedRule
	entries         []sentry
	out             []*style.Declaration
	// An element matched by the very same many rules as the one before it has
	// the same winners, which lastMatched and lastOut keep.
	lastMatched []matchedRule
	lastOut     []*style.Declaration
	ordered     int // elements whose declarations were put in order, for tests

	cqInfos   map[int32]*cqInfo
	cqResults map[cqKey]bool
	// cqNames and cqSized hold what the elements in cqRead declare.
	cqRead  map[int32]bool
	cqNames map[string]bool
	cqSized bool

	focusWithin, hover, active map[int32]bool
	popover, modal             map[int32]bool
	formAssoc                  map[int32]bool
	host                       [numHostStates]map[int32]bool // media states and open, by state less StatePlaying
	hl                         map[string]*highlightStyles   // highlight pseudo-element styles by kind and element

	// visitedPass makes :visited match the visited links; it is set on the
	// Styles that [Styles.VisitedStyle] computes with. visited is that Styles,
	// built on first use.
	visitedPass bool
	visitedOnce sync.Once
	visited     *Styles

	// buttonOff is whether the scroll button being styled is disabled, set
	// under mu.
	buttonOff bool
	// searchCur is whether the find-in-page highlight being styled is the
	// current match, set while it is computed.
	searchCur bool

	// startMode lets the rules inside @starting-style match; it is set only
	// while a starting style is computed, under mu.
	startMode bool

	// vtName and vtClasses are the view transition pseudo-element being
	// styled, set under mu.
	vtName    string
	vtClasses []string

	// envOnce builds envVals, the environment env() reads, on first use.
	envOnce sync.Once
	envVals map[string]string

	// serial names these styles; reach says what a restyle from the styles
	// with serial reachFrom may have changed (see [Styles.ReachSince]).
	serial    uint64
	reachFrom uint64
	reach     StyleReach
}

// stylesSerial numbers every Styles made, so that a restyle can name its
// source without keeping it alive.
var stylesSerial atomic.Uint64

type matchedRule struct {
	r    *rule
	spec selector.Specificity
	prox int32 // hops from the scoping root of an @scope rule; noScope otherwise
}

// noScope is the proximity of a declaration outside any @scope rule: infinite,
// so any scoped declaration of equal specificity wins over it.
const noScope = 1<<31 - 1

// maxScopeHops bounds how far up from an element the scoping roots of an
// @scope rule are looked for.
const maxScopeHops = 1024

// skey orders declarations in the cascade (CSS Cascade 5, section 6.1): the
// origin and importance group, then element-attached styles, then the layer,
// the specificity and the order of appearance.
type skey struct {
	group, layer int32
	inline       bool
	spec         selector.Specificity
	prox         int32
	order        int32
	// ctx is the context rank (Cascade 5, section 6.1): after the origin and
	// importance, a declaration from an earlier tree beats one from a later
	// tree, and for !important declarations the later tree wins. It is 0
	// everywhere in a document without shadow trees.
	ctx int32
}

func cmpKey(a, b *skey) int {
	switch {
	case a.group != b.group:
		return cmp32(a.group, b.group)
	case a.ctx != b.ctx:
		return cmp32(a.ctx, b.ctx)
	case a.inline != b.inline:
		if b.inline {
			return -1
		}
		return 1
	case a.layer != b.layer:
		return cmp32(a.layer, b.layer)
	}
	if c := a.spec.Compare(b.spec); c != 0 {
		return c
	}
	if a.prox != b.prox {
		return cmp32(b.prox, a.prox) // fewer hops is stronger
	}
	return cmp32(a.order, b.order)
}

func cmp32(a, b int32) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

type sentry struct {
	d *style.Declaration
	k skey
}

// Style builds the cascade for the document: the HTML standard's default
// style sheet, the document's <style> elements, linked sheets the caller
// supplies, @import from them, and the style attributes, under the context
// [WithStyleContext] gives (by default a 1280 x 720 light-scheme screen with no
// interaction state). Nothing is computed until an element is asked for.
// Sheets the caller does not supply are reported by [Styles.Diagnostics] and
// otherwise ignored. On a nil or zero Document it returns the styles of an
// empty document.
func (d *Document) Style(opts ...StyleOption) *Styles {
	cfg := &styleConfig{}
	for _, f := range opts {
		if f != nil {
			f(cfg)
		}
	}
	if d == nil || len(d.nodes) == 0 {
		d = emptyDocument()
	}
	return d.styleWith(cfg.ctx, cfg)
}

var emptyDoc = sync.OnceValue(func() *Document {
	d, _ := ParseBytes(nil)
	return d
})

func emptyDocument() *Document { return emptyDoc() }

func (d *Document) styleWith(ctx StyleContext, cfg *styleConfig) *Styles {
	env := ctx.env(d.scripting)
	g := &gather{doc: d, cfg: cfg, env: env, lim: cfg.limits.effective(), forcedColors: ctx.ApplyForcedColors}
	g.run()
	// The host's registrations win over @property rules.
	for _, r := range cfg.registered {
		if g.registered == nil {
			g.registered = map[string]*style.Registration{}
		}
		g.registered[r.Name] = r
	}
	e := &engine{
		env: env, vw: ctx.ViewportWidth, vh: ctx.ViewportHeight, cfg: cfg, sheets: g.sheets, diags: g.diags, author: g.author,
		inline: map[string][]*style.Declaration{},
		hints:  map[string]*style.Declaration{},
		cq:     g.hasContainerRules,

		scriptingRules: g.scriptingRules,
		maxSteps:       g.lim.steps,
	}
	e.table = style.NewTable(&style.Context{ViewportWidth: ctx.ViewportWidth, ViewportHeight: ctx.ViewportHeight, DarkScheme: ctx.DarkScheme, ForcedColors: ctx.ApplyForcedColors, SystemColors: ctx.systemColors(), Registered: g.registered, Metrics: styleMetrics(cfg.metrics)})
	for _, rs := range []*ruleSet{g.ua, g.quirks, g.user, g.author} {
		if rs != nil {
			e.sets = append(e.sets, rs)
		}
	}
	if g.shadowTree > 0 {
		e.shadow, e.ntree = true, g.shadowTree+1
		e.rootRank = map[int32]int32{}
		for _, rs := range g.shadowSets {
			e.sets = append(e.sets, rs)
			e.rootRank[rs.root] = rs.tree
		}
	}
	e.buttonRules = e.namesScrollButton()
	e.pseudoNames = e.collectPseudoNames()
	return newStyles(d, ctx, e)
}

func newStyles(d *Document, ctx StyleContext, e *engine) *Styles {
	// The styles keep their own lists: the caller may change its ContextLists
	// and hand it over again, and the two are then told apart.
	ctx.Lists = ctx.Lists.clone()
	s := &Styles{doc: d, ctx: ctx, eng: e, serial: stylesSerial.Add(1)}
	s.styles = make([]*style.Style, len(d.nodes))
	s.stamps = make([][]int32, len(e.sets))
	for i, rs := range e.sets {
		s.stamps[i] = make([]int32, len(rs.rules))
	}
	s.matcher = NewMatcher(s.matchOptions()...)
	// The document of a Styles does not change, so what matching finds out for
	// one element holds for the next.
	s.matcher.m.keep = true
	s.formAssoc = s.nodeSet(ctx.lists().FormAssociated)
	s.popover = s.nodeSet(ctx.lists().PopoverOpen)
	s.modal = s.nodeSet(ctx.lists().Modal)
	s.focusWithin = s.ancestorsOf(ctx.Focus, false, false)
	s.hover = s.ancestorsOf(ctx.Hover, true, true)
	s.active = s.ancestorsOf(ctx.Active, true, true)
	for i, ns := range ctx.hostNodes() {
		s.host[i] = s.nodeSet(ns)
	}
	return s
}

// matchOptions are the query options a matcher needs to answer as these
// styles do.
func (s *Styles) matchOptions() []QueryOption {
	ctx := &s.ctx
	opts := []QueryOption{WithState(s.interaction)}
	if ctx.TargetFragment != "" {
		opts = append(opts, WithTargetFragment(ctx.TargetFragment))
	}
	if ctx.ViewTransition {
		opts = append(opts, WithViewTransition(ctx.lists().ViewTransitionTypes...))
	}
	if ctx.Forms.Len() > 0 {
		opts = append(opts, WithFormStates(ctx.Forms))
	}
	return opts
}

// nodeSet is the set of the elements of this document among ns.
func (s *Styles) nodeSet(ns []Node) map[int32]bool {
	var m map[int32]bool
	for _, n := range ns {
		if n.doc != s.doc || n.Kind() != ElementNode {
			continue
		}
		if m == nil {
			m = map[int32]bool{}
		}
		m[n.id] = true
	}
	return m
}

// ancestorsOf is the set of an element and its ancestors. With labels it adds
// the control a label labels when the element is inside a label (HTML, the
// :hover and :active pseudo-classes). With stopAtTop the chain ends at the
// first element in the top layer, that element included: what is behind a
// modal dialog or above a showing popover in the tree is not under the
// pointer (HTML, the top layer; Selectors 4, section 11).
func (s *Styles) ancestorsOf(n Node, labels, stopAtTop bool) map[int32]bool {
	if n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	m := map[int32]bool{}
	d := s.doc
	add := func(id int32) {
		for ; id >= 0 && d.nodes[id].kind == ElementNode; id = d.nodes[id].parent {
			m[id] = true
			if stopAtTop && (s.popover[id] || s.modal[id]) {
				break
			}
		}
	}
	add(n.id)
	if labels {
		for p := n.id; p >= 0 && d.nodes[p].kind == ElementNode; p = d.nodes[p].parent {
			if d.nodes[p].ns == HTML && d.atomString(d.nodes[p].name) == "label" {
				if c := s.labelControl(p); c >= 0 {
					add(c)
				}
				break
			}
		}
	}
	return m
}

// labelControl finds the labeled control of a label: the element its for
// attribute names, else its first labelable descendant.
func (s *Styles) labelControl(label int32) int32 {
	d := s.doc
	labelable := func(id int32) bool {
		r := &d.nodes[id]
		if r.kind != ElementNode || r.ns != HTML {
			return false
		}
		switch name := d.atomString(r.name); name {
		case "button", "meter", "output", "progress", "select", "textarea":
			return true
		case "input":
			v, _ := d.h(id).Get("type")
			return asciiLowerString(v) != "hidden"
		default:
			// A form-associated custom element (HTML 4.10.2, labelable elements).
			return s.formAssoc[id] && validCustomElementName(name)
		}
	}
	if f, ok := d.h(label).Get("for"); ok {
		if i := d.elementIndexByID(f); i >= 0 && labelable(i) {
			return i
		}
		return -1
	}
	for n := range d.h(label).Descendants() {
		if labelable(n.id) {
			return n.id
		}
	}
	return -1
}

// interaction answers the matcher's questions about hover, focus and activity.
func (s *Styles) interaction(n Node, st InteractionState) bool {
	switch st {
	case StateHover:
		return s.hover[n.id]
	case StateActive:
		return s.active[n.id]
	case StateFocus:
		return s.ctx.Focus.doc == s.doc && s.ctx.Focus.id == n.id
	case StateFocusWithin:
		return s.focusWithin[n.id]
	case StatePopoverOpen:
		return s.popover[n.id]
	case StateModal:
		return s.modal[n.id]
	case StatePlaying, StatePaused, StateSeeking, StateBuffering, StateStalled, StateMuted, StateVolumeLocked, StateOpen, StateTargetCurrent:
		return s.host[st-StatePlaying][n.id]
	case StateAutofill:
		return s.host[st-StatePlaying][n.id]
	case StateSearchCurrent:
		return s.searchCur
	case StateVisited:
		return s.visitedPass && s.host[st-StatePlaying][n.id]
	case StateScrollButtonDisabled:
		return s.buttonOff
	case StateFocusVisible:
		if s.ctx.Focus.doc != s.doc || s.ctx.Focus.id != n.id {
			return false
		}
		return s.ctx.FocusSource == FocusKeyboard || s.takesTextInput(n)
	}
	return false
}

func (s *Styles) takesTextInput(n Node) bool {
	switch {
	case n.Is("textarea"):
		return true
	case n.Is("input"):
		t, _ := n.Get("type")
		switch asciiLowerString(strings.TrimSpace(t)) {
		case "", "text", "search", "url", "tel", "email", "password", "number", "date", "month", "week", "time", "datetime-local":
			return true
		}
		return false
	}
	for p := n.id; p >= 0 && s.doc.nodes[p].kind == ElementNode; p = s.doc.nodes[p].parent {
		if v, ok := s.doc.h(p).Get("contenteditable"); ok {
			switch asciiLowerString(v) {
			case "", "true", "plaintext-only":
				return true
			case "false":
				return false
			}
		}
	}
	return false
}

// Context returns the context the styles were computed under. Its Lists is a
// copy the caller may change, made by each call, so a call costs as much as
// the lists are long; it is nil when nothing is listed. The maps and slices
// of the context given to the styles are not the ones returned.
func (s *Styles) Context() StyleContext {
	if s == nil {
		return StyleContext{}
	}
	ctx := s.ctx
	ctx.Lists = ctx.Lists.clone()
	return ctx
}

// ok reports whether s was made by [Document.Style]; a nil or zero Styles
// answers every question with nothing.
func (s *Styles) ok() bool { return s != nil && s.eng != nil && s.doc != nil }

// Sheets lists the style sheets that took part, in order of appearance. Index
// 0 stands for the user agent sheet.
func (s *Styles) Sheets() []SheetInfo {
	if !s.ok() {
		return nil
	}
	return slices.Clone(s.eng.sheets)
}

// Diagnostics lists what could not be read: sheets the caller did not supply,
// import cycles and limits.
func (s *Styles) Diagnostics() []StyleDiagnostic {
	if !s.ok() {
		return nil
	}
	diags := slices.Clone(s.eng.diags)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.over {
		msg := "matching work over StyleLimits.MaxMatchSteps"
		if s.cancelled != nil {
			msg = "styling cancelled: " + s.cancelled.Error()
		}
		diags = append(diags, StyleDiagnostic{Kind: DiagLimit, Message: msg})
	}
	return diags
}

// WithContext returns the styles under another context. When the context is
// equal to the receiver's in every field, the receiver itself is returned.
// When only the
// interaction state differs (hover, focus, active, open, media states) the
// rules and shared styles are reused, and so is the style of every element no
// rule can tell the change from; the others are computed again on demand. A change
// of media features or of the viewport size gathers the style sources again,
// using opts, because viewport units are measured in the shared styles.
//
// A change of [StyleContext].Scripting is different when no media query of the
// user's or the page's sheets names the scripting feature: the rules are kept,
// opts are not read, and only noscript elements and what is below them are
// computed again, which [Styles.ReachSince] reports when nothing else changed.
func (s *Styles) WithContext(ctx StyleContext, opts ...StyleOption) *Styles {
	if !s.ok() {
		return nil
	}
	env := ctx.env(s.doc.scripting)
	if ctx.Scripting != s.ctx.Scripting && s.sameRules(ctx, env) {
		s = s.withScripting(ctx.Scripting)
	}
	if s.sameRules(ctx, env) && env.Scripting == s.eng.env.Scripting {
		if ctx.sameState(&s.ctx) {
			// Nothing the cascade reads has changed, so every style held is
			// still the one a new computation would give.
			return s
		}
		return s.carryState(ctx)
	}
	return s.doc.Style(append(opts[:len(opts):len(opts)], WithStyleContext(ctx))...)
}

// ComputedStyle is the computed style of one element: the values
// getComputedStyle gives, as the CSSOM serializes them.
type ComputedStyle struct {
	st *style.Style
}

// Same reports whether c and o are the very same computed style. The cascade
// gives one style for one parent style and one set of winning declarations,
// so two elements, or one element before and after an edit, that came out
// the same have the same style; the answer is false for a nil or empty style.
// A false answer does not mean the values differ.
func (c *ComputedStyle) Same(o *ComputedStyle) bool {
	return c != nil && o != nil && c.st != nil && c.st == o.st
}

// Get returns the computed value of a property by its lower-case name
// ("background-color"), or of a custom property by its name with "--". Values
// that depend on layout (a width as a percentage of its container) stay as
// specified. A custom property that is unset or invalid, and an unknown
// property, give "".
func (c *ComputedStyle) Get(name string) string {
	if c == nil || c.st == nil {
		return ""
	}
	return c.st.Get(name)
}

// GetExact is [ComputedStyle.Get] with resolved lengths and numbers at full
// float64 precision instead of the six significant digits the CSSOM
// serializes (an em, ch or calc() length that resolves to 13.333333333333334px
// reads so, not 13.3333px). A consumer that lays text out should read lengths
// through it. Everything else is as Get gives it; a nil or zero ComputedStyle
// gives "".
func (c *ComputedStyle) GetExact(name string) string {
	if c == nil || c.st == nil {
		return ""
	}
	return c.st.GetExact(name)
}

// UsedDirection returns the direction the element lays out in, "ltr" or "rtl".
// It is the computed direction except in a vertical writing mode with
// text-orientation: upright, where the used direction is always ltr (CSS
// Writing Modes 4 section 5.1); Get("direction") still reads the computed
// value, which is what children inherit. A nil or zero ComputedStyle gives
// "ltr".
func (c *ComputedStyle) UsedDirection() string {
	if c == nil || c.st == nil {
		return "ltr"
	}
	if c.st.UsedRTL() {
		return "rtl"
	}
	return "ltr"
}

// SpecifiedDisplay returns the element's display as declared, in the short form
// [ComputedStyle.Get] uses ("inline-flex", "table-cell", "block"), before the
// blockification a float, an absolutely positioned element, the root element or
// a flex or grid item gets (CSS Display 3 section 2.7). Get("display") reports
// the blockified value, so a float declared inline-flex reads "flex" there and
// "inline-flex" here, which is what a consumer needs to know its inner display
// type (flex, grid, table, flow-root, ...). Without any of those conditions
// the two agree. An inherited display is the parent's computed value, as the
// CSS-wide keyword defines it. A nil or zero ComputedStyle gives "".
func (c *ComputedStyle) SpecifiedDisplay() string {
	if c == nil || c.st == nil {
		return ""
	}
	return c.st.SpecifiedDisplay()
}

// CustomNames returns the names of the custom properties that have a value,
// sorted.
func (c *ComputedStyle) CustomNames() []string {
	if c == nil || c.st == nil {
		return nil
	}
	return c.st.CustomNames()
}

// DeclaredProperties returns the names of the properties some declaration set
// for this element, in the property table's order. Inherited and initial
// values are not listed; [ComputedStyle.Get] reads them all.
func (c *ComputedStyle) DeclaredProperties() []string {
	if c == nil || c.st == nil {
		return nil
	}
	ps := c.st.DeclaredProps()
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Name()
	}
	return out
}

// ComputedStyle returns the computed style of an element, computing it and its
// ancestors on first use. It is nil for a node that is not an element of the
// document.
func (s *Styles) ComputedStyle(n Node) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return &ComputedStyle{s.get(n.id)}
}

// StartingStyle returns the starting style of an element: its computed style
// with the rules inside @starting-style applied in addition (CSS Transitions
// 2, section 3.3). A renderer starts transitions from it, in place of the
// before-change style, for an element that was not rendered at the previous
// style change.
//
// The rules inside @starting-style cascade in order of appearance with every
// other rule, so they do not necessarily win over the rules outside; they
// apply to no other style, so [Styles.ComputedStyle] never shows them. The
// starting style inherits from the parent's computed style, not the parent's
// starting style. An element no such rule matches has a starting style equal
// to its computed style. The result is not cached; it is nil for a node that
// is not an element of the document.
func (s *Styles) StartingStyle(n Node) *ComputedStyle {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var parent *style.Style
	if p := s.flatParent(n.id); p >= 0 && s.doc.nodes[p].kind == ElementNode {
		parent = s.get(p)
	}
	s.startMode = true
	decls := s.winners(n.id)
	s.startMode = false
	return &ComputedStyle{s.computeFor(n.id, parent, decls, false)}
}

// get computes the style of element id after its ancestors, without recursion.
func (s *Styles) get(id int32) *style.Style {
	d := s.doc
	if len(s.styles) < len(d.nodes) {
		s.styles = append(s.styles, make([]*style.Style, len(d.nodes)-len(s.styles))...)
	}
	if st := s.styles[id]; st != nil {
		return st
	}
	var chain []int32
	for x := id; x >= 0 && d.nodes[x].kind == ElementNode && s.styles[x] == nil; x = s.flatParent(x) {
		chain = append(chain, x)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		x := chain[i]
		var parent *style.Style
		if p := s.flatParent(x); p >= 0 && d.nodes[p].kind == ElementNode {
			parent = s.styles[p]
		}
		s.styles[x] = s.computeFor(x, parent, s.winners(x), false)
	}
	return s.styles[id]
}

// winners returns the declarations that apply to element id in ascending
// order of precedence. The slice is reused by the next call.
func (s *Styles) winners(id int32) []*style.Declaration {
	n := s.doc.h(id)
	s.matchRules(n)
	many := len(s.matched) >= shareMatched
	if many && slices.Equal(s.matched, s.lastMatched) && len(s.ownEntries(id, n, s.entries[:0])) == 0 {
		s.out = append(s.out[:0], s.lastOut...)
		return s.out
	}
	e := s.entries[:0]
	for _, m := range s.matched {
		r := m.r
		for _, d := range r.decls {
			e = append(e, sentry{d, skey{d.Group, d.Layer, false, m.spec, m.prox, r.order, s.eng.ctxRank(r.set.tree, d.Important)}})
		}
	}
	fromRules := len(e)
	e = s.ownEntries(id, n, e)
	share := many && len(e) == fromRules
	if len(e) > 1 {
		sortEntries(e)
	}
	s.entries = e
	s.ordered++
	out := s.out[:0]
	for i := range e {
		out = append(out, e[i].d)
	}
	s.out = out
	if share {
		s.lastMatched = append(s.lastMatched[:0], s.matched...)
		s.lastOut = append(s.lastOut[:0], out...)
	}
	return out
}

// shareMatched is the number of matching rules from which an element's winners
// are kept for the next one.
const shareMatched = 64

// ownEntries adds what element id declares apart from style rules: its
// presentational hints and style attribute.
func (s *Styles) ownEntries(id int32, n Node, e []sentry) []sentry {
	e = s.eng.hintEntries(n, e)
	return s.eng.inlineEntries(n, e, s.eng.ctxRankOf(s.treeRank(id), false), s.eng.ctxRankOf(s.treeRank(id), true))
}

// sortEntries sorts by precedence, keeping equals in order. Many !important
// layers arrive exactly reversed, which a merge sort is slowest at.
func sortEntries(e []sentry) {
	falling := 1
	for falling < len(e) && cmpKey(&e[falling].k, &e[falling-1].k) < 0 {
		falling++
	}
	if falling == len(e) {
		slices.Reverse(e)
		return
	}
	slices.SortStableFunc(e, func(a, b sentry) int { return cmpKey(&a.k, &b.k) })
}

// matchRules finds the style rules that match n and leaves them in s.matched,
// the rules of each origin in order of appearance.
func (s *Styles) matchRules(n Node) {
	s.matched = s.matched[:0]
	var last repeat
	d := s.doc
	r := &d.nodes[n.id]
	nr, host := s.shadowPlace(n.id)
	for si, rs := range s.eng.sets {
		s.gen++
		gen := s.gen
		stamp := s.stamps[si]
		base := len(s.matched)
		cand := s.cand[:0]
		applies := s.setApplies(rs, nr, host)
		if applies && (len(rs.byID) > 0 || len(rs.byClass) > 0 || len(rs.byAttr) > 0) {
			for i := int32(0); i < int32(r.nattr); i++ {
				at := &d.attrs[r.attr+i]
				if at.ns == NoNamespace && at.name == atomID && len(rs.byID) > 0 {
					if es := rs.byID[asciiLowerString(d.str(at.value))]; len(es) > 0 {
						cand = append(cand, es)
					}
				}
				if at.ns == NoNamespace && at.name == atomClass && len(rs.byClass) > 0 {
					v := d.strBytes(at.value)
					for i := 0; i < len(v); {
						for i < len(v) && isASCIISpace(v[i]) {
							i++
						}
						j := i
						for j < len(v) && !isASCIISpace(v[j]) {
							j++
						}
						if j > i {
							if es := lookupFold(rs.byClass, v[i:j]); len(es) > 0 {
								cand = append(cand, es)
							}
						}
						i = j
					}
				}
				if len(rs.byAttr) > 0 {
					if es := rs.byAttr[asciiLowerString(d.atomString(at.name))]; len(es) > 0 {
						cand = append(cand, es)
					}
				}
			}
		}
		if es := rs.byType[asciiLowerString(d.atomString(r.name))]; len(es) > 0 && applies {
			cand = append(cand, es)
		}
		if len(rs.other) > 0 && applies {
			cand = append(cand, rs.other)
		}
		s.cand = cand
		for _, es := range cand {
			for k := range es {
				e := &es[k]
				if e.r.starting && !s.startMode {
					continue
				}
				if stamp[e.r.idx] == gen {
					// Another item of the same rule matched already; keep the strongest.
					j := s.findMatched(base, e.r)
					if e.spec.Compare(s.matched[j].spec) > 0 {
						if ok, prox := s.tryItem(e, n, &last); ok {
							s.matched[j].spec, s.matched[j].prox = e.spec, prox
						}
					}
					continue
				}
				if ok, prox := s.tryItem(e, n, &last); ok {
					stamp[e.r.idx] = gen
					s.matched = append(s.matched, matchedRule{e.r, e.spec, prox})
				}
			}
		}
		if len(rs.cross) > 0 {
			s.matchCross(rs, n, nr, base, gen, stamp)
		}
		slices.SortFunc(s.matched[base:], func(a, b matchedRule) int { return cmp32(a.r.order, b.r.order) })
	}
	if s.over {
		// All of the page's rules or none: not those tried before the count ran out.
		s.matched = slices.DeleteFunc(s.matched, func(m matchedRule) bool { return m.r.set.origin != OriginUserAgent })
	}
}

// repeat is the selector last tried on the element being matched: rules in a
// row often have the same one, or an equal left part and subject.
type repeat struct {
	sel  *cCompound
	root int32
	ok   bool
}

// tryItem is itemMatches for the rules of one element, which answers a selector
// equal to the last one from last.
func (s *Styles) tryItem(e *entry, n Node, last *repeat) (bool, int32) {
	if c := e.r.sel.items[e.item]; e.r.scope == nil && len(e.r.cq) == 0 && len(c.comps) > 0 {
		if sel := c.comps[len(c.comps)-1].canon; sel != last.sel || e.r.set.root != last.root {
			ok, _ := s.itemMatches(e, n)
			*last = repeat{sel, e.r.set.root, ok}
		} else if s.limited(e.r) {
			s.spend(1)
			last.ok = last.ok && !s.over
		}
		return last.ok, noScope
	}
	return s.itemMatches(e, n)
}

// limited reports whether matching r counts towards MaxMatchSteps.
func (s *Styles) limited(r *rule) bool {
	return r.set.origin != OriginUserAgent && (s.eng.maxSteps > 0 || s.eng.cfg != nil && s.eng.cfg.cancel.Load() != nil)
}

func (s *Styles) spend(n int) {
	s.steps += n
	s.over = s.over || s.eng.maxSteps > 0 && s.steps > s.eng.maxSteps
	if !s.over && s.steps >= s.nextCancelCheck {
		s.nextCancelCheck = s.steps + cancelCheckSteps
		if ctx := s.cancelContext(); ctx != nil && ctx.Err() != nil {
			s.over, s.cancelled = true, ctx.Err()
		}
	}
}

// itemMatches tests one complex selector of a rule against n. For a rule in
// @scope it looks for the nearest scoping root that n is in scope of, and
// matches :scope as that root; the second result is its distance.
func (s *Styles) itemMatches(e *entry, n Node) (bool, int32) {
	var ok bool
	var prox int32
	if !s.limited(e.r) {
		ok, prox = s.itemMatchesSelector(e, n)
	} else if !s.over {
		before := s.matcher.m.work
		ok, prox = s.itemMatchesSelector(e, n)
		s.spend(1 + s.matcher.m.work - before)
		ok = ok && !s.over
	}
	if ok && len(e.r.cq) > 0 && (!s.containerQueriesMatch(e.r.cq, n, e.r.sel.items[e.item].pseudo != nil) || s.over && s.limited(e.r)) {
		return false, noScope
	}
	return ok, prox
}

func (s *Styles) itemMatchesSelector(e *entry, n Node) (bool, int32) {
	sc := e.r.scope
	if sc == nil {
		return s.matcher.matchItemTree(e.r.sel, int(e.item), n, e.r.set.root), noScope
	}
	d := s.doc
	hops := int32(0)
	// A rule from a shadow root also scopes to the host above the root: the
	// host is the scoping root of @scope (:host).
	up := func(a int32) int32 {
		p := d.nodes[a].parent
		if p >= 0 && p == e.r.set.root && d.nodes[p].kind == ShadowRootNode {
			return d.nodes[p].aux
		}
		return p
	}
	for a := n.id; a >= 0 && d.nodes[a].kind == ElementNode && hops <= maxScopeHops; a, hops = up(a), hops+1 {
		if !s.isScopeRoot(sc, a, e.r.set.root) {
			continue
		}
		if sc.end != nil && s.beyondLimit(sc, a, n.id) {
			continue
		}
		if s.matcher.matchItemScopedTree(e.r.sel, int(e.item), n, a, e.r.set.root) {
			return true, hops
		}
	}
	return false, noScope
}

// isScopeRoot reports whether a is a scoping root of sc. The start selector is
// matched as part of the tree whose sheet holds the rule, so a rule inside a
// shadow root can name its host with :host (CSS Scoping, section 3.1).
func (s *Styles) isScopeRoot(sc *scopeSpec, a, treeRoot int32) bool {
	if sc.start == nil {
		return a == sc.implicit
	}
	for i := range sc.start.items {
		if s.matcher.matchItemTree(sc.start, i, s.doc.h(a), treeRoot) {
			return true
		}
	}
	return false
}

// beyondLimit reports whether the element n, in the subtree of scoping root
// a, is a scoping limit or below one.
func (s *Styles) beyondLimit(sc *scopeSpec, a, n int32) bool {
	d := s.doc
	for x := n; x >= 0 && x != a && d.nodes[x].kind == ElementNode; x = d.nodes[x].parent {
		if s.matcher.matchItemScoped(sc.end, 0, s.doc.h(x), a) {
			return true
		}
		for i := 1; i < len(sc.end.items); i++ {
			if s.matcher.matchItemScoped(sc.end, i, s.doc.h(x), a) {
				return true
			}
		}
	}
	return false
}

func (s *Styles) findMatched(base int, r *rule) int {
	for j := base; j < len(s.matched); j++ {
		if s.matched[j].r == r {
			return j
		}
	}
	return base
}

// lookupFold finds the bucket for a class name, which the index files in lower case.
func lookupFold(m map[string][]entry, tok []byte) []entry {
	for _, c := range tok {
		if 'A' <= c && c <= 'Z' {
			return m[asciiLowerString(string(tok))]
		}
	}
	return m[string(tok)]
}

// inlineEntries adds the declarations of the element's style attribute.
func (e *engine) inlineEntries(n Node, out []sentry, ctxNormal, ctxImportant int32) []sentry {
	r := n.rec()
	var text string
	found := false
	for i := int32(0); i < int32(r.nattr); i++ {
		at := &n.doc.attrs[r.attr+i]
		if at.ns == NoNamespace && at.name == atom.Style {
			text, found = n.doc.str(at.value), true
			break
		}
	}
	if !found || strings.TrimSpace(text) == "" {
		return out
	}
	e.mu.Lock()
	ds, ok := e.inline[text]
	if !ok {
		ds = style.ParseInline(text)
		if f := e.cfg.filter; f != nil {
			ds = slices.DeleteFunc(ds, func(d *style.Declaration) bool { return !f(d.Name(), d.Text()) })
		}
		for _, d := range ds {
			d.Inline = true
			d.Group = groupOf(OriginAuthor, d.Important)
			d.Layer = e.author.unlayered(d.Important)
			d.LayerOrder = 1 << 30 // an element's style attribute is after every layer
		}
		e.inline[text] = ds
	}
	e.mu.Unlock()
	for _, d := range ds {
		ctx := ctxNormal
		if d.Important {
			ctx = ctxImportant
		}
		out = append(out, sentry{d, skey{d.Group, d.Layer, true, selector.Specificity{}, noScope, 0, ctx}})
	}
	return out
}

// hintEntries adds the declarations that presentational attributes stand for
// (HTML, "Rendering": the presentational hints). They are author-level, below
// every author rule, and have no specificity.
func (e *engine) hintEntries(n Node, out []sentry) []sentry {
	r := n.rec()
	if (r.ns != HTML && r.ns != SVG) || r.nattr == 0 {
		return out
	}
	hints(n, func(prop, val string) {
		key := prop + "\x00" + val
		e.mu.Lock()
		d, ok := e.hints[key]
		if !ok {
			if t, err := css.Tokenize(val, nil); err == nil {
				d, _ = style.NewDeclaration(prop, t, 0, len(t.Toks), false)
			}
			if d != nil {
				d.Hint = true
				d.Group, d.Layer, d.LayerOrder = groupAuthorNormal, -1, -1
			}
			e.hints[key] = d
		}
		e.mu.Unlock()
		if d != nil {
			out = append(out, sentry{d, skey{d.Group, d.Layer, false, selector.Specificity{}, noScope, -1, 0}})
		}
	})
	return out
}

// MatchedStyleDeclaration is one declaration of a [MatchedRule].
type MatchedStyleDeclaration struct {
	Name      string
	Value     string
	Important bool
}

// MatchedRule is a style rule that matched an element, with the part of the
// cascade it took part in.
type MatchedRule struct {
	// Origin of the sheet the rule is in.
	Origin Origin
	// Sheet is the index in [Styles.Sheets] of the sheet the rule is in.
	Sheet int
	// Selector is the rule's selector list as written (for a nested rule, as
	// written inside its parent).
	Selector string
	// Specificity is that of the selector of the list that matched.
	Specificity Specificity
	// Layer is the dotted name of the cascade layer the rule is in, empty when
	// unlayered; a layer without a name shows as an empty part.
	Layer string
	// Nested is true for a rule nested in another, and for the declarations
	// that follow a nested rule.
	Nested bool
	// Declarations are the rule's valid declarations in source order.
	Declarations []MatchedStyleDeclaration
	// Span is the byte range of the rule in its sheet's text.
	Span Span
}

// MatchedRules returns the style rules that match the element, from the weakest
// to the strongest by origin, layer, specificity and order of appearance
// (!important declarations reorder origins and layers, which this does not
// show). It leaves out the style attribute and presentational hints.
func (s *Styles) MatchedRules(n Node) []MatchedRule {
	if !s.ok() || n.doc != s.doc || n.Kind() != ElementNode {
		return nil
	}
	s.mu.Lock()
	s.matchRules(n)
	ms := slices.Clone(s.matched)
	s.mu.Unlock()
	slices.SortStableFunc(ms, func(a, b matchedRule) int {
		ka := skey{groupOf(a.r.set.origin, false), a.r.set.layerRank(a.r.layer, false), false, a.spec, a.prox, a.r.order, s.eng.ctxRank(a.r.set.tree, false)}
		kb := skey{groupOf(b.r.set.origin, false), b.r.set.layerRank(b.r.layer, false), false, b.spec, b.prox, b.r.order, s.eng.ctxRank(b.r.set.tree, false)}
		return cmpKey(&ka, &kb)
	})
	out := make([]MatchedRule, len(ms))
	for i, m := range ms {
		r := m.r
		mr := MatchedRule{
			Origin: r.set.origin, Sheet: int(r.sheet), Selector: r.text, Specificity: Specificity(m.spec),
			Layer: r.layer.path(), Nested: r.nested, Span: Span{r.span.Start, r.span.End},
		}
		for _, d := range r.decls {
			mr.Declarations = append(mr.Declarations, MatchedStyleDeclaration{d.Name(), d.Text(), d.Important})
		}
		out[i] = mr
	}
	return out
}

// computeFor builds the style of element id from its winning declarations
// under parent. A declaration that uses attr() reads the attributes of the
// element (of the originating element for a pseudo-element).
func (s *Styles) computeFor(id int32, parent *style.Style, decls []*style.Declaration, pseudo bool) *style.Style {
	attrs, cont, env := style.UsesAttr(decls), s.ctx.Containers != nil && style.UsesContainers(decls), style.UsesEnv(decls)
	sib := style.UsesSibling(decls)
	if !attrs && !cont && !env && !sib {
		return s.eng.table.Compute(parent, decls)
	}
	el := &style.Element{}
	if attrs {
		el.Attrs = s.doc.h(id).Get
	}
	if cont {
		el.Containers = s.containerFunc(id, pseudo)
	}
	if env {
		el.Env = s.environment()
	}
	if sib {
		s.eng.sibTree.Store(true)
		el.Siblings = func() (int, int) { return s.siblingPlace(id) }
	}
	return s.eng.table.ComputeElement(parent, decls, el)
}
