package onehtml

import "slices"

// carryState gives the styles under ctx when ctx differs from the receiver's
// context only in which elements are hovered, active, focused, open or in a
// media state. A change of such a state reaches the element whose state
// flipped and the elements a selector can see it from: those below it or
// after it when the selector combines the state with a descendant, child or
// sibling combinator, and those above it for :has(). Every other style is kept.
// A sheet that names no pseudo-class of a state pays nothing when that state
// changes. Anything wider than that (a change of media, of form overrides or
// of the target, containers, shadow trees) computes the styles afresh.
func (s *Styles) carryState(ctx StyleContext) *Styles {
	ns := newStyles(s.doc, ctx, s.eng)
	if s.eng.cq || s.eng.shadow || s.doc.slots != nil {
		return ns
	}
	a, b := ctx.withoutStates(), s.ctx.withoutStates()
	if !a.sameState(&b) {
		return ns
	}
	sens := s.eng.engineSens()
	ds := &dirtySet{d: s.doc, old: s.doc, sens: sens, sibTree: s.eng.sibTree.Load()}
	oldM, newM := s.freshMatcher(), ns.freshMatcher()
	flip := func(st InteractionState, ids []int32) {
		m := sens.state[st]
		if m == nil || ds.full {
			return
		}
		for _, id := range ids {
			ds.addSelf(id)
			r := *m
			if (r.sub || r.sib || r.sibAll) && !r.ungated {
				// The state reaches other elements through the compounds that
				// hold it, and only if one of them changed its truth here.
				changed := false
				for _, g := range r.gates {
					if oldM.compound(g, s.doc, id) != newM.compound(g, s.doc, id) {
						changed = true
						break
					}
				}
				if !changed {
					r.sub, r.sib, r.sibAll = false, false, false
				}
			}
			ds.reach(id, r)
			if ds.full {
				return
			}
		}
	}
	flip(StateHover, flipped(s.hover, ns.hover))
	flip(StateActive, flipped(s.active, ns.active))
	flip(StateFocusWithin, flipped(s.focusWithin, ns.focusWithin))
	flip(StatePopoverOpen, flipped(s.popover, ns.popover))
	flip(StateModal, flipped(s.modal, ns.modal))
	for st := StatePlaying; st <= StateAutofill; st++ {
		if st == StateVisited {
			// Only the visited style reads the visited links, and that one is
			// built afresh.
			continue
		}
		flip(st, flipped(s.host[st-StatePlaying], ns.host[st-StatePlaying]))
	}
	// :focus and :focus-visible read the focused element and how it got focus.
	o, n := s.focusID(), ns.focusID()
	if o != n {
		ids := make([]int32, 0, 2)
		for _, id := range []int32{o, n} {
			if id >= 0 {
				ids = append(ids, id)
			}
		}
		flip(StateFocus, ids)
		flip(StateFocusVisible, ids)
	} else if o >= 0 && s.ctx.FocusSource != ns.ctx.FocusSource {
		flip(StateFocusVisible, []int32{o})
	}
	if ds.full {
		return ns
	}
	s.carryStyles(ns, ds)
	return ns
}

// focusID is the focused element of the document, or -1.
func (s *Styles) focusID() int32 {
	if f := s.ctx.Focus; f.doc == s.doc && f.Kind() == ElementNode {
		return f.id
	}
	return -1
}

// flipped lists the elements in exactly one of two sets, in ascending order.
func flipped(a, b map[int32]bool) []int32 {
	var out []int32
	for id := range a {
		if !b[id] {
			out = append(out, id)
		}
	}
	for id := range b {
		if !a[id] {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// withoutStates is the context with the element states cleared: what is left
// is what a change of state cannot have touched.
func (c StyleContext) withoutStates() StyleContext {
	c.Focus, c.Hover, c.Active, c.FocusSource = Node{}, Node{}, Node{}, 0
	c.PopoverOpen, c.Modal, c.DisabledScrollButtons = nil, nil, nil
	c.Playing, c.Paused, c.Seeking, c.Buffering, c.Stalled, c.Muted, c.VolumeLocked = nil, nil, nil, nil, nil, nil, nil
	c.Open, c.TargetCurrent, c.Visited, c.Autofill = nil, nil, nil, nil
	return c
}

// freshMatcher is a matcher that answers as the styles do, for questions the
// styles' own matcher, which computing a style uses, should not be asked.
func (s *Styles) freshMatcher() *Matcher {
	return NewMatcher(s.matchOptions()...)
}

// compound reports whether the compiled compound matches element id.
func (mt *Matcher) compound(c *cCompound, d *Document, id int32) bool {
	mt.m.bind(d, &mt.cfg)
	return mt.m.compound(c, id)
}
