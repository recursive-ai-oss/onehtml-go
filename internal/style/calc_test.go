package style

import (
	"strings"
	"testing"
)

// Expected values are worked out from CSS Values 4 §10 (math functions) and
// §6 (lengths), with 16px as the font size and a 1280 x 720 viewport.

func TestMathFunctions(t *testing.T) {
	runRows(t, []row{
		{"margin-left: calc(1px + 2px)", "margin-left", "3px", "§10.1 sums of the same type fold"},
		{"margin-left: calc(2 * 3px)", "margin-left", "6px", "§10.1 number * length"},
		{"margin-left: calc(3px * 2)", "margin-left", "6px", "§10.1"},
		{"margin-left: calc(6px / 4)", "margin-left", "1.5px", "§10.1 division by a number"},
		{"margin-left: calc(1in - 48px)", "margin-left", "48px", "§6.2 1in = 96px"},
		{"margin-left: calc(1cm + 0px)", "margin-left", "37.795276px", "§6.2 1cm = 96/2.54 px"},
		{"margin-left: calc(2pt + 0px)", "margin-left", "2.666667px", "§6.2 1pt = 1/72 in"},
		{"margin-left: calc(10px + 5%)", "margin-left", "calc(5% + 10px)", "§10.13 percentage sorts before dimensions"},
		{"margin-left: calc(50% - 10px)", "margin-left", "calc(50% - 10px)", "§10.13"},
		{"margin-left: calc(50%)", "margin-left", "50%", "a calculation that is a bare percentage"},
		{"margin-left: calc(1em + 2px)", "margin-left", "18px", "§6.1 em is the element's font size"},
		{"margin-left: 2em", "margin-left", "32px", "§6.1"},
		{"margin-left: 1rem", "margin-left", "16px", "§6.1"},
		{"margin-left: 10vw", "margin-left", "128px", "§6.1.2 viewport width 1280"},
		{"margin-left: 10vh", "margin-left", "72px", "§6.1.2 viewport height 720"},
		{"margin-left: 10vmin", "margin-left", "72px", "§6.1.2"},
		{"margin-left: 10vmax", "margin-left", "128px", "§6.1.2"},
		{"margin-left: 2ex", "margin-left", "16px", "§6.1.1 ex = 0.5em without metrics"},
		{"margin-left: 0", "margin-left", "0px", "§6.1 unitless zero is a length"},
		{"margin-left: 1", "margin-left", "0px", "a unitless non-zero number is invalid; initial 0 applies"},
		{"margin-left: min(10px, 5px)", "margin-left", "5px", "§10.4"},
		{"margin-left: max(1em, 10px)", "margin-left", "16px", "§10.4"},
		{"margin-left: min(10px, 5%)", "margin-left", "min(10px, 5%)", "§10.4 cannot fold without a reference size"},
		{"margin-left: clamp(1px, 5px, 3px)", "margin-left", "3px", "§10.4 clamp(min, val, max)"},
		{"margin-left: clamp(4px, 1px, 9px)", "margin-left", "4px", "§10.4"},
		{"margin-left: clamp(none, 5px, 3px)", "margin-left", "3px", "§10.4 none removes a bound: min(5px, 3px)"},
		{"margin-left: round(up, 5px, 2px)", "margin-left", "6px", "§10.5"},
		{"margin-left: round(down, 5px, 2px)", "margin-left", "4px", "§10.5"},
		{"margin-left: round(nearest, 5px, 2px)", "margin-left", "6px", "§10.5 ties round up"},
		{"margin-left: round(to-zero, -5px, 2px)", "margin-left", "-4px", "§10.5"},
		{"margin-left: mod(-7px, 3px)", "margin-left", "2px", "§10.5 mod takes the divisor's sign"},
		{"margin-left: rem(-7px, 3px)", "margin-left", "-1px", "§10.5 rem takes the dividend's sign"},
		{"margin-left: abs(-5px)", "margin-left", "5px", "§10.7"},
		{"margin-left: hypot(3px, 4px)", "margin-left", "5px", "§10.6"},
		{"margin-left: calc(sqrt(16) * 1px)", "margin-left", "4px", "§10.6"},
		{"margin-left: calc(pow(2, 3) * 1px)", "margin-left", "8px", "§10.6"},
		{"margin-left: calc(log(100) / log(10) * 1px)", "margin-left", "2px", "§10.6"},
		{"margin-left: calc(10px / 5px * 1px)", "margin-left", "2px", "§10.1 length / length is a number"},
		{"margin-left: calc(1px / 0)", "margin-left", "3.40282e+38px", "§10.9 infinity clamps to the largest value"},
		{"margin-left: calc(0 * infinity * 1px)", "margin-left", "0px", "§10.9 NaN computes to 0"},
		{"margin-left: calc(NaN * 1px)", "margin-left", "0px", "§10.9"},
		{"margin-left: calc(-infinity * 1px)", "margin-left", "-3.40282e+38px", "§10.9"},
		{"margin-left: calc(1px + 2)", "margin-left", "0px", "§10.1: length + number is a type error"},
		{"margin-left: calc(1px * 2px)", "margin-left", "0px", "§10.1: length * length is not a length"},
		{"margin-left: calc()", "margin-left", "0px", "empty calc()"},
		{"margin-left: calc(1px +2px)", "margin-left", "0px", "§10.1: + needs whitespace on both sides"},
		{"margin-left: calc(1px 2px)", "margin-left", "0px", "missing operator"},
		{"margin-left: calc((1px + 2px) * 2)", "margin-left", "6px", "§10.1 parentheses"},
		{"margin-left: calc(1px + (2px * 3))", "margin-left", "7px", "precedence"},
		{"padding-left: -1px", "padding-left", "0px", "§padding: negative lengths are invalid"},
		{"padding-left: calc(-1px)", "padding-left", "0px", "§10.9 calc results clamp to the range"},
		{"opacity: calc(sin(30deg))", "opacity", "0.5", "§10.6 trigonometry takes angles"},
		{"opacity: calc(cos(0))", "opacity", "1", "§10.6"},
		{"opacity: calc(50% + 25%)", "opacity", "0.75", "percentages are numbers for opacity"},
		{"opacity: 2", "opacity", "1", "opacity clamps to [0, 1]"},
		{"opacity: -1", "opacity", "0", "opacity clamps to [0, 1]"},
		{"font-style: oblique atan2(1px, 1px)", "font-style", "oblique 45deg", "§10.6"},
		{"font-style: oblique calc(0.25turn)", "font-style", "oblique 90deg", "§6.3 0.25turn = 90deg"},
		{"order: calc(2.5)", "order", "3", "§10.12 integers round half up"},
		{"order: 2.5", "order", "0", "a decimal is not an integer; initial 0"},
		{"z-index: clamp(10, 20, 30)", "z-index", "20", "§10.4"},
		{"transition-duration: 500ms", "transition-duration", "0.5s", "§6.4 times serialize in seconds"},
		{"transition-duration: 1s, 200ms", "transition-duration", "1s, 0.2s", "comma-separated list"},
	})
}

func TestMathLimits(t *testing.T) {
	// Nesting far beyond any sane input must neither recurse deeply nor hang.
	deep := "margin-left: " + strings.Repeat("calc(", 100000) + "1px" + strings.Repeat(")", 100000)
	_ = computed(deep, "margin-left")
	wide := "margin-left: calc(" + strings.Repeat("1px + ", 200000) + "1px)"
	if got := computed(wide, "margin-left"); got != "0px" && got != "200001px" {
		t.Errorf("wide sum: %q", got)
	}
}
