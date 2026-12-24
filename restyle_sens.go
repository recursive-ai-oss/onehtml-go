package onehtml

import (
	"slices"

	"recursiveai.org/go/onehtml/internal/selector"
)

// What a style rule can notice. Restyling after an edit has to find every
// element whose rule matching the edit can change, and no more. The rules say
// which class names, ids and attributes their selectors read and where in the
// selector they read them: on the element the selector styles, on an
// ancestor of it, on a preceding sibling, or inside :has(). That decides how
// far from an edited element a change can reach.

// chain says what lies between a compound selector and the element the whole
// selector styles: a descendant or child combinator puts the compound on an
// ancestor, a sibling combinator on a preceding sibling.
type chain struct{ sub, sib bool }

// mention is where a class name, id or attribute is read.
type mention struct {
	sub, sib bool // on an ancestor / on a preceding sibling of the styled element
	sibAll   bool // inside the "of S" of :nth-child(): any sibling is affected
	has      bool // inside :has(): the elements :has() is on are affected

	// A state mention reaches elements around the one whose state flipped only
	// when the compound that holds the pseudo-class changes its truth for that
	// element: gates are those compounds, and ungated says some mention could
	// not be tied to one.
	gates   []*cCompound
	ungated bool
}

// structure is where a structural pseudo-class is used.
type structure struct {
	on, sub, sib bool

	// A compound that names an element type can only be true of elements of
	// that type, so a change of position matters only to those. names holds
	// the lower-cased type names read so far; anyName says some compound
	// names none.
	names   map[string]struct{}
	anyName bool
}

func (s *structure) add(c chain) {
	s.on = true
	s.sub = s.sub || c.sub
	s.sib = s.sib || c.sib
}

// addNamed is add for a compound with the given type name, empty for none.
func (s *structure) addNamed(c chain, name string) {
	s.add(c)
	if name == "" {
		s.anyName = true
		return
	}
	if s.names == nil {
		s.names = map[string]struct{}{}
	}
	s.names[name] = struct{}{}
}

// reads reports whether an element of snapshot d can be told apart by its
// place: some compound that reads positions can be true of it.
func (s *structure) reads(d *Document, id int32) bool {
	if id < 0 || d.nodes[id].kind != ElementNode {
		return false
	}
	if s.anyName {
		return true
	}
	_, ok := s.names[asciiLowerString(d.atomString(d.nodes[id].name))]
	return ok
}

// sensitivity is what every rule of an engine reads.
type sensitivity struct {
	class, id, attr map[string]*mention

	nth      structure // :nth-*, and the -of-type pseudo-classes
	firstEnd structure // :first-child, :last-child, :only-child
	empty    structure // :empty
	sibAdj   structure // the + combinator (sub: a descendant combinator lies to its right)
	sibGen   structure // the ~ combinator

	// state is where each interaction state (hover, focus, an open popover and
	// so on) is read, by state; nil when no rule reads it. A change of the state
	// of an element reaches what the mention says around it.
	state [numStateKinds]*mention

	usesHas     bool
	hasSibling  bool // a sibling combinator inside :has()
	hasOuter    bool // a :has() on a compound that is not the styled element
	usesDir     bool // :dir() reads the text of dir=auto elements
	usesFieldse bool // :enabled and :disabled read the first legend of a fieldset
	fullAny     bool // a pseudo-class whose state reaches too far to follow
}

// numStateKinds bounds the interaction states a selector can read.
const numStateKinds = int(StateAutofill) + 1

type analyzer struct {
	s      *sensitivity
	cname  string // type name of the compound being read, empty for none
	sibAll int

	// items are the compiled selectors of the rule being read, which the
	// parsed ones of the top level list match one for one. depth counts the
	// lists being read, gate is the compiled top level compound being read
	// (nil when it cannot be named), and ungate counts the nested selectors
	// whose combinators put the state on other elements than that compound's.
	items  []*cComplex
	depth  int
	gate   *cCompound
	ungate int

	// sizes and seen keep the lists that nested rules share from being read
	// once for every path that leads to them.
	sizes map[*selector.List]int
	seen  map[seenList]bool
}

type seenList struct {
	l             *selector.List
	run           chain
	inHas, sibAll bool
}

// sharedSize is the size above which a nested list is read once for each
// position it is met in, its states taken as ungated.
const sharedSize = 64

// size counts the simple selectors of l and of its arguments, up to just over
// sharedSize.
func (a *analyzer) size(l *selector.List) int {
	if n, ok := a.sizes[l]; ok {
		return n
	}
	n := 0
	for i := range l.Items {
		for _, c := range l.Items[i].Compounds {
			for j := range c.Simples {
				n++
				if sub := c.Simples[j].Sub; sub != nil {
					n += a.size(sub)
				}
				n = min(n, sharedSize+1)
			}
		}
	}
	if a.sizes == nil {
		a.sizes = map[*selector.List]int{}
	}
	a.sizes[l] = n
	return n
}

func newSensitivity(sets []*ruleSet) *sensitivity {
	s := &sensitivity{class: map[string]*mention{}, id: map[string]*mention{}, attr: map[string]*mention{}}
	a := &analyzer{s: s}
	for _, rs := range sets {
		for _, r := range rs.rules {
			if r.sel != nil && r.sel.list != nil {
				a.items = r.sel.items
				a.list(r.sel.list, chain{}, false)
				a.items = nil
			}
			if sc := r.scope; sc != nil {
				// The scoping root and limit decide which elements the rule
				// reaches, and every element it reaches is below the root.
				if sc.start != nil && sc.start.list != nil {
					a.list(sc.start.list, chain{sub: true}, false)
				}
				if sc.end != nil && sc.end.list != nil {
					a.list(sc.end.list, chain{sub: true}, false)
				}
			}
		}
	}
	return s
}

func (a *analyzer) list(l *selector.List, outer chain, inHas bool) {
	top := a.depth == 0
	if !top && a.size(l) > sharedSize {
		k := seenList{l, outer, inHas, a.sibAll > 0}
		if a.seen[k] {
			return
		}
		if a.seen == nil {
			a.seen = map[seenList]bool{}
		}
		a.seen[k] = true
		a.ungate++
		defer func() { a.ungate-- }()
	}
	a.depth++
	defer func() { a.depth-- }()
	for i := range l.Items {
		c := &l.Items[i]
		if c.Invalid {
			continue
		}
		var cx *cComplex
		if top && i < len(a.items) && a.items[i] != nil && len(a.items[i].comps) == len(c.Compounds) &&
			!a.items[i].scoped && !a.items[i].never {
			cx = a.items[i]
		}
		nested := !top && len(c.Compounds) > 1
		if nested {
			a.ungate++
		}
		run := outer
		for j := len(c.Compounds) - 1; j >= 0; j-- {
			cp := &c.Compounds[j]
			if top {
				a.gate = nil
				if cx != nil {
					a.gate = &cx.comps[j]
				}
			}
			a.compound(cp, run, inHas)
			switch cp.Comb {
			case selector.CombDescendant, selector.CombChild:
				run.sub = true
			case selector.CombNextSibling:
				if inHas {
					a.s.hasSibling = true
				} else {
					a.s.sibAdj.add(run)
				}
				run.sib = true
			case selector.CombSubsequentSibling:
				if inHas {
					a.s.hasSibling = true
				} else {
					a.s.sibGen.add(run)
				}
				run.sib = true
			}
		}
		if nested {
			a.ungate--
		}
	}
}

func (a *analyzer) compound(cp *selector.Compound, run chain, inHas bool) {
	saved := a.cname
	a.cname = ""
	for i := range cp.Simples {
		if sp := &cp.Simples[i]; sp.Kind == selector.KindType && sp.Name != "" {
			a.cname = asciiLowerString(sp.Name)
			break
		}
	}
	defer func() { a.cname = saved }()
	for i := range cp.Simples {
		sp := &cp.Simples[i]
		switch sp.Kind {
		case selector.KindClass:
			a.mention(a.s.class, asciiLowerString(sp.Name), run, inHas)
		case selector.KindID:
			a.mention(a.s.id, asciiLowerString(sp.Name), run, inHas)
		case selector.KindAttribute:
			a.mention(a.s.attr, asciiLowerString(sp.Name), run, inHas)
		case selector.KindPseudoClass:
			a.pseudo(sp, run, inHas)
		}
	}
}

func (a *analyzer) mention(m map[string]*mention, key string, run chain, inHas bool) {
	mm := m[key]
	if mm == nil {
		mm = &mention{}
		m[key] = mm
	}
	a.note(mm, run, inHas)
}

// state records a selector that reads an interaction state.
func (a *analyzer) state(st InteractionState, run chain, inHas bool) {
	mm := a.s.state[st]
	if mm == nil {
		mm = &mention{}
		a.s.state[st] = mm
	}
	a.note(mm, run, inHas)
	if inHas || !(run.sub || run.sib || a.sibAll > 0) {
		return
	}
	if a.gate == nil || a.ungate > 0 || a.sibAll > 0 {
		mm.ungated = true
	} else if !slices.Contains(mm.gates, a.gate) {
		mm.gates = append(mm.gates, a.gate)
	}
}

func (a *analyzer) note(mm *mention, run chain, inHas bool) {
	switch {
	case inHas:
		mm.has = true
	default:
		mm.sub = mm.sub || run.sub
		mm.sib = mm.sib || run.sib
	}
	if a.sibAll > 0 {
		mm.sibAll = true
		mm.sub = mm.sub || run.sub
	}
}

// implicit records an attribute a pseudo-class reads besides the element's
// own: sub for the ancestors', sibAll for the siblings'.
func (a *analyzer) implicit(name string, run chain, inHas, sub, sibAll bool) {
	r := run
	r.sub = r.sub || sub
	if sibAll {
		a.sibAll++
	}
	a.mention(a.s.attr, name, r, inHas)
	if sibAll {
		a.sibAll--
	}
}

func (a *analyzer) pseudo(sp *selector.Simple, run chain, inHas bool) {
	s := a.s
	switch sp.Class {
	case selector.PseudoIs, selector.PseudoWhere, selector.PseudoNot:
		if sp.Sub != nil {
			a.list(sp.Sub, run, inHas)
		}
	case selector.PseudoHas:
		s.usesHas = true
		if run.sub || run.sib || inHas {
			s.hasOuter = true
		}
		if sp.Sub != nil {
			a.list(sp.Sub, run, true)
		}
	case selector.PseudoNthChild, selector.PseudoNthLastChild:
		s.nth.addNamed(run, a.cname)
		if sp.Sub != nil {
			a.sibAll++
			a.list(sp.Sub, run, inHas)
			a.sibAll--
		}
	case selector.PseudoNthOfType, selector.PseudoNthLastOfType, selector.PseudoFirstOfType,
		selector.PseudoLastOfType, selector.PseudoOnlyOfType, selector.PseudoNthCol, selector.PseudoNthLastCol:
		s.nth.addNamed(run, a.cname)
	case selector.PseudoFirstChild, selector.PseudoLastChild, selector.PseudoOnlyChild:
		s.firstEnd.addNamed(run, a.cname)
	case selector.PseudoEmpty:
		s.empty.add(run)
	case selector.PseudoHover:
		a.state(StateHover, run, inHas)
	case selector.PseudoActive:
		a.state(StateActive, run, inHas)
	case selector.PseudoFocus:
		a.state(StateFocus, run, inHas)
	case selector.PseudoFocusVisible:
		a.state(StateFocusVisible, run, inHas)
	case selector.PseudoFocusWithin:
		a.state(StateFocusWithin, run, inHas)
	case selector.PseudoPopoverOpen:
		a.state(StatePopoverOpen, run, inHas)
		a.implicit("popover", run, inHas, false, false)
	case selector.PseudoModal:
		a.state(StateModal, run, inHas)
	case selector.PseudoOpen, selector.PseudoClosed:
		a.state(StateOpen, run, inHas)
		a.implicit("open", run, inHas, false, false)
	case selector.PseudoTargetCurrent:
		a.state(StateTargetCurrent, run, inHas)
	case selector.PseudoAutofill:
		a.state(StateAutofill, run, inHas)
	case selector.PseudoPlaying:
		a.state(StatePlaying, run, inHas)
	case selector.PseudoPaused:
		a.state(StatePaused, run, inHas)
	case selector.PseudoSeeking:
		a.state(StateSeeking, run, inHas)
	case selector.PseudoBuffering:
		a.state(StateBuffering, run, inHas)
	case selector.PseudoStalled:
		a.state(StateStalled, run, inHas)
	case selector.PseudoMuted:
		a.state(StateMuted, run, inHas)
	case selector.PseudoVolumeLocked:
		a.state(StateVolumeLocked, run, inHas)
	case selector.PseudoEnabled, selector.PseudoDisabled:
		s.usesFieldse = true
		a.implicit("disabled", run, inHas, true, false)
	case selector.PseudoBorderAttr:
		a.implicit("border", run, inHas, false, false)
	case selector.PseudoZeroSize:
		a.implicit("size", run, inHas, false, false)
	case selector.PseudoListBox:
		a.implicit("multiple", run, inHas, false, false)
		a.implicit("size", run, inHas, false, false)
	case selector.PseudoLang:
		a.implicit("lang", run, inHas, true, false)
	case selector.PseudoDir:
		s.usesDir = true
		a.implicit("dir", run, inHas, true, false)
	case selector.PseudoReadOnly, selector.PseudoReadWrite:
		a.implicit("contenteditable", run, inHas, true, false)
		a.implicit("readonly", run, inHas, false, false)
		a.implicit("disabled", run, inHas, true, false)
	case selector.PseudoChecked:
		a.implicit("checked", run, inHas, false, true)
		a.implicit("selected", run, inHas, false, true)
	case selector.PseudoCurrent:
		// Bare, it only ever speaks of a ::search-text, which no element style
		// caches; with arguments it names elements by the playing timeline.
		if sp.Sub != nil {
			s.fullAny = true
		}
	case selector.PseudoValid, selector.PseudoInvalid, selector.PseudoUserValid, selector.PseudoUserInvalid,
		selector.PseudoDefault, selector.PseudoIndeterminate, selector.PseudoTargetWithin,
		selector.PseudoState, selector.PseudoActiveViewTransition, selector.PseudoActiveViewTransitionType:
		s.fullAny = true
	}
}

// engineSens returns the engine's sensitivity, built on first use.
func (e *engine) engineSens() *sensitivity {
	e.sensOnce.Do(func() { e.sens = newSensitivity(e.sets) })
	return e.sens
}
