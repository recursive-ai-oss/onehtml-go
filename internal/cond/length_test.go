package cond

import (
	"strings"
	"testing"
)

func TestMediaLengths(t *testing.T) {
	env := &Env{Width: 1000, Height: 600}
	cases := []struct {
		q    string
		want bool
	}{
		{"(min-width: 50vw)", true},
		{"(min-width: 101vw)", false},
		{"(height = 100vh)", true},
		{"(width = 100dvw) and (height = 100lvh)", true},
		{"(width = 100vmax) and (height = 100vmin)", true},
		{"(min-width: calc(400px + 400px))", true},
		{"(min-width: calc(400px + 700px))", false},
		{"(min-width: calc(400px+400px))", false}, // the operators need white space
		{"(width = calc(2 * (100px + 100px) + 600px))", true},
		{"(width = calc(2000px / 2))", true},
		{"(width = calc(10px * 100))", true},
		{"(width = calc(10px * 100px))", false}, // length times length
		{"(min-width: calc(400px + 4))", false}, // length plus number
		{"(min-width: calc(50% + 1px))", false}, // a percentage is not a length here
		{"(width = min(1200px, 1000px))", true},
		{"(width = max(10px, 1000px))", true},
		{"(width = clamp(10px, 5000px, 1000px))", true},
		{"(min(1px, 2px) < width)", true},
		{"(calc(400px + 400px) <= width <= calc(1000px + 1px))", true},
		{"(min-width: calc(60em + 1px))", true},
	}
	for _, c := range cases {
		if got := MatchesText(c.q, env); got != c.want {
			t.Errorf("%s = %v, want %v", c.q, got, c.want)
		}
	}
}

// Nesting follows a counter, not the input: a hostile query neither recurses
// deeply nor matches.
func TestMediaLengthsDeepNesting(t *testing.T) {
	for _, q := range []string{
		"(min-width: " + strings.Repeat("calc(", 100000) + "1px" + strings.Repeat(")", 100000) + ")",
		"(min-width: calc(" + strings.Repeat("(", 100000) + "1px" + strings.Repeat(")", 100000) + "))",
		"(min-width: " + strings.Repeat("min(1px, ", 100000) + "1px" + strings.Repeat(")", 100000) + ")",
	} {
		if MatchesText(q, &Env{}) {
			t.Errorf("a query nested %d deep matched", 100000)
		}
	}
}
