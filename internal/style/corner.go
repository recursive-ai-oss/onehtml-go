package style

import (
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
)

// isCornerShorthand reports whether name is one of the corner shorthands of
// CSS Borders 4 section 3.9: corner, the eight corner-<corner> ones and the
// eight corner-<side> ones. Each sets a radius and a shape together.
func isCornerShorthand(name string) bool {
	if name == "corner" {
		return true
	}
	return strings.HasPrefix(name, "corner-") && !strings.HasSuffix(name, "-shape")
}

// isShapeComponent reports whether a component is a corner shape: a keyword
// or superellipse(). Everything else belongs to the radius.
func isShapeComponent(v value, c [2]int) bool {
	if v.t.Kind(c[0]) == css.Ident {
		return true
	}
	return strings.HasPrefix(asciiLower(v.t.Text(c[0], c[1])), "superellipse(")
}

// expandCorner expands `<corner-shape> || <border-radius>` and its per-corner
// and per-side forms (CSS Borders 4 sections 3.9.1 to 3.9.3). The shape values
// and the radius values are each one run of components, in either order. The
// longhands the value does not mention get their initial values.
func expandCorner(p Prop, v value) ([]longval, bool) {
	ls := p.Longhands()
	if len(ls) != 2 {
		return nil, false
	}
	shapeP, radiusP := ls[0], ls[1]
	if strings.HasPrefix(shapeP.Name(), "border-") {
		shapeP, radiusP = radiusP, shapeP
	}
	shapes, radii := shapeP.leaves(nil), radiusP.leaves(nil)
	k := len(shapes)
	if k == 0 || len(radii) != k {
		return nil, false
	}

	var shape, radius [][2]int
	state := 0 // 0 nothing yet, 1 in the shape run, 2 in the radius run; runs never reopen
	done := [3]bool{}
	for _, c := range components(v) {
		kind := 2
		if isShapeComponent(v, c) {
			kind = 1
		} else if v.t.IsDelim(c[0], '/') {
			kind = 2
		}
		if kind != state {
			if done[kind] {
				return nil, false
			}
			done[kind] = true
			state = kind
		}
		if kind == 1 {
			shape = append(shape, c)
		} else {
			radius = append(radius, c)
		}
	}
	if len(shape)+len(radius) == 0 {
		return nil, false
	}

	var out []longval
	switch {
	case len(shape) == 0:
		for _, l := range shapes {
			out = append(out, initialLong(l))
		}
	case k == 1 && len(shape) == 1, k == 2 && len(shape) <= 2, k == 4 && len(shape) <= 4:
		for i, l := range shapes {
			c := shape[cornerPick(k, len(shape), i)]
			pv := pieceValue(v, c[0], c[1])
			if !accepts(l, pv) {
				return nil, false
			}
			out = append(out, longval{l, pv})
		}
	default:
		return nil, false
	}

	if len(radius) == 0 {
		for _, l := range radii {
			out = append(out, initialLong(l))
		}
		return out, true
	}
	// Radii: horizontal values, then optionally a slash and vertical values.
	var h, w [][2]int
	cur := &h
	for _, c := range radius {
		if v.t.IsDelim(c[0], '/') {
			if cur == &w {
				return nil, false
			}
			cur = &w
			continue
		}
		*cur = append(*cur, c)
	}
	slash := cur == &w
	if len(h) == 0 || len(h) > 4 || slash && (len(w) == 0 || len(w) > 4) {
		return nil, false
	}
	if k == 1 {
		// One corner takes the pair itself: <length-percentage>{1,2}.
		if slash || len(h) > 2 {
			return nil, false
		}
		pv, ok := textValue(v.t.Text(h[0][0], h[len(h)-1][1]))
		if !ok || !accepts(radii[0], pv) {
			return nil, false
		}
		return append(out, longval{radii[0], pv}), true
	}
	if k == 2 && (len(h) > 2 || len(w) > 2) {
		return nil, false
	}
	for i, l := range radii {
		text := v.t.Text(h[cornerPick(k, len(h), i)][0], h[cornerPick(k, len(h), i)][1])
		if slash {
			c := w[cornerPick(k, len(w), i)]
			text += " " + v.t.Text(c[0], c[1])
		}
		pv, ok := textValue(text)
		if !ok || !accepts(l, pv) {
			return nil, false
		}
		out = append(out, longval{l, pv})
	}
	return out, true
}

// cornerPick maps leaf i of k corners to one of n written values by the
// usual one-to-four value rule (two corners take one or two values).
func cornerPick(k, n, i int) int {
	if k == 2 {
		if n == 2 {
			return i
		}
		return 0
	}
	if k == 1 {
		return 0
	}
	return [5][4]int{{}, {0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[n][i]
}
