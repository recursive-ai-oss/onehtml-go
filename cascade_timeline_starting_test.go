package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// The scroll-driven animation shorthands expand to their longhands, with the
// equivalents Scroll-driven Animations 1 section 4.2 lists for animation-range.
func TestTimelineShorthandsExpand(t *testing.T) {
	for _, c := range []struct {
		decl string
		want map[string]string
	}{
		{"animation-range: entry 10% exit 90%", map[string]string{"animation-range-start": "entry 10%", "animation-range-end": "exit 90%"}},
		{"animation-range: entry", map[string]string{"animation-range-start": "entry 0%", "animation-range-end": "entry 100%"}},
		{"animation-range: entry exit", map[string]string{"animation-range-start": "entry 0%", "animation-range-end": "exit 100%"}},
		{"animation-range: 10%", map[string]string{"animation-range-start": "10%", "animation-range-end": "normal"}},
		{"animation-range: 10% 90%", map[string]string{"animation-range-start": "10%", "animation-range-end": "90%"}},
		{"animation-range: entry 10% 90%", map[string]string{"animation-range-start": "entry 10%", "animation-range-end": "90%"}},
		{"animation-range: cover, 1em 2em", map[string]string{"animation-range-start": "cover 0%, 16px", "animation-range-end": "cover 100%, 32px"}},
		{"scroll-timeline: --a x, --b", map[string]string{"scroll-timeline-name": "--a, --b", "scroll-timeline-axis": "x, block"}},
		{"view-timeline: --v inline 10px 20%", map[string]string{"view-timeline-name": "--v", "view-timeline-axis": "inline", "view-timeline-inset": "10px 20%"}},
		{"view-timeline: --v 5% y", map[string]string{"view-timeline-name": "--v", "view-timeline-axis": "y", "view-timeline-inset": "5%"}},
		{"view-timeline: --v", map[string]string{"view-timeline-name": "--v", "view-timeline-axis": "block", "view-timeline-inset": "auto"}},
		{"animation: a 1s linear scroll(root inline)", map[string]string{"animation-name": "a", "animation-timeline": "scroll(root inline)", "animation-range-start": "normal"}},
		{"animation: a 1s --tl", map[string]string{"animation-name": "a", "animation-duration": "1s", "animation-timeline": "--tl"}},
		{"animation: a 1s view(inline 3px)", map[string]string{"animation-timeline": "view(inline 3px)"}},
		{"animation: a 1s", map[string]string{"animation-timeline": "auto"}},
	} {
		doc, st := styled(t, `<div id=x style="animation-range-start: 5%; view-timeline-inset: 7px; `+c.decl+`"></div>`, onehtml.StyleContext{})
		cs := st.ComputedStyle(byID(t, doc, "x"))
		for p, want := range c.want {
			if got := cs.Get(p); got != want {
				t.Errorf("%s: %s = %q, want %q", c.decl, p, got, want)
			}
		}
	}
}

// The animation shorthand resets the timeline and the range, which are not
// part of what it names (Animations 2 section 3.9).
func TestAnimationShorthandResetsTimeline(t *testing.T) {
	doc, st := styled(t, `<div id=x style="animation-timeline: --t; animation-range: 10% 20%; animation: a 1s"></div>`, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "x"))
	for p, want := range map[string]string{"animation-timeline": "auto", "animation-range-start": "normal", "animation-range-end": "normal"} {
		if got := cs.Get(p); got != want {
			t.Errorf("%s = %q, want %q", p, got, want)
		}
	}
}

// Invalid values of the longhands are dropped, so an earlier valid
// declaration stays.
func TestTimelinePropertiesRejectInvalid(t *testing.T) {
	for _, c := range []struct{ decl, prop, want string }{
		{"animation-range-start: foo bar baz", "animation-range-start", "normal"},
		{"animation-range-end: cover 1", "animation-range-end", "normal"},
		{"animation-range-start: entry 10px, 20%", "animation-range-start", "entry 10px, 20%"},
		{"scroll-timeline-name: foo", "scroll-timeline-name", "none"},
		{"scroll-timeline-name: --a, --b", "scroll-timeline-name", "--a, --b"},
		{"scroll-timeline-axis: foo", "scroll-timeline-axis", "block"},
		{"view-timeline-inset: 1px 2px 3px", "view-timeline-inset", "auto"},
		{"view-timeline-inset: 1px 2px, auto", "view-timeline-inset", "1px 2px, auto"},
		{"timeline-scope: foo", "timeline-scope", "none"},
		{"timeline-scope: none, --a", "timeline-scope", "none"},
		{"timeline-scope: --a, --b", "timeline-scope", "--a, --b"},
		{"timeline-scope: all", "timeline-scope", "all"},
		{"animation-timeline: foo(1)", "animation-timeline", "auto"},
		{"animation-timeline: view(foo)", "animation-timeline", "auto"},
		{"animation-timeline: scroll(root inline), --x, auto", "animation-timeline", "scroll(root inline), --x, auto"},
		{"view-transition-name: a b", "view-transition-name", "none"},
		{"view-transition-name: auto", "view-transition-name", "none"},
		{"view-transition-name: match-element", "view-transition-name", "match-element"},
		{"view-transition-name: hero", "view-transition-name", "hero"},
		{"view-transition-class: card wide", "view-transition-class", "card wide"},
		{"view-transition-class: none card", "view-transition-class", "none"},
		{"transition-behavior: foo", "transition-behavior", "normal"},
		{"transition-behavior: allow-discrete, normal", "transition-behavior", "allow-discrete, normal"},
		{"overlay: auto", "overlay", "auto"},
		{"overlay: foo", "overlay", "none"},
		{"content-visibility: auto", "content-visibility", "auto"},
		{"content-visibility: foo", "content-visibility", "visible"},
	} {
		doc, st := styled(t, `<div id=x style="`+c.decl+`"></div>`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.decl, c.prop, got, c.want)
		}
	}
}

// The transition shorthand carries transition-behavior (Transitions 2 section 3.2).
func TestTransitionShorthandBehavior(t *testing.T) {
	doc, st := styled(t, `<div id=x style="transition: opacity 1s allow-discrete, display 1s"></div>`, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("transition-behavior"); got != "allow-discrete, normal" {
		t.Errorf("transition-behavior = %q", got)
	}
}

// Rules in @starting-style apply to the starting style only (Transitions 2
// section 3.3), cascade in order of appearance with the other rules, and
// work nested in a style rule and inside @media and @supports.
func TestStartingStyle(t *testing.T) {
	const src = `<style>
#a { opacity: 1; color: green }
@starting-style { #a { opacity: 0 } }
#b { opacity: 1; @starting-style { opacity: 0.25 } }
@media (min-width: 1px) { @starting-style { #c { opacity: 0.5 } } }
@supports (display: grid) { @starting-style { #c { color: red } } }
@starting-style { #d { opacity: 0.1 } }
#d { opacity: 0.9 }
#e { opacity: 0.6 }
@starting-style { #e { color: blue } }
</style>
<div id=a></div><div id=b></div><div id=c></div><div id=d></div>
<div id=e style="opacity:0.3"><span id=f></span></div>`
	doc, st := styled(t, src, onehtml.StyleContext{})
	for _, c := range []struct{ id, prop, normal, starting string }{
		{"a", "opacity", "1", "0"},
		{"a", "color", "rgb(0, 128, 0)", "rgb(0, 128, 0)"},
		{"b", "opacity", "1", "0.25"},
		{"c", "opacity", "1", "0.5"},
		{"c", "color", "rgb(0, 0, 0)", "rgb(255, 0, 0)"},
		{"d", "opacity", "0.9", "0.9"}, // the later normal rule wins over the earlier starting one
		{"e", "opacity", "0.3", "0.3"},
		{"e", "color", "rgb(0, 0, 0)", "rgb(0, 0, 255)"},
		{"f", "color", "rgb(0, 0, 0)", "rgb(0, 0, 0)"}, // inherits the parent's after-change style
	} {
		n := byID(t, doc, c.id)
		if got := st.ComputedStyle(n).Get(c.prop); got != c.normal {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.normal)
		}
		if got := st.StartingStyle(n).Get(c.prop); got != c.starting {
			t.Errorf("#%s starting %s = %q, want %q", c.id, c.prop, got, c.starting)
		}
	}
	if st.StartingStyle(onehtml.Node{}) != nil {
		t.Error("StartingStyle of no node is not nil")
	}
}

// The view transition pseudo-elements take rules by name and class, and
// inherit down their tree (View Transitions 1 section 3.2, 2 section 3.2.1).
func TestViewTransitionPseudoStyles(t *testing.T) {
	const src = `<style>
:root::view-transition { background-color: red; color: green }
::view-transition-group(*) { animation-duration: 2s }
::view-transition-group(hero) { animation-duration: 3s }
::view-transition-group(*.card) { opacity: 0.5 }
::view-transition-group(hero.card.wide) { z-index: 7 }
::view-transition-group(.wide) { order: 4 }
::view-transition-image-pair(hero) { isolation: isolate; mix-blend-mode: multiply }
::view-transition-old(hero) { object-fit: cover }
::view-transition-new(*) { object-fit: fill }
::view-transition-old(other) { object-fit: contain }
</style><div id=x></div>`
	doc, st := styled(t, src, onehtml.StyleContext{})
	root, _ := doc.SelectFirst(":root")
	get := func(kind, prop string) string {
		cs := st.PseudoStyle(root, kind)
		if cs == nil {
			return "<nil>"
		}
		return cs.Get(prop)
	}
	for _, c := range []struct{ kind, prop, want string }{
		{"view-transition", "background-color", "rgb(255, 0, 0)"},
		{"view-transition-group(hero)", "animation-duration", "3s"},
		{"view-transition-group(other)", "animation-duration", "2s"},
		{"view-transition-group(hero)", "opacity", "1"},
		{"view-transition-group(hero.card)", "opacity", "0.5"},
		{"view-transition-group(other.card)", "opacity", "0.5"},
		{"view-transition-group(hero.card)", "z-index", "auto"},
		{"view-transition-group(hero.card.wide)", "z-index", "7"},
		{"view-transition-group(hero.wide)", "order", "4"},
		{"view-transition-group(hero)", "order", "0"},
		{"view-transition-group(hero)", "color", "rgb(0, 128, 0)"}, // inherited through ::view-transition
		{"view-transition-image-pair(hero)", "mix-blend-mode", "multiply"},
		{"view-transition-old(hero)", "object-fit", "cover"},
		{"view-transition-old(hero)", "mix-blend-mode", "normal"}, // not inherited
		{"view-transition-old(hero)", "color", "rgb(0, 128, 0)"},
		{"view-transition-old(other)", "object-fit", "contain"},
		{"view-transition-new(hero)", "object-fit", "fill"},
		{"view-transition-new(other)", "object-fit", "fill"},
		{"view-transition-new(hero)", "isolation", "auto"},
	} {
		if got := get(c.kind, c.prop); got != c.want {
			t.Errorf("::%s %s = %q, want %q", c.kind, c.prop, got, c.want)
		}
	}
	if st.PseudoStyle(byID(t, doc, "x"), "view-transition") != nil {
		t.Error("a view transition pseudo-element of a non-root element has a style")
	}
	if st.PseudoStyle(root, "view-transition-group()") != nil || st.PseudoStyle(root, "view-transition-group") != nil {
		t.Error("a named pseudo-element without a name has a style")
	}
}

// Specificity of a named view transition pseudo-element: the name counts as a
// type selector, * as nothing, each class as a class.
func TestViewTransitionSpecificity(t *testing.T) {
	const src = `<style>
::view-transition-group(*) { opacity: 0.1 }
::view-transition-group(hero) { opacity: 0.2 }
::view-transition-group(*.a) { opacity: 0.3 }
::view-transition-group(hero) { opacity: 0.4 }
::view-transition-group(*) { opacity: 0.5 }
</style>`
	doc, st := styled(t, src, onehtml.StyleContext{})
	root, _ := doc.SelectFirst(":root")
	if got := st.PseudoStyle(root, "view-transition-group(hero.a)").Get("opacity"); got != "0.3" {
		t.Errorf("class beats a name: opacity = %q, want 0.3", got)
	}
	if got := st.PseudoStyle(root, "view-transition-group(hero)").Get("opacity"); got != "0.4" {
		t.Errorf("name beats *: opacity = %q, want 0.4", got)
	}
}

// :active-view-transition and :active-view-transition-type() read the state
// the consumer sets, and match the root element only (View Transitions 2).
func TestActiveViewTransition(t *testing.T) {
	const src = `<style>
:root { color: red }
:root:active-view-transition { color: green }
:root:active-view-transition-type(slide, fade) { background-color: blue }
:active-view-transition-type(slide) #x { opacity: 0.5 }
#x:active-view-transition { opacity: 0.1 }
</style><div id=x></div>`
	for _, c := range []struct {
		ctx          onehtml.StyleContext
		color, bg, o string
	}{
		{onehtml.StyleContext{}, "rgb(255, 0, 0)", "rgba(0, 0, 0, 0)", "1"},
		{onehtml.StyleContext{ViewTransition: true}, "rgb(0, 128, 0)", "rgba(0, 0, 0, 0)", "1"},
		{onehtml.StyleContext{ViewTransition: true, Lists: &onehtml.ContextLists{ViewTransitionTypes: []string{"fade"}}}, "rgb(0, 128, 0)", "rgb(0, 0, 255)", "1"},
		{onehtml.StyleContext{ViewTransition: true, Lists: &onehtml.ContextLists{ViewTransitionTypes: []string{"slide"}}}, "rgb(0, 128, 0)", "rgb(0, 0, 255)", "0.5"},
		{onehtml.StyleContext{ViewTransition: true, Lists: &onehtml.ContextLists{ViewTransitionTypes: []string{"Slide"}}}, "rgb(0, 128, 0)", "rgba(0, 0, 0, 0)", "1"},
	} {
		doc, st := styled(t, src, c.ctx)
		root, _ := doc.SelectFirst(":root")
		cs := st.ComputedStyle(root)
		if cs.Get("color") != c.color || cs.Get("background-color") != c.bg || st.ComputedStyle(byID(t, doc, "x")).Get("opacity") != c.o {
			t.Errorf("%+v: color %q background %q x opacity %q", c.ctx, cs.Get("color"), cs.Get("background-color"), st.ComputedStyle(byID(t, doc, "x")).Get("opacity"))
		}
	}
	if _, err := onehtml.CompileSelector(":active-view-transition-type()"); err == nil {
		t.Error(":active-view-transition-type() with no types parsed")
	}
}
