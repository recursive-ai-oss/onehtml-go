package style

import (
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
)

// Grammars of the properties of Scroll-driven Animations 1 (animation-timeline,
// animation-range-start and -end, the scroll-timeline and view-timeline
// longhands and shorthands, timeline-scope), of View Transitions 1 and 2
// (view-transition-name and -class) and of transition-behavior (Transitions 2
// section 3.2). Like the other list-valued properties their computed value is
// the value's tokens, with lengths resolved to px.

// timelineKind says which grammar a hTimeline property has.
type timelineKind string

const (
	tlRangeStart timelineKind = "range-start" // [ normal | <length-percentage> | <timeline-range-name> <length-percentage>? ]#
	tlRangeEnd   timelineKind = "range-end"   // the same list
	tlName       timelineKind = "name"        // [ none | <dashed-ident> ]#
	tlAxis       timelineKind = "axis"        // [ block | inline | x | y ]#
	tlInset      timelineKind = "inset"       // [ [ auto | <length-percentage> ]{1,2} ]#
	tlScope      timelineKind = "scope"       // none | all | <dashed-ident>#
	tlTimeline   timelineKind = "timeline"    // [ auto | none | <dashed-ident> | scroll() | view() ]#
	tlVTName     timelineKind = "vt-name"     // none | match-element | <custom-ident>
	tlVTClass    timelineKind = "vt-class"    // none | <custom-ident>+
	tlBehavior   timelineKind = "behavior"    // [ normal | allow-discrete ]#
)

const rangeNames = "cover contain entry exit entry-crossing exit-crossing"

// identText is the identifier at token i, serialized with the escapes that
// make it read back as the same identifier (CSSOM, serialize an identifier).
func identText(t *css.Tokens, i int) string { return string(css.AppendIdent(nil, t.Value(i))) }

func isDashedIdent(s string) bool { return len(s) > 2 && s[0] == '-' && s[1] == '-' }

// timelineValue validates and serializes a value of the property's grammar.
func (s *Style) timelineValue(k timelineKind, v value) (string, bool) {
	t := v.t
	switch k {
	case tlScope:
		return s.scopeValue(v)
	case tlVTName:
		c := v.cursor()
		c.ws()
		if c.kind() != css.Ident {
			return "", false
		}
		id := identText(t, c.i)
		c.i++
		if !c.done() {
			return "", false
		}
		low := asciiLower(id)
		switch {
		case low == "none" || low == "match-element":
			return low, true
		case isCSSWide(low) || low == "auto":
			return "", false
		}
		return id, true
	case tlVTClass:
		var parts []string
		for _, r := range components(v) {
			if t.Kind(r[0]) != css.Ident {
				return "", false
			}
			id := identText(t, r[0])
			if low := asciiLower(id); isCSSWide(low) || low == "none" {
				if len(components(v)) == 1 && low == "none" {
					return "none", true
				}
				return "", false
			}
			parts = append(parts, id)
		}
		if len(parts) == 0 {
			return "", false
		}
		return strings.Join(parts, " "), true
	}
	var items []string
	ok := true
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		str, good := s.timelineItem(k, value{t: t, lo: lo, hi: hi})
		if !good {
			ok = false
			return false
		}
		items = append(items, str)
		return true
	})
	if !ok || len(items) == 0 || t.Kind(v.hi-1) == css.Comma {
		return "", false
	}
	return strings.Join(items, ", "), true
}

// timelineItem validates one comma-separated item.
func (s *Style) timelineItem(k timelineKind, v value) (string, bool) {
	t := v.t
	cs := components(v)
	if len(cs) == 0 {
		return "", false
	}
	switch k {
	case tlRangeStart, tlRangeEnd:
		str, n, ok := s.rangeOffset(t, cs)
		return str, ok && n == len(cs)
	case tlName:
		if len(cs) != 1 || t.Kind(cs[0][0]) != css.Ident {
			return "", false
		}
		id := identText(t, cs[0][0])
		if asciiEq(id, "none") {
			return "none", true
		}
		return id, isDashedIdent(id)
	case tlAxis:
		if len(cs) != 1 || t.Kind(cs[0][0]) != css.Ident {
			return "", false
		}
		id := asciiLower(t.Value(cs[0][0]))
		return id, identWord("block inline x y", id)
	case tlInset:
		str, ok := s.insetPair(t, cs)
		return str, ok
	case tlBehavior:
		if len(cs) != 1 || t.Kind(cs[0][0]) != css.Ident {
			return "", false
		}
		id := asciiLower(t.Value(cs[0][0]))
		return id, identWord("normal allow-discrete", id)
	case tlTimeline:
		return s.timelineRef(t, cs)
	}
	return "", false
}

// lengthPercentage computes the component [a, b) as a <length-percentage>.
func (s *Style) lengthPercentage(t *css.Tokens, a, b int) (string, bool) {
	return s.lengthValue(newValue(t, a, b), handler{kind: hLength})
}

// rangeOffset reads one range boundary from the front of cs: normal, a
// <length-percentage>, or a <timeline-range-name> with an optional
// <length-percentage>. It returns the serialization and the components used.
func (s *Style) rangeOffset(t *css.Tokens, cs [][2]int) (string, int, bool) {
	if len(cs) == 0 {
		return "", 0, false
	}
	if t.Kind(cs[0][0]) == css.Ident {
		id := asciiLower(t.Value(cs[0][0]))
		if id == "normal" {
			return "normal", 1, true
		}
		if !identWord(rangeNames, id) {
			return "", 0, false
		}
		if len(cs) > 1 && t.Kind(cs[1][0]) != css.Ident {
			if lp, ok := s.lengthPercentage(t, cs[1][0], cs[1][1]); ok {
				return id + " " + lp, 2, true
			}
			return "", 0, false
		}
		return id, 1, true
	}
	lp, ok := s.lengthPercentage(t, cs[0][0], cs[0][1])
	return lp, 1, ok
}

// insetPair reads [ auto | <length-percentage> ]{1,2}.
func (s *Style) insetPair(t *css.Tokens, cs [][2]int) (string, bool) {
	if len(cs) < 1 || len(cs) > 2 {
		return "", false
	}
	parts := make([]string, 0, 2)
	for _, r := range cs {
		if t.Kind(r[0]) == css.Ident {
			if !asciiEq(t.Value(r[0]), "auto") {
				return "", false
			}
			parts = append(parts, "auto")
			continue
		}
		lp, ok := s.lengthPercentage(t, r[0], r[1])
		if !ok {
			return "", false
		}
		parts = append(parts, lp)
	}
	return strings.Join(parts, " "), true
}

// scopeValue is timeline-scope: none | all | <dashed-ident>#.
func (s *Style) scopeValue(v value) (string, bool) {
	t := v.t
	var items []string
	ok := true
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		cs := components(value{t: t, lo: lo, hi: hi})
		if len(cs) != 1 || t.Kind(cs[0][0]) != css.Ident {
			ok = false
			return false
		}
		items = append(items, identText(t, cs[0][0]))
		return true
	})
	if !ok || len(items) == 0 || t.Kind(v.hi-1) == css.Comma {
		return "", false
	}
	if len(items) == 1 {
		if low := asciiLower(items[0]); low == "none" || low == "all" {
			return low, true
		}
	}
	for _, it := range items {
		if !isDashedIdent(it) {
			return "", false
		}
	}
	return strings.Join(items, ", "), true
}

// timelineRef reads one animation-timeline item: auto, none, a <dashed-ident>,
// scroll( [ <scroller> || <axis> ]? ) or view( [ <axis> || <'view-timeline-inset'> ]? ).
func (s *Style) timelineRef(t *css.Tokens, cs [][2]int) (string, bool) {
	if len(cs) != 1 {
		return "", false
	}
	a := cs[0][0]
	switch t.Kind(a) {
	case css.Ident:
		id := identText(t, a)
		low := asciiLower(id)
		if low == "auto" || low == "none" {
			return low, true
		}
		return id, isDashedIdent(id)
	case css.Function:
		name := asciiLower(t.Value(a))
		lo, hi := t.Inner(a)
		args := components(value{t: t, lo: lo, hi: hi})
		switch name {
		case "scroll":
			var scroller, axis string
			var out []string
			for _, r := range args {
				if t.Kind(r[0]) != css.Ident {
					return "", false
				}
				id := asciiLower(t.Value(r[0]))
				switch {
				case identWord("root nearest self", id) && scroller == "":
					scroller = id
				case identWord("block inline x y", id) && axis == "":
					axis = id
				default:
					return "", false
				}
				out = append(out, id)
			}
			return "scroll(" + strings.Join(out, " ") + ")", true
		case "view":
			var axis string
			var out, inset []string
			for _, r := range args {
				if t.Kind(r[0]) == css.Ident {
					id := asciiLower(t.Value(r[0]))
					switch {
					case identWord("block inline x y", id) && axis == "":
						axis = id
						out = append(out, id)
						continue
					case id == "auto" && len(inset) < 2:
						inset = append(inset, id)
						out = append(out, id)
						continue
					}
					return "", false
				}
				lp, ok := s.lengthPercentage(t, r[0], r[1])
				if !ok || len(inset) >= 2 {
					return "", false
				}
				inset = append(inset, lp)
				out = append(out, lp)
			}
			return "view(" + strings.Join(out, " ") + ")", true
		}
	}
	return "", false
}

// --- shorthands ---

// expandAnimationRange: [ <'animation-range-start'> <'animation-range-end'>? ]#.
// An omitted end repeats the start's range name at 100%, and without a name it
// is normal; a name without an offset in the start means 0% and in the end
// 100% (Scroll-driven Animations 1 section 4.2, the equivalent declarations).
func expandAnimationRange(p Prop, v value) ([]longval, bool) {
	t := v.t
	s := validationStyle()
	var starts, ends []string
	ok := true
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		cs := components(value{t: t, lo: lo, hi: hi})
		st, n, good := s.rangeOffset(t, cs)
		if !good {
			ok = false
			return false
		}
		name := ""
		if f := strings.Fields(st); len(f) > 0 && identWord(rangeNames, f[0]) {
			name = f[0]
			if len(f) == 1 {
				st += " 0%"
			}
		}
		var en string
		if n < len(cs) {
			var m int
			en, m, good = s.rangeOffset(t, cs[n:])
			if !good || n+m != len(cs) {
				ok = false
				return false
			}
			if f := strings.Fields(en); len(f) == 1 && identWord(rangeNames, f[0]) {
				en += " 100%"
			}
		} else if name != "" {
			en = name + " 100%"
		} else {
			en = "normal"
		}
		starts = append(starts, st)
		ends = append(ends, en)
		return true
	})
	if !ok || len(starts) == 0 || t.Kind(v.hi-1) == css.Comma {
		return nil, false
	}
	a, _ := textValue(strings.Join(starts, ", "))
	b, _ := textValue(strings.Join(ends, ", "))
	return []longval{{mustProp("animation-range-start"), a}, {mustProp("animation-range-end"), b}}, true
}

// expandScrollTimeline: [ <'scroll-timeline-name'> <'scroll-timeline-axis'>? ]#.
func expandScrollTimeline(p Prop, v value) ([]longval, bool) {
	return expandTimelineDecl(p, v, "scroll")
}

// expandViewTimeline: [ <'view-timeline-name'> [ <'view-timeline-axis'> ||
// <'view-timeline-inset'> ]? ]#.
func expandViewTimeline(p Prop, v value) ([]longval, bool) {
	return expandTimelineDecl(p, v, "view")
}

func expandTimelineDecl(p Prop, v value, which string) ([]longval, bool) {
	t := v.t
	s := validationStyle()
	var names, axes, insets []string
	ok := true
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		cs := components(value{t: t, lo: lo, hi: hi})
		if len(cs) == 0 {
			ok = false
			return false
		}
		name, good := s.timelineItem(tlName, value{t: t, lo: cs[0][0], hi: cs[0][1]})
		axis, inset := "block", "auto"
		if !good {
			ok = false
			return false
		}
		seenAxis := false
		var ins [][2]int
		for _, r := range cs[1:] {
			if t.Kind(r[0]) == css.Ident && identWord("block inline x y", asciiLower(t.Value(r[0]))) {
				if seenAxis {
					ok = false
					return false
				}
				seenAxis = true
				axis = asciiLower(t.Value(r[0]))
				continue
			}
			ins = append(ins, r)
		}
		if len(ins) > 0 {
			if which != "view" {
				ok = false
				return false
			}
			if inset, good = s.insetPair(t, ins); !good {
				ok = false
				return false
			}
		}
		names = append(names, name)
		axes = append(axes, axis)
		insets = append(insets, inset)
		return true
	})
	if !ok || len(names) == 0 || t.Kind(v.hi-1) == css.Comma {
		return nil, false
	}
	nv, _ := textValue(strings.Join(names, ", "))
	av, _ := textValue(strings.Join(axes, ", "))
	out := []longval{{mustProp(which + "-timeline-name"), nv}, {mustProp(which + "-timeline-axis"), av}}
	if which == "view" {
		iv, _ := textValue(strings.Join(insets, ", "))
		out = append(out, longval{mustProp("view-timeline-inset"), iv})
	}
	return out, true
}
