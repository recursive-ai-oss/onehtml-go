package style

import (
	"math"
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
)

// Grammars for the animation, transition, list-style, flex and white-space
// families, and for the list-valued longhands whose items are keywords,
// names or easing functions. Values are validated, not computed: the computed
// value of these properties is their serialized tokens.

// itemKind says how one item of a comma-separated list is checked.
type itemKind uint8

const (
	itemKeyword itemKind = iota // one keyword of the handler's kws
	itemName                    // animation-name: none, an identifier or a string
	itemProp                    // transition-property: all, or an identifier; none only alone
	itemEasing                  // an easing function
	itemCount                   // animation-iteration-count: infinite or a non-negative number
)

var cssWideWords = "initial inherit unset revert revert-layer default"

func isCSSWide(id string) bool { return identWord(cssWideWords, id) }

func identWord(words, id string) bool {
	for _, w := range splitSpace(words) {
		if w == id {
			return true
		}
	}
	return false
}

// listValue validates a comma-separated list of items of kind k.
func (s *Style) listValue(v value, k itemKind, kws string) (string, bool) {
	n := 0
	ok := true
	hasNone := false
	var canon []string
	v.t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		n++
		c := &cur{t: v.t, i: lo, hi: hi}
		var good bool
		switch k {
		case itemKeyword:
			id, isID := c.ident()
			good = isID && c.done() && identWord(kws, id)
		case itemName:
			good = nameItem(c, true)
			if p := strings.TrimSpace(v.t.Text(lo, hi)); asciiEq(p, "none") {
				hasNone = true
			}
		case itemProp:
			good = nameItem(c, false)
			if p := strings.TrimSpace(v.t.Text(lo, hi)); asciiEq(p, "none") {
				hasNone = true
			}
		case itemEasing:
			good = s.easing(c) && c.done()
			if good {
				canon = append(canon, s.canonEasing(v.t, lo, hi))
			}
		case itemCount:
			good = s.countItem(c) && c.done()
		}
		if !good {
			ok = false
			return false
		}
		return true
	})
	if !ok || n == 0 || v.t.Kind(v.hi-1) == css.Comma {
		return "", false
	}
	if k == itemProp && hasNone && n > 1 {
		return "", false
	}
	if k == itemEasing {
		return strings.Join(canon, ", "), true
	}
	return serializeTokens(v.t, v.lo, v.hi), true
}

// nameItem reads a <custom-ident> (not a CSS-wide keyword or "default"), or
// for animation names also a string.
func nameItem(c *cur, allowString bool) bool {
	c.ws()
	if c.i >= c.hi {
		return false
	}
	switch c.kind() {
	case css.String:
		// An empty string is not a <keyframes-name> (Animations 1 section 3.2).
		if !allowString || c.t.Value(c.i) == "" {
			return false
		}
		c.i++
	case css.Ident:
		if isCSSWide(asciiLower(c.t.Value(c.i))) {
			return false
		}
		c.i++
	default:
		return false
	}
	return c.done()
}

func (s *Style) countItem(c *cur) bool {
	if id, ok := peekIdent(c); ok {
		c.ident()
		return id == "infinite"
	}
	r, ok, _ := s.numeric(c)
	if !ok || r.kind != dkNum || r.hasPct || !r.plain() {
		return false
	}
	return r.v >= 0 || math.IsNaN(r.v)
}

// easing reads an <easing-function> at the cursor (Easing Functions 1 §2).
func (s *Style) easing(c *cur) bool {
	c.ws()
	switch c.kind() {
	case css.Ident:
		id := asciiLower(c.t.Value(c.i))
		if !identWord("ease linear ease-in ease-out ease-in-out step-start step-end", id) {
			return false
		}
		c.i++
		return true
	case css.Function:
		name := asciiLower(c.t.Value(c.i))
		lo, hi := c.t.Inner(c.i)
		if !c.t.Closed(c.i) {
			// A function the input ends inside of is still valid in a declaration.
			hi = int(c.t.Toks[c.i].B)
		}
		next := c.t.Next(c.i)
		in := &cur{t: c.t, i: lo, hi: hi}
		var ok bool
		switch name {
		case "cubic-bezier":
			ok = s.cubicBezier(in)
		case "steps":
			ok = s.steps(in)
		case "linear":
			ok = s.linearStops(in)
		}
		if !ok {
			return false
		}
		c.i = next
		return true
	}
	return false
}

func (s *Style) number(c *cur) (float64, bool) {
	r, ok, _ := s.numeric(c)
	if !ok || r.kind != dkNum || r.hasPct || !r.plain() {
		return 0, false
	}
	return r.v, true
}

func (s *Style) cubicBezier(c *cur) bool {
	var v [4]float64
	for i := range v {
		if i > 0 && !c.comma() {
			return false
		}
		x, ok := s.number(c)
		if !ok {
			return false
		}
		v[i] = x
	}
	if !c.done() {
		return false
	}
	return v[0] >= 0 && v[0] <= 1 && v[2] >= 0 && v[2] <= 1
}

func (s *Style) steps(c *cur) bool {
	c.ws()
	if c.kind() != css.Number || !c.t.IsInteger(c.i) {
		return false
	}
	n := c.t.Number(c.i)
	c.i++
	pos := ""
	if c.comma() {
		id, ok := c.ident()
		if !ok || !identWord("jump-start jump-end jump-none jump-both start end", id) {
			return false
		}
		pos = id
	}
	if !c.done() {
		return false
	}
	if pos == "jump-none" {
		return n >= 2
	}
	return n >= 1
}

func (s *Style) linearStops(c *cur) bool {
	stops := 0
	for {
		c.ws()
		if _, ok := s.number(c); !ok {
			return false
		}
		for k := 0; k < 2; k++ {
			c.ws()
			if c.kind() != css.Percentage {
				break
			}
			c.i++
		}
		stops++
		if c.done() {
			return stops >= 2
		}
		if !c.comma() {
			return false
		}
	}
}

// timeOK reads a <time> at the cursor; nonNeg refuses a negative one.
func (s *Style) timeOK(c *cur, nonNeg bool) bool {
	r, ok, _ := s.numeric(c)
	if !ok || r.kind != dkTime || r.hasPct || !r.plain() {
		return false
	}
	return !nonNeg || !(r.v < 0)
}

// layerSlots assigns the components of one layer of a shorthand to slots.
type layerSlots struct {
	vals map[string][2]int
	list []string
}

func (l *layerSlots) set(name string, lo, hi int) bool {
	if _, dup := l.vals[name]; dup {
		return false
	}
	l.vals[name] = [2]int{lo, hi}
	l.list = append(l.list, name)
	return true
}

// layered assembles the longhands of a layered shorthand: every slot becomes a
// comma-separated list with def for the layers that did not set it.
func layered(p Prop, layers []layerSlots, names []string, defs []string, mk func(string) Prop, t *css.Tokens) []longval {
	var out []longval
	for i, name := range names {
		parts := make([]string, len(layers))
		for k, l := range layers {
			if r, ok := l.vals[name]; ok {
				parts[k] = t.Text(r[0], r[1])
			} else {
				parts[k] = defs[i]
			}
		}
		pv, _ := textValue(strings.Join(parts, ", "))
		out = append(out, longval{mk(name), pv})
	}
	covered := coveredBy(out)
	for _, l := range p.leaves(nil) {
		if !covered[l] {
			out = append(out, initialLong(l))
		}
	}
	return out
}

// expandTransition: <single-transition> = [ none | <property> ] || <time> ||
// <easing-function> || <time> || <transition-behavior>, comma separated.
func expandTransition(p Prop, v value) ([]longval, bool) {
	t := v.t
	s := validationStyle()
	var layers []layerSlots
	ok := true
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		l := layerSlots{vals: map[string][2]int{}}
		c := &cur{t: t, i: lo, hi: hi}
		times := 0
		n := 0
		for c.ws(); c.i < c.hi; c.ws() {
			n++
			start := c.i
			switch {
			case c.kind() == css.Ident:
				id := asciiLower(t.Value(c.i))
				switch {
				case isCSSWide(id):
					ok = false
				case id == "normal" || id == "allow-discrete":
					c.i++
					ok = l.set("behavior", start, c.i)
				case identWord("ease linear ease-in ease-out ease-in-out step-start step-end", id):
					c.i++
					ok = l.set("timing", start, c.i)
				default:
					c.i++
					ok = l.set("property", start, c.i)
				}
			case c.kind() == css.Function && !isMathFn(t.Value(c.i)):
				ok = s.easing(c) && l.set("timing", start, c.i)
			default:
				if !s.timeOK(c, times == 0) {
					ok = false
					break
				}
				times++
				switch times {
				case 1:
					ok = l.set("duration", start, c.i)
				case 2:
					ok = l.set("delay", start, c.i)
				default:
					ok = false
				}
			}
			if !ok {
				return false
			}
		}
		if n == 0 {
			ok = false
			return false
		}
		layers = append(layers, l)
		return true
	})
	if !ok || len(layers) == 0 || t.Kind(v.hi-1) == css.Comma {
		return nil, false
	}
	if len(layers) > 1 {
		for _, l := range layers {
			if r, has := l.vals["property"]; has && asciiEq(strings.TrimSpace(t.Text(r[0], r[1])), "none") {
				return nil, false
			}
		}
	}
	return layered(p, layers, []string{"property", "duration", "timing", "delay", "behavior"},
		[]string{"all", "0s", "ease", "0s", "normal"}, func(n string) Prop {
			return mustProp(map[string]string{"property": "transition-property", "duration": "transition-duration",
				"timing": "transition-timing-function", "delay": "transition-delay", "behavior": "transition-behavior"}[n])
		}, t), true
}

// expandAnimation: <single-animation> = <time> || <easing-function> || <time> ||
// <iteration-count> || <direction> || <fill-mode> || <play-state> ||
// [ none | <keyframes-name> ], comma separated.
func expandAnimation(p Prop, v value) ([]longval, bool) {
	t := v.t
	s := validationStyle()
	var layers []layerSlots
	ok := true
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		l := layerSlots{vals: map[string][2]int{}}
		c := &cur{t: t, i: lo, hi: hi}
		times := 0
		n := 0
		for c.ws(); c.i < c.hi; c.ws() {
			n++
			start := c.i
			switch {
			case c.kind() == css.Ident:
				id := asciiLower(t.Value(c.i))
				c.i++
				switch {
				case isCSSWide(id):
					ok = false
				case id == "auto" && times == 0:
					times++
					ok = l.set("duration", start, c.i)
				case identWord("ease linear ease-in ease-out ease-in-out step-start step-end", id) && !has(l, "timing"):
					ok = l.set("timing", start, c.i)
				case id == "infinite" && !has(l, "count"):
					ok = l.set("count", start, c.i)
				case identWord("normal reverse alternate alternate-reverse", id) && !has(l, "direction"):
					ok = l.set("direction", start, c.i)
				case id == "auto" && !has(l, "timeline"):
					ok = l.set("timeline", start, c.i)
				case id == "none":
					// none is the name, then the fill mode, then the timeline.
					switch {
					case !has(l, "name"):
						ok = l.set("name", start, c.i)
					case !has(l, "fill"):
						ok = l.set("fill", start, c.i)
					default:
						ok = l.set("timeline", start, c.i)
					}
				case identWord("forwards backwards both", id) && !has(l, "fill"):
					ok = l.set("fill", start, c.i)
				case identWord("running paused", id) && !has(l, "state"):
					ok = l.set("state", start, c.i)
				case has(l, "name") && isDashedIdent(t.Value(start)):
					// A second name is the timeline (Animations 2 section 3.9).
					ok = l.set("timeline", start, c.i)
				default:
					ok = l.set("name", start, c.i)
				}
			case c.kind() == css.Function && identWord("scroll view", asciiLower(t.Value(c.i))):
				if _, good := validationStyle().timelineRef(t, [][2]int{{c.i, t.Next(c.i)}}); !good {
					ok = false
					break
				}
				c.i = t.Next(c.i)
				ok = l.set("timeline", start, c.i)
			case c.kind() == css.String:
				ok = t.Value(c.i) != ""
				c.i++
				ok = ok && l.set("name", start, c.i)
			case c.kind() == css.Function && !isMathFn(t.Value(c.i)):
				ok = s.easing(c) && l.set("timing", start, c.i)
			case c.kind() == css.Number:
				if !s.countItem(c) {
					ok = false
					break
				}
				ok = l.set("count", start, c.i)
			default:
				if !s.timeOK(c, times == 0) {
					ok = false
					break
				}
				times++
				switch times {
				case 1:
					ok = l.set("duration", start, c.i)
				case 2:
					ok = l.set("delay", start, c.i)
				default:
					ok = false
				}
			}
			if !ok {
				return false
			}
		}
		if n == 0 {
			ok = false
			return false
		}
		layers = append(layers, l)
		return true
	})
	if !ok || len(layers) == 0 || t.Kind(v.hi-1) == css.Comma {
		return nil, false
	}
	// The timeline slot is listed only when some layer sets it; otherwise the
	// property is reset like the other properties the shorthand does not name.
	names := []string{"name", "duration", "timing", "delay", "count", "direction", "fill", "state"}
	defs := []string{"none", "auto", "ease", "0s", "1", "normal", "none", "running"}
	for _, l := range layers {
		if has(l, "timeline") {
			names, defs = append(names, "timeline"), append(defs, "auto")
			break
		}
	}
	return layered(p, layers, names, defs, func(n string) Prop {
		return mustProp(map[string]string{"name": "animation-name", "duration": "animation-duration",
			"timing": "animation-timing-function", "delay": "animation-delay-start", "count": "animation-iteration-count",
			"direction": "animation-direction", "fill": "animation-fill-mode", "state": "animation-play-state", "timeline": "animation-timeline"}[n])
	}, t), true
}

func has(l layerSlots, name string) bool { _, ok := l.vals[name]; return ok }

// expandAnimationDelay: [ <time> <time>? ]#, setting the start and the end.
func expandAnimationDelay(p Prop, v value) ([]longval, bool) {
	t := v.t
	s := validationStyle()
	var starts, ends []string
	ok := true
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		c := &cur{t: t, i: lo, hi: hi}
		var texts []string
		for c.ws(); c.i < c.hi; c.ws() {
			start := c.i
			if !s.timeOK(c, false) || len(texts) == 2 {
				ok = false
				return false
			}
			texts = append(texts, t.Text(start, c.i))
		}
		if len(texts) == 0 {
			ok = false
			return false
		}
		starts = append(starts, texts[0])
		if len(texts) == 2 {
			ends = append(ends, texts[1])
		} else {
			ends = append(ends, "0s")
		}
		return true
	})
	if !ok || len(starts) == 0 || t.Kind(v.hi-1) == css.Comma {
		return nil, false
	}
	a, _ := textValue(strings.Join(starts, ", "))
	b, _ := textValue(strings.Join(ends, ", "))
	return []longval{{mustProp("animation-delay-start"), a}, {mustProp("animation-delay-end"), b}}, true
}

// expandListStyle: <'list-style-position'> || <'list-style-image'> || <'list-style-type'>.
func expandListStyle(p Prop, v value) ([]longval, bool) {
	t := v.t
	var typ, pos, img *[2]int
	nones := 0
	for _, c := range components(v) {
		r := c
		switch {
		case t.Kind(c[0]) == css.URL || t.Kind(c[0]) == css.Function && (isImageFn(t.Value(c[0])) && !identWord("symbols", asciiLower(t.Value(c[0]))) || isImageLightDark(t, c[0])):
			if img != nil {
				return nil, false
			}
			img = &r
		case t.Kind(c[0]) == css.Ident:
			id := asciiLower(t.Value(c[0]))
			switch {
			case isCSSWide(id):
				return nil, false
			case id == "inside" || id == "outside":
				if pos != nil {
					return nil, false
				}
				pos = &r
			case id == "none":
				nones++
			default:
				if typ != nil {
					return nil, false
				}
				typ = &r
			}
		case t.Kind(c[0]) == css.String || t.Kind(c[0]) == css.Function && asciiEq(t.Value(c[0]), "symbols"):
			if typ != nil {
				return nil, false
			}
			typ = &r
		default:
			return nil, false
		}
	}
	// Each "none" stands for whichever of type and image is not otherwise set.
	free := 0
	if typ == nil {
		free++
	}
	if img == nil {
		free++
	}
	if nones > free {
		return nil, false
	}
	if len(components(v)) == 0 {
		return nil, false
	}
	if typ != nil && !accepts(mustProp("list-style-type"), pieceValue(v, typ[0], typ[1])) {
		return nil, false
	}
	pv := func(r *[2]int, name string) longval {
		if r == nil {
			if nones > 0 && (name == "list-style-type" || name == "list-style-image") {
				nv, _ := textValue("none")
				return longval{mustProp(name), nv}
			}
			return initialLong(mustProp(name))
		}
		return longval{mustProp(name), pieceValue(v, r[0], r[1])}
	}
	return []longval{pv(typ, "list-style-type"), pv(pos, "list-style-position"), pv(img, "list-style-image")}, true
}

// expandFlex: none | [ <'flex-grow'> <'flex-shrink'>? || <'flex-basis'> ] (Flexbox 1 §7.1.1).
func expandFlex(p Prop, v value) ([]longval, bool) {
	t := v.t
	cs := components(v)
	mk := func(grow, shrink, basis string) ([]longval, bool) {
		g, _ := textValue(grow)
		s, _ := textValue(shrink)
		b, _ := textValue(basis)
		return []longval{{mustProp("flex-grow"), g}, {mustProp("flex-shrink"), s}, {mustProp("flex-basis"), b}}, true
	}
	if len(cs) == 0 || len(cs) > 3 {
		return nil, false
	}
	if len(cs) == 1 {
		pv := pieceValue(v, cs[0][0], cs[0][1])
		switch {
		case identIn(pv, "none"):
			return mk("0", "0", "auto")
		case identIn(pv, "auto"):
			return mk("1", "1", "auto")
		}
	}
	isNum := func(c [2]int) bool {
		if t.Kind(c[0]) == css.Number {
			return c[1] == t.Next(c[0]) && t.Number(c[0]) >= 0
		}
		// A calc() that resolves to a number is a flex factor too (Values 4,
		// 10.1); one that resolves to a length is left for the basis.
		return t.Kind(c[0]) == css.Function && accepts(mustProp("flex-grow"), pieceValue(v, c[0], c[1]))
	}
	basisOK := func(c [2]int) bool { return accepts(mustProp("flex-basis"), pieceValue(v, c[0], c[1])) }
	text := func(c [2]int) string { return t.Text(c[0], c[1]) }
	// A leading basis is a length or keyword, never a bare number: a unitless
	// zero not preceded by two flex factors is a factor (Flexbox 1, 7.1.1), so
	// "0 0 4" is factor, factor, invalid basis and the whole declaration drops.
	lead := func(c [2]int) bool { return t.Kind(c[0]) != css.Number && basisOK(c) }
	switch len(cs) {
	case 1:
		if isNum(cs[0]) {
			return mk(text(cs[0]), "1", "0%")
		}
		if basisOK(cs[0]) {
			return mk("1", "1", text(cs[0]))
		}
	case 2:
		if isNum(cs[0]) && isNum(cs[1]) {
			return mk(text(cs[0]), text(cs[1]), "0%")
		}
		if isNum(cs[0]) && basisOK(cs[1]) {
			return mk(text(cs[0]), "1", text(cs[1]))
		}
		if lead(cs[0]) && isNum(cs[1]) {
			return mk(text(cs[1]), "1", text(cs[0]))
		}
	case 3:
		if isNum(cs[0]) && isNum(cs[1]) && basisOK(cs[2]) {
			return mk(text(cs[0]), text(cs[1]), text(cs[2]))
		}
		if lead(cs[0]) && isNum(cs[1]) && isNum(cs[2]) {
			return mk(text(cs[1]), text(cs[2]), text(cs[0]))
		}
	}
	return nil, false
}

// keywordSlots expands a shorthand whose longhands each take one keyword of a
// fixed set, in any order, each at most once; slots not written reset.
func keywordSlots(p Prop, v value, slots [][2]string) ([]longval, bool) {
	cs := components(v)
	if len(cs) == 0 || len(cs) > len(slots) {
		return nil, false
	}
	got := make([]*[2]int, len(slots))
	for _, c := range cs {
		pv := pieceValue(v, c[0], c[1])
		matched := false
		for k, sl := range slots {
			if got[k] == nil && identIn(pv, sl[1]) {
				r := c
				got[k] = &r
				matched = true
				break
			}
		}
		if !matched {
			return nil, false
		}
	}
	var out []longval
	for k, sl := range slots {
		lp := mustProp(sl[0])
		if got[k] == nil {
			out = append(out, initialLong(lp))
		} else {
			out = append(out, longval{lp, pieceValue(v, got[k][0], got[k][1])})
		}
	}
	covered := coveredBy(out)
	for _, l := range p.leaves(nil) {
		if !covered[l] {
			out = append(out, initialLong(l))
		}
	}
	return out, true
}

// flexDirections and flexWraps are the keywords of the two longhands of
// flex-flow.
const (
	flexDirections = "row row-reverse column column-reverse"
	flexWraps      = "nowrap wrap wrap-reverse balance"
)

// flexWrapValue reads nowrap | [ wrap | wrap-reverse ] || balance (CSS
// Flexbox 2), giving the wrapping keyword before balance.
func flexWrapValue(v value) (string, bool) {
	var wrap string
	balance := false
	cs := components(v)
	for _, c := range cs {
		w, ok := keywordValue(pieceValue(v, c[0], c[1]), flexWraps)
		switch {
		case !ok:
			return "", false
		case w == "nowrap":
			if len(cs) != 1 {
				return "", false
			}
			return w, true
		case w == "balance" && !balance:
			balance = true
		case w != "balance" && wrap == "":
			wrap = w
		default:
			return "", false
		}
	}
	switch {
	case wrap != "" && balance:
		return wrap + " balance", true
	case balance:
		return "balance", true
	}
	return wrap, wrap != ""
}

// expandFlexFlow reads <flex-direction> || <flex-wrap>. The two keywords a
// flex-wrap value may have stay together.
func expandFlexFlow(p Prop, v value) ([]longval, bool) {
	cs := components(v)
	if len(cs) == 0 || len(cs) > 3 {
		return nil, false
	}
	dir, lo, hi := -1, -1, -1 // indexes into cs
	for i, c := range cs {
		pv := pieceValue(v, c[0], c[1])
		switch {
		case identIn(pv, flexDirections):
			if dir >= 0 {
				return nil, false
			}
			dir = i
		case identIn(pv, flexWraps):
			if lo < 0 {
				lo = i
			} else if hi != i {
				return nil, false
			}
			hi = i + 1
		default:
			return nil, false
		}
	}
	dp, wp := mustProp("flex-direction"), mustProp("flex-wrap")
	direction, wrap := initialLong(dp), initialLong(wp)
	if dir >= 0 {
		direction = longval{dp, pieceValue(v, cs[dir][0], cs[dir][1])}
	}
	if lo >= 0 {
		pv := pieceValue(v, cs[lo][0], cs[hi-1][1])
		if !accepts(wp, pv) {
			return nil, false
		}
		wrap = longval{wp, pv}
	}
	out := []longval{direction, wrap}
	covered := coveredBy(out)
	for _, l := range p.leaves(nil) {
		if !covered[l] {
			out = append(out, initialLong(l))
		}
	}
	return out, true
}

// --- single-property validators ---

// backgroundImageValue: [ none | <image> ]#.
func (s *Style) imageList(v value) (string, bool) {
	ok := true
	n := 0
	v.t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		n++
		c := &cur{t: v.t, i: lo, hi: hi}
		c.ws()
		switch {
		case c.kind() == css.URL:
		case c.kind() == css.Ident && asciiEq(v.t.Value(c.i), "none"):
		case c.kind() == css.Function && (isImageFn(v.t.Value(c.i)) || asciiEq(v.t.Value(c.i), "url") || isImageLightDark(v.t, c.i)):
		default:
			ok = false
			return false
		}
		c.i = c.t.Next(c.i)
		ok = c.done() && gradientsValid(v.t, lo, hi)
		return ok
	})
	if !ok || n == 0 || v.t.Kind(v.hi-1) == css.Comma {
		return "", false
	}
	return s.resolveContainerUnits(s.resolveLightDark(serializeTokens(v.t, v.lo, v.hi))), true
}

// resolveContainerUnits replaces the container query units in an image value
// (the stops and positions of a gradient) with pixels, as Containment 3,
// "Container Relative Lengths", asks of lengths. A gradient keeps its source
// text otherwise, so the units would reach the consumer unmeasured. Without
// containers whose sizes are known the text stays as written.
func (s *Style) resolveContainerUnits(text string) string {
	text = s.resolveImageSets(text)
	if s.el == nil || s.el.Containers == nil || !strings.Contains(asciiLower(text), "cq") {
		return text
	}
	t, err := css.Tokenize(text, nil)
	if err != nil {
		return text
	}
	lc := s.lenCtx()
	for i := len(t.Toks) - 1; i >= 0; i-- {
		if t.Kind(i) != css.Dimension {
			continue
		}
		u := asciiLower(t.Unit(i))
		if len(u) < 3 || u[0] != 'c' || u[1] != 'q' {
			continue
		}
		if _, f, ok := lc.unit(u); ok {
			tok := &t.Toks[i]
			text = text[:tok.Start] + pxString(t.Number(i)*f) + text[tok.End:]
		}
	}
	return text
}

var geometryBoxes = "border-box padding-box content-box margin-box fill-box stroke-box view-box"

// clipPathValue: none | <url> | <basic-shape> || <geometry-box> | <geometry-box>.
func (s *Style) clipPathValue(v value) (string, bool) {
	t := v.t
	cs := components(v)
	if len(cs) == 0 || len(cs) > 2 {
		return "", false
	}
	shape, box := 0, 0
	for _, c := range cs {
		switch {
		case t.Kind(c[0]) == css.URL:
			shape++
		case t.Kind(c[0]) == css.Function:
			if !identWord("inset circle ellipse polygon path rect xywh shape url", asciiLower(t.Value(c[0]))) {
				return "", false
			}
			shape++
		case t.Kind(c[0]) == css.Ident:
			id := asciiLower(t.Value(c[0]))
			switch {
			case id == "none" && len(cs) == 1:
				return "none", true
			case identWord(geometryBoxes, id):
				box++
			default:
				return "", false
			}
		default:
			return "", false
		}
	}
	if shape > 1 || box > 1 || len(cs) == 2 && (shape == 0 || box == 0) {
		return "", false
	}
	return s.resolveShapeLengths(v), true
}

// shapeFunctions are the basic shapes and offset-path functions whose lengths
// compute to px.
const shapeFunctions = "inset circle ellipse polygon rect xywh shape path ray"

// shapeOutsideValue computes shape-outside (CSS Shapes 1 section 3): a
// basic shape, a shape box and an image keep the value as written, with the
// lengths of a basic shape resolved at computed-value time. A value that is
// no basic shape (an image, a gradient, a var() leftover) stays as written.
func (s *Style) shapeOutsideValue(v value) (string, bool) {
	if !onlyShapeFunctions(v) {
		return serializeTokens(v.t, v.lo, v.hi), true
	}
	return s.resolveShapeLengths(v), true
}

// onlyShapeFunctions reports whether every function at the top level of v is a
// basic shape or ray(), so that resolving every length in it touches nothing
// but shape arguments.
func onlyShapeFunctions(v value) bool {
	for _, c := range components(v) {
		if v.t.Kind(c[0]) == css.Function && !identWord(shapeFunctions, asciiLower(v.t.Value(c[0]))) {
			return false
		}
	}
	return true
}

// resolveShapeLengths serializes a shape value with every length resolved to
// px and every math function that has a value now folded: calc(1em + 2px)
// becomes 22px and calc(1em + 10%) becomes calc(10% + 20px) (Values 4
// sections 6 and 10.13; percentages stay for used-value time).
func (s *Style) resolveShapeLengths(v value) string {
	var b strings.Builder
	m := mathCtx{len: s.lenCtx()}
	for i := v.lo; i < v.hi; {
		if v.t.Kind(i) == css.Function && isMathFn(v.t.Value(i)) {
			if r, next, ok := m.parse(v.t, i); ok && !r.opaque() && r.kw == "" && !r.none &&
				!math.IsNaN(r.v) && !math.IsInf(r.v, 0) && !math.IsNaN(r.pct) && !math.IsInf(r.pct, 0) {
				if r.hasPct && !r.pctOnly() {
					b.WriteString("calc(" + r.rawString() + ")")
				} else {
					b.WriteString(r.rawString())
				}
				i = next
				continue
			}
		}
		b.WriteString(v.t.Raw(i))
		i++
	}
	out := b.String()
	if nv, ok := textValue(out); ok {
		out = serializeTokens(nv.t, nv.lo, nv.hi) // the whitespace as an untyped value has it
	}
	return s.resolveLengthUnits(out)
}

// resolveLengthUnits rewrites every length in text that is not already px to
// px: font-relative, viewport, container-relative and absolute units are
// resolved at computed-value time (Values 4 section 6, Shapes 1 section 3), so
// a consumer reads one unit. Percentages and lengths inside a string stay.
func (s *Style) resolveLengthUnits(text string) string {
	t, err := css.Tokenize(text, nil)
	if err != nil {
		return text
	}
	lc := s.lenCtx()
	for i := len(t.Toks) - 1; i >= 0; i-- {
		if t.Kind(i) != css.Dimension {
			continue
		}
		u := asciiLower(t.Unit(i))
		if u == "px" {
			continue
		}
		if k, f, ok := lc.unit(u); ok && k == dkLen {
			tok := &t.Toks[i]
			text = text[:tok.Start] + pxString(t.Number(i)*f) + text[tok.End:]
		}
	}
	return text
}

// speakValue: the CSS Speech 'speak' keywords, with the legacy ones.
func speakAsValue(v value) (string, bool) {
	cs := components(v)
	if len(cs) == 0 || len(cs) > 3 {
		return "", false
	}
	var mode, digits, punct int
	for _, c := range cs {
		pv := pieceValue(v, c[0], c[1])
		switch {
		case identIn(pv, "normal"):
			if len(cs) != 1 {
				return "", false
			}
			mode++
		case identIn(pv, "spell-out"):
			mode++
		case identIn(pv, "digits"):
			digits++
		case identIn(pv, "literal-punctuation no-punctuation"):
			punct++
		default:
			return "", false
		}
	}
	if mode > 1 || digits > 1 || punct > 1 {
		return "", false
	}
	return serializeTokens(v.t, v.lo, v.hi), true
}

// scrollMarkerGroupValue: none | [ before | after ] || [ links | tabs ] (CSS
// Overflow 5 section 3.3). Either part may be left out and the computed value
// writes the placement first.
func scrollMarkerGroupValue(v value) (string, bool) {
	cs := components(v)
	if len(cs) == 0 || len(cs) > 2 {
		return "", false
	}
	var place, kind string
	for _, c := range cs {
		pv := pieceValue(v, c[0], c[1])
		switch {
		case identIn(pv, "none"):
			if len(cs) != 1 {
				return "", false
			}
			return "none", true
		case identIn(pv, "before after"):
			if place != "" {
				return "", false
			}
			place = asciiLower(v.t.Value(c[0]))
		case identIn(pv, "links tabs"):
			if kind != "" {
				return "", false
			}
			kind = asciiLower(v.t.Value(c[0]))
		default:
			return "", false
		}
	}
	if place != "" && kind != "" {
		return place + " " + kind, true
	}
	return place + kind, true
}

// contentValue: normal | none | [ <content-item> ]+ [ / [ <string> | <counter> | attr() ]+ ]?
// (CSS Generated Content 3 §2).
func (s *Style) contentValue(v value) (string, bool) {
	t := v.t
	cs := components(v)
	if len(cs) == 0 {
		return "", false
	}
	if len(cs) == 1 && t.Kind(cs[0][0]) == css.Ident && identWord("normal none", asciiLower(t.Value(cs[0][0]))) {
		return asciiLower(t.Value(cs[0][0])), true
	}
	alt := false
	items := 0
	for _, c := range cs {
		switch {
		case t.IsDelim(c[0], '/'):
			if alt || items == 0 {
				return "", false
			}
			alt, items = true, 0
			continue
		case t.Kind(c[0]) == css.String:
		case t.Kind(c[0]) == css.URL:
			if alt {
				return "", false
			}
		case t.Kind(c[0]) == css.Ident:
			if alt || !identWord("open-quote close-quote no-open-quote no-close-quote", asciiLower(t.Value(c[0]))) {
				return "", false
			}
		case t.Kind(c[0]) == css.Function:
			name := asciiLower(t.Value(c[0]))
			lo, hi := t.Inner(c[0])
			args := 0
			_, tz := t.TrimWS(lo, hi)
			empty := tz > lo && t.Toks[tz-1].Kind == css.Comma // a trailing comma
			lastLo, lastHi := 0, 0
			t.SplitComma(lo, hi, func(a, b int) bool {
				if x, y := t.TrimWS(a, b); y > x {
					args++
					lastLo, lastHi = x, y
				} else {
					empty = true
				}
				return true
			})
			switch name {
			case "counter":
				if args < 1 || args > 2 || empty || (args == 2 && !counterStyleArg(t, lastLo, lastHi)) {
					return "", false
				}
			case "counters":
				if args < 2 || args > 3 || empty || (args == 3 && !counterStyleArg(t, lastLo, lastHi)) {
					return "", false
				}
			case "attr", "string", "content", "leader", "target-counter", "target-counters", "target-text", "element", "image-set", "cross-fade":
				if args < 1 && name != "content" {
					return "", false
				}
				if alt && !identWord("attr", name) {
					return "", false
				}
			default:
				if alt || !isImageFn(name) {
					return "", false
				}
			}
		default:
			return "", false
		}
		items++
	}
	if items == 0 {
		return "", false
	}
	return serializeTokens(v.t, v.lo, v.hi), true
}

// counterStyleArg reports whether tokens lo..hi are the style argument of
// counter() or counters(): a <counter-style-name> (not none, default or a
// CSS-wide keyword) or a well-formed symbols() (Counter Styles 3 section 3.1).
func counterStyleArg(t *css.Tokens, lo, hi int) bool {
	switch t.Kind(lo) {
	case css.Ident:
		if t.Next(lo) < hi {
			return false
		}
		id := asciiLower(t.Value(lo))
		return id != "none" && id != "default" && !isCSSWide(id)
	case css.Function:
		if !asciiEq(t.Value(lo), "symbols") || t.Next(lo) < hi {
			return false
		}
		_, ok := symbolsFunction(t, lo)
		return ok
	}
	return false
}

// runningPosition: running(<custom-ident>), a position value of CSS Generated
// Content for Paged Media.
func runningPosition(v value) bool {
	t := v.t
	cs := components(v)
	if len(cs) != 1 || t.Kind(cs[0][0]) != css.Function || !asciiEq(t.Value(cs[0][0]), "running") {
		return false
	}
	lo, hi := t.Inner(cs[0][0])
	lo, hi = t.TrimWS(lo, hi)
	return hi == lo+1 && t.Kind(lo) == css.Ident && !isCSSWide(asciiLower(t.Value(lo)))
}

// expandBackgroundPosition: [ <position> ]# split into the x and y longhands
// (Backgrounds 3 §3.6, with the offset forms of Values 4 §9.4).
func expandBackgroundPosition(p Prop, v value) ([]longval, bool) {
	t := v.t
	var xs, ys []string
	ok := true
	t.SplitComma(v.lo, v.hi, func(lo, hi int) bool {
		x, y, good := positionPair(newValue(t, lo, hi))
		if !good {
			ok = false
			return false
		}
		xs, ys = append(xs, x), append(ys, y)
		return true
	})
	if !ok || len(xs) == 0 || t.Kind(v.hi-1) == css.Comma {
		return nil, false
	}
	xv, _ := textValue(strings.Join(xs, ", "))
	yv, _ := textValue(strings.Join(ys, ", "))
	return []longval{{mustProp("background-position-x"), xv}, {mustProp("background-position-y"), yv}}, true
}

func positionPair(v value) (x, y string, ok bool) {
	t := v.t
	cs := components(v)
	isKW := func(c [2]int, words string) bool {
		return t.Kind(c[0]) == css.Ident && identWord(words, asciiLower(t.Value(c[0])))
	}
	isLP := func(c [2]int) bool {
		return accepts(mustProp("margin-top"), pieceValue(v, c[0], c[1])) && !isKW(c, "auto")
	}
	text := func(c [2]int) string { return t.Text(c[0], c[1]) }
	switch len(cs) {
	case 1:
		switch {
		case isKW(cs[0], "left right"):
			return text(cs[0]), "center", true
		case isKW(cs[0], "top bottom"):
			return "center", text(cs[0]), true
		case isKW(cs[0], "center"):
			return "center", "center", true
		case isLP(cs[0]):
			return text(cs[0]), "center", true
		}
	case 2:
		a, b := cs[0], cs[1]
		switch {
		case (isKW(a, "left right center") || isLP(a)) && (isKW(b, "top bottom center") || isLP(b)):
			return text(a), text(b), true
		case isKW(a, "top bottom center") && isKW(b, "left right center"):
			return text(b), text(a), true
		}
	case 3, 4:
		type group struct {
			kw  string
			txt string
		}
		var gs []group
		for i := 0; i < len(cs); i++ {
			if !isKW(cs[i], "left right top bottom center") {
				return "", "", false
			}
			g := group{kw: asciiLower(t.Value(cs[i][0])), txt: text(cs[i])}
			if i+1 < len(cs) && isLP(cs[i+1]) {
				if g.kw == "center" {
					return "", "", false
				}
				g.txt += " " + text(cs[i+1])
				i++
			}
			gs = append(gs, g)
		}
		if len(gs) != 2 {
			return "", "", false
		}
		a, b := gs[0], gs[1]
		horiz := func(k string) bool { return k == "left" || k == "right" || k == "center" }
		vert := func(k string) bool { return k == "top" || k == "bottom" || k == "center" }
		switch {
		case horiz(a.kw) && vert(b.kw):
			return a.txt, b.txt, true
		case vert(a.kw) && horiz(b.kw):
			return b.txt, a.txt, true
		}
	}
	return "", "", false
}

// coveredBy is the set of properties a list of longhand values sets, a
// shorthand in the list counting for all its own longhands.
func coveredBy(out []longval) map[Prop]bool {
	covered := map[Prop]bool{}
	for _, l := range out {
		for _, x := range l.p.leaves(nil) {
			covered[x] = true
		}
	}
	return covered
}

// canonEasing serializes an easing function already found valid in tokens
// [lo, hi) the way browsers do (Easing Functions 1 and 2, serialization):
// step-start and step-end are steps(1, start) and steps(1), a steps() with
// the default jump leaves it out and "end" and "start" are the jump terms'
// short forms (jump-start, jump-none and jump-both are kept as written, jump-end
// is the default), and linear() lists every stop with its input.
func (s *Style) canonEasing(t *css.Tokens, lo, hi int) string {
	c := &cur{t: t, i: lo, hi: hi}
	c.ws()
	if c.kind() == css.Ident {
		id := asciiLower(t.Value(c.i))
		switch id {
		case "step-start":
			return "steps(1, start)"
		case "step-end":
			return "steps(1)"
		}
		return id
	}
	name := asciiLower(t.Value(c.i))
	ilo, ihi := t.Inner(c.i)
	if !t.Closed(c.i) {
		ihi = int(t.Toks[c.i].B)
	}
	in := &cur{t: t, i: ilo, hi: ihi}
	switch name {
	case "cubic-bezier":
		var parts [4]string
		for i := range parts {
			if i > 0 {
				in.comma()
			}
			x, _ := s.number(in)
			parts[i] = fmtNum(x)
		}
		return "cubic-bezier(" + strings.Join(parts[:], ", ") + ")"
	case "steps":
		in.ws()
		n := fmtNum(t.Number(in.i))
		in.i++
		if in.comma() {
			id, _ := in.ident()
			switch asciiLower(id) {
			case "start", "jump-start", "jump-none", "jump-both":
				return "steps(" + n + ", " + asciiLower(id) + ")"
			}
		}
		return "steps(" + n + ")"
	case "linear":
		return s.canonLinear(in)
	}
	return serializeTokens(t, lo, hi)
}

// canonLinear writes the stops of a linear() function with their inputs
// filled in (Easing Functions 2, linear() parsing): the first input is 0% and
// the last 100% unless given, an input never goes below an earlier one, a stop
// with two inputs becomes two stops, and the stops between given inputs are
// spaced evenly.
func (s *Style) canonLinear(c *cur) string {
	type stop struct {
		out, in float64
		has     bool
	}
	var stops []stop
	for {
		c.ws()
		out, _ := s.number(c)
		n := 0
		for k := 0; k < 2; k++ {
			c.ws()
			if c.kind() != css.Percentage {
				break
			}
			stops = append(stops, stop{out, c.t.Number(c.i), true})
			c.i++
			n++
		}
		if n == 0 {
			stops = append(stops, stop{out: out})
		}
		if c.done() || !c.comma() {
			break
		}
	}
	if len(stops) > 0 {
		if !stops[0].has {
			stops[0].in, stops[0].has = 0, true
		}
		if last := &stops[len(stops)-1]; !last.has {
			last.in, last.has = 100, true
		}
	}
	high := math.Inf(-1)
	for i := range stops {
		if stops[i].has {
			stops[i].in = math.Max(stops[i].in, high)
			high = stops[i].in
		}
	}
	for i := 0; i < len(stops); i++ {
		if stops[i].has {
			continue
		}
		j := i
		for !stops[j].has {
			j++
		}
		from, to := stops[i-1].in, stops[j].in
		for k := i; k < j; k++ {
			stops[k].in = from + (to-from)*float64(k-i+1)/float64(j-i+1)
			stops[k].has = true
		}
		i = j
	}
	parts := make([]string, len(stops))
	for i, st := range stops {
		parts[i] = fmtNum(st.out) + " " + fmtNum(st.in) + "%"
	}
	return "linear(" + strings.Join(parts, ", ") + ")"
}

// resolveImageSets computes the calculated resolutions of image-set() in text
// to dppx numbers. An image-set() whose resolution is zero or negative (or
// not a number) is invalid at computed-value time and becomes none, which
// paints nothing and does not fall back to an earlier declaration (CSS
// Images 4 section 2.4, Values 4 section 10.9).
func (s *Style) resolveImageSets(text string) string {
	if !strings.Contains(asciiLower(text), "image-set") {
		return text
	}
	t, err := css.Tokenize(text, nil)
	if err != nil {
		return text
	}
	type edit struct {
		lo, hi int
		with   string
	}
	var edits []edit
	m := mathCtx{len: s.lenCtx()}
	for i := 0; i < len(t.Toks); i++ {
		if t.Kind(i) != css.Function || !isImageSetFn(t.Value(i)) {
			continue
		}
		a, b := t.Inner(i)
		invalid := false
		var local []edit
		t.SplitComma(a, b, func(x, y int) bool {
			for _, w := range gradientWords(t, x, y)[1:] {
				switch k := t.Kind(w); {
				case k == css.Function && isMathFn(t.Value(w)):
					r, next, ok := m.parse(t, w)
					if !ok || r.kind != dkRes || math.IsNaN(r.v) || r.v <= 0 {
						invalid = true
						return false
					}
					local = append(local, edit{int(t.Toks[w].Start), int(t.Toks[next-1].End), fmtNumFull(r.v) + "dppx"})
				case k == css.Dimension && t.Number(w) <= 0:
					invalid = true
					return false
				}
			}
			return true
		})
		if invalid {
			edits = append(edits, edit{int(t.Toks[i].Start), int(t.Toks[t.Next(i)-1].End), "none"})
		} else {
			edits = append(edits, local...)
		}
	}
	for k := len(edits) - 1; k >= 0; k-- {
		e := edits[k]
		text = text[:e.lo] + e.with + text[e.hi:]
	}
	return text
}
