package style

// Value grammars for properties that used to accept any value. Each is the
// property's definition from its specification, narrowed where Chrome accepts
// less (position-visibility, appearance) so that a declaration Chrome drops is
// dropped here too. A property listed here keeps the value as written.

const (
	gBorderRadius = "<length-percentage [0,inf]>{1,4} [ / <length-percentage [0,inf]>{1,4} ]?"

	// CSS Anchor Positioning 1 section 3.1: position-area. The physical,
	// logical, self-logical and start/end families do not mix.
	gAreaX    = "left | center | right | span-left | span-right | x-start | x-end | span-x-start | span-x-end | x-self-start | x-self-end | span-x-self-start | span-x-self-end | span-all"
	gAreaY    = "top | center | bottom | span-top | span-bottom | y-start | y-end | span-y-start | span-y-end | y-self-start | y-self-end | span-y-self-start | span-y-self-end | span-all"
	gAreaB    = "block-start | center | block-end | span-block-start | span-block-end | span-all"
	gAreaI    = "inline-start | center | inline-end | span-inline-start | span-inline-end | span-all"
	gAreaSB   = "self-block-start | center | self-block-end | span-self-block-start | span-self-block-end | span-all"
	gAreaSI   = "self-inline-start | center | self-inline-end | span-self-inline-start | span-self-inline-end | span-all"
	gAreaS    = "start | center | end | span-start | span-end | span-all"
	gAreaSelf = "self-start | center | self-end | span-self-start | span-self-end | span-all"
	gArea     = "[ [ " + gAreaX + " ] || [ " + gAreaY + " ] | [ " + gAreaB + " ] || [ " + gAreaI + " ] | [ " + gAreaSB + " ] || [ " + gAreaSI +
		" ] | [ " + gAreaS + " ]{1,2} | [ " + gAreaSelf + " ]{1,2} ]"
	gTryFallbacks = "none | [ [ <dashed-ident> || [ flip-block || flip-inline || flip-start ] ] | " + gArea + " ]#"
	gTryOrder     = "normal | most-width | most-height | most-block-size | most-inline-size"

	// CSS Basic Shapes 1: the rectangles object-view-box takes.
	gViewBox = "none | inset( <length-percentage>{1,4} [ round " + gBorderRadius + " ]? )" +
		" | rect( [ <length-percentage> | auto ]{4} [ round " + gBorderRadius + " ]? )" +
		" | xywh( <length-percentage>{2} <length-percentage [0,inf]>{2} [ round " + gBorderRadius + " ]? )"

	// SVG 2 section 13.3: <paint>, without the deprecated <icccolor>.
	gPaint = "none | context-fill | context-stroke | <color> | <url> [ none | <color> ]?"

	// CSS UI 4 section 6.2 (compat values) as Chrome takes them; base is not
	// accepted.
	gAppearance = "none | auto | searchfield | textarea | checkbox | radio | menulist | listbox | meter | progress-bar | push-button | slider-horizontal | square-button | menulist-button | textfield | button | base | base-select"
)

var grammarDefs = []struct{ names, def string }{
	{"anchor-name", "none | <dashed-ident>#"},
	{"anchor-scope", "none | all | <dashed-ident>#"},
	{"position-anchor", "auto | none | match-parent | <dashed-ident>"},
	{"position-area", "none | " + gArea},
	{"position-try-fallbacks", gTryFallbacks},
	{"position-try-order", gTryOrder},
	{"position-try", "[ " + gTryOrder + " ]? [ " + gTryFallbacks + " ]"},
	{"position-visibility", "always | [ anchors-valid || anchors-visible || anchor-valid || anchor-visible || no-overflow ]"},
	{"object-view-box", gViewBox},
	// Multicol 2 section 4.2, which goes further than Chrome: auto and an
	// integer of at least 1.
	{"column-span", "none | all | auto | <integer [1,inf]>"},
	{"fill stroke", gPaint},
	{"stroke-width", "<length-percentage [0,inf]> | <number [0,inf]>"},
	{"stroke-miterlimit", "<number [1,inf]>"},
	{"stroke-dasharray", "none | [ [ <length-percentage [0,inf]> | <number [0,inf]> ]+ ]#"},
	{"marker marker-start marker-mid marker-end", "none | <url>"},
	// Transforms 2 section 3.
	{"rotate", "none | <angle> | [ x | y | z | <number>{3} ] && <angle>"},
	// Text 4 section 6.3.
	{"hyphenate-limit-chars", "[ auto | <integer [0,inf]> ]{1,3}"},
	{"interest-delay", "[ normal | <time [0,inf]> ]{1,2}"},
	{"interest-delay-start interest-delay-end", "normal | <time [0,inf]>"},
	{"appearance", gAppearance},
	// SVG 2 section 11.3: geometry properties, which Chrome also reads from a
	// bare number.
	{"x y cx cy", "<length-percentage> | <number>"},
	{"r", "<length-percentage [0,inf]> | <number [0,inf]>"},
	{"rx ry", "auto | <length-percentage [0,inf]> | <number [0,inf]>"},
}

func init() {
	// Flexbox 2: balance spreads items evenly over the lines.
	handlers[mustProp("flex-wrap")] = handler{kind: hKeyword, kws: "nowrap wrap wrap-reverse balance"}
	// CSS Ruby 1 section 4.2: auto | none (spaces is the older name for the
	// keyword that lets the annotation overhang spaces only).
	handlers[mustProp("ruby-overhang")] = handler{kind: hKeyword, kws: "auto none spaces"}
	for _, d := range grammarDefs {
		g := parseGrammar(d.def)
		for _, n := range splitSpace(d.names) {
			p := mustProp(n)
			handlers[p] = handler{kind: hGrammar, g: g}
		}
	}
	// Border-radius corners by logical side take the physical corners' grammar.
	for _, n := range splitSpace("border-start-start-radius border-start-end-radius border-end-start-radius border-end-end-radius") {
		handlers[mustProp(n)] = handler{kind: hRadius}
	}
	// The logical border colours are colours like the physical ones (Logical
	// Properties 1 section 4.4).
	set := func(names string, h handler) {
		for _, n := range splitSpace(names) {
			handlers[mustProp(n)] = h
		}
	}
	set("border-block-start-color border-block-end-color border-inline-start-color border-inline-end-color", handler{kind: hColor})
	// mask-image is a list of <mask-reference>s, as background-image is a list.
	handlers[mustProp("mask-image")] = handler{kind: hImage}
}
