package cond

import "testing"

// The math functions beyond calc, min, max, clamp, sign and abs evaluate in
// media feature values, with the type rules of Values 4 section 10.
func TestMediaMathFunctions(t *testing.T) {
	env := &Env{Width: 1000, Height: 600}
	cases := []struct {
		q    string
		want bool
	}{
		{"(width = round(1004px, 100px))", true},
		{"(width = round(up, 901px, 100px))", true},
		{"(width = round(down, 1099px, 100px))", true},
		{"(width = round(to-zero, 1099px, 500px))", true},
		{"(width = round(nearest, 950px, 100px))", true}, // a tie goes up
		{"(width = round(1000.4px, 1px) * 1)", false},    // not a lone function
		{"(min-color: round(9))", false},
		{"(color = round(7.6))", true},
		{"(width = round(1000px))", false},    // B may be left out only for a number
		{"(width = round(1000px, 3))", false}, // mixed types
		{"(width = mod(2000px, 1500px) * 2)", false},
		{"(width = mod(1500px, 1000px) + 500px)", false},
		{"(width = calc(mod(-100px, 300px) + 800px))", true},  // sign of the divisor
		{"(width = calc(rem(-100px, 300px) + 1100px))", true}, // sign of the dividend
		{"(width = calc(1000px * sin(90deg)))", true},
		{"(width = calc(1000px * cos(0)))", true},
		{"(width = calc(1000px * tan(0deg) + 1000px))", true},
		{"(width = calc(100px * (2 * asin(1) / 1rad) / 1))", false},
		{"(width = calc(1px * round(atan2(1, 1) / 1deg)))", false},
		{"(width = calc(1px * round(atan2(1, 1) / 1deg) * 1000 / 45))", true},
		{"(width = calc(round(atan(1) / 1turn * 8) * 1000px))", true},
		{"(width = calc(pow(10, 3) * 1px))", true},
		{"(width = calc(sqrt(10000) * 10px))", true},
		{"(width = calc(hypot(600px, 800px)))", true},
		{"(width = calc(round(exp(log(1000))) * 1px))", true},
		{"(width = calc(log(8, 2) * 1000px / 3))", true},
		{"(width = calc(pi * 0px + 1000px))", true},
		{"(width = calc(round(e * 1000) * 1px))", false},
		{"(width = calc(round(e * 1000) * 1px - 2718px + 1000px))", true},
		{"(min-width: calc(infinity * 1px))", false}, // the largest length
		{"(max-width: calc(infinity * 1px))", true},
		{"(width = calc(NaN * 1px))", false},
		{"(min-width: calc(NaN * 1px))", true}, // NaN is zero
		{"(width = pow(10px, 2))", false},
		{"(width = sqrt(100px))", false},
		{"(width = sin(1px))", false},
		{"(width = hypot(600px, 8))", false},
		{"(width = atan2(1px, 1))", false},
		{"(width = mod(1px))", false},
		{"(width = round(foo, 1px, 1px))", false},
		{"(round(900px, 1000px) <= width <= round(1100px, 1000px))", true},
		{"(aspect-ratio = round(5, 5) / hypot(5))", false},
		{"(max-resolution: round(up, 1.5dppx, 1dppx))", true},
		{"(min-resolution: round(up, 1.5dppx, 1dppx))", false},
	}
	for _, c := range cases {
		if got := MatchesText(c.q, env); got != c.want {
			t.Errorf("%s = %v, want %v", c.q, got, c.want)
		}
	}
}
