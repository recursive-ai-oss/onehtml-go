package onehtml

import (
	"maps"
	"slices"
)

// ContextLists is the part of a [StyleContext] that is lists and maps,
// reached through [StyleContext].Lists. The zero value lists nothing. Every
// node belongs to the document being styled; any other is ignored.
//
// Set a context up with a literal, or change the lists and hand the context
// over again:
//
//	lists := &onehtml.ContextLists{Modal: []onehtml.Node{dialog}}
//	styles := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Lists: lists}))
//	lists.Modal = nil
//	styles = styles.WithContext(onehtml.StyleContext{Lists: lists})
type ContextLists struct {
	// SystemColors replaces system colors: it maps a keyword of CSS Color 4
	// section 6.2 ("Canvas", "CanvasText", "AccentColor", "Highlight", and so
	// on, in any letter case) to a CSS colour such as "#202124" or
	// "rgb(32 33 36)". Colours that do not parse and keywords that are not
	// system colors are ignored. A deprecated keyword ("Window", "ButtonShadow")
	// follows the keyword it stands for unless it has its own entry. Without
	// entries the built-in palette applies, or in forced colors mode the
	// emulation palettes of CSS Color Adjust 1 section 5.2, for the light or
	// dark scheme as [StyleContext.DarkScheme] says.
	SystemColors map[string]string
	// PopoverOpen lists the popovers in the showing state. Each matches
	// :popover-open, and the UA sheet shows it instead of hiding it (HTML
	// Standard 6.12). Elements without a popover attribute never match.
	PopoverOpen []Node
	// Modal lists the elements in the top layer with the modal flag, such as
	// a dialog opened with showModal(). Each matches :modal and gets the
	// fixed, centred modal dialog rules of the UA sheet.
	Modal []Node
	// Playing, Paused, Seeking, Buffering, Stalled, Muted and VolumeLocked
	// list the audio and video elements in each media state; each matches the
	// pseudo-class of the same name (Selectors 4 section 11.3). A media
	// element can be in several at once (paused and muted). Elements that are
	// not audio or video never match.
	Playing, Paused, Seeking, Buffering, Stalled, Muted, VolumeLocked []Node
	// Open lists the elements the host says are open: select and input
	// elements whose picker is showing (only inputs of a type with a picker,
	// date, time, datetime-local, month, week and color, can be open), and
	// details and dialog elements, which are also open by their open
	// attribute. Each matches :open and the rest of them :closed.
	Open []Node
	// TargetCurrent lists the elements that are the active scroll target of
	// their scroll marker group, one per group. Each matches :target-current,
	// and so does its ::scroll-marker (CSS Overflow 5 section 3.3).
	TargetCurrent []Node
	// Visited lists the links the user has visited. [Styles.ComputedStyle] and
	// the selector APIs answer as if none were: HTML and Selectors 4 forbid a
	// page to tell, so every link is :link there. [Styles.VisitedStyle] gives
	// the style a visited link paints with, in which :visited matches these
	// links and :link the others.
	Visited []Node
	// Autofill lists the input, textarea and select elements the browser has
	// filled in. Each matches :autofill (and :-webkit-autofill), and the user
	// agent sheet gives it the autofill look (HTML Standard, "Rendering").
	// Other elements never match.
	Autofill []Node
	// DisabledScrollButtons names the scroll buttons that cannot scroll: the
	// ::scroll-button() of an element in a direction its scroll container has
	// no room to scroll (CSS Overflow 5 section 3.4). A button of the list
	// matches :disabled and every other :enabled, which is the default.
	DisabledScrollButtons []ScrollButton
	// FormAssociated lists the custom elements the host has defined as
	// form-associated (HTML 4.13.7 formAssociated). They are labelable
	// elements like input: a label's for attribute or first labelable
	// descendant can name them, so hovering or pressing the label matches
	// :hover and :active on them too, and the accessibility tree names them
	// from their labels. Only elements with a valid custom element name count.
	FormAssociated []Node
	// ViewTransitionTypes are the types of the running view transition,
	// which :active-view-transition-type() matches while
	// [StyleContext.ViewTransition] is set.
	ViewTransitionTypes []string
	// Environment gives the values env() reads (CSS Environment Variables 1):
	// a variable name to the CSS text it stands for, such as
	// "safe-area-inset-top": "44px". The user agent's variables keep their
	// initial values (see [EnvironmentDefaults]) unless set here; any other
	// name, including a custom one starting with "--", is defined by its entry.
	// Names are case-sensitive; the indices of an indexed variable follow the
	// name after single spaces ("viewport-segment-width 0 0"). An entry whose
	// value is not a <declaration-value>, or holds var(), env() or another
	// substitution, is ignored. Media queries and container queries do not read
	// it. [Styles.WithEnvironment] changes it and restyles only what read it.
	Environment map[string]string
}

// noLists stands for a nil ContextLists where one is only read.
var noLists ContextLists

// lists returns c.Lists, or empty lists when it is nil. The result is not to
// be written to.
func (c *StyleContext) lists() *ContextLists {
	if c.Lists == nil {
		return &noLists
	}
	return c.Lists
}

// nodeLists points at every list of plain nodes in l.
func (l *ContextLists) nodeLists() [14]*[]Node {
	return [...]*[]Node{&l.PopoverOpen, &l.Modal, &l.Playing, &l.Paused, &l.Seeking, &l.Buffering, &l.Stalled,
		&l.Muted, &l.VolumeLocked, &l.Open, &l.TargetCurrent, &l.Visited, &l.Autofill, &l.FormAssociated}
}

// clone returns a copy of l that shares no memory with it, or nil when l
// lists nothing. The node lists share one array, so a copy costs the same few
// allocations however many of them are in use.
func (l *ContextLists) clone() *ContextLists {
	if l == nil {
		return nil
	}
	c := *l
	lists := c.nodeLists()
	n := 0
	for _, p := range lists {
		n += len(*p)
	}
	if n == 0 && len(c.SystemColors) == 0 && len(c.Environment) == 0 &&
		len(c.DisabledScrollButtons) == 0 && len(c.ViewTransitionTypes) == 0 {
		return nil
	}
	var all []Node
	if n > 0 {
		all = make([]Node, 0, n)
	}
	keep := func(p *[]Node) {
		if len(*p) == 0 {
			*p = nil
			return
		}
		from := len(all)
		all = append(all, *p...)
		*p = all[from:len(all):len(all)]
	}
	for _, p := range lists {
		keep(p)
	}
	c.SystemColors = maps.Clone(c.SystemColors)
	c.Environment = maps.Clone(c.Environment)
	c.DisabledScrollButtons = slices.Clone(c.DisabledScrollButtons)
	c.ViewTransitionTypes = slices.Clone(c.ViewTransitionTypes)
	return &c
}
