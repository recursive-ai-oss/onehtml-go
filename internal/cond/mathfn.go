package cond

import (
	"math"

	"recursiveai.org/go/onehtml/internal/css"
)

// angleRad converts an angle to radians.
func angleRad(n float64, unit string) (float64, bool) {
	switch css.ASCIILower(unit) {
	case "rad":
		return n, true
	case "deg":
		return n * math.Pi / 180, true
	case "grad":
		return n * math.Pi / 200, true
	case "turn":
		return n * 2 * math.Pi, true
	}
	return 0, false
}

// stepFn evaluates the stepped-value, trigonometric, exponential and
// sign-related functions of Values 4 sections 10.3 to 10.6 whose arguments lie
// in tokens [lo, hi) of the function at token i. Argument types follow the
// grammar: round, mod, rem, hypot and atan2 take arguments of one type; the
// trigonometric functions take a number or an angle; the exponential ones
// take numbers.
func stepFn(t *css.Tokens, i, lo, hi int, env *Env, depth int) (mv, bool) {
	name := css.ASCIILower(t.Value(i))
	strategy := "nearest"
	var args []mv
	bad, first := false, true
	t.SplitComma(lo, hi, func(a, b int) bool {
		a, b = t.TrimWS(a, b)
		if first && name == "round" && b == a+1 && t.Kind(a) == css.Ident {
			switch s := css.ASCIILower(t.Value(a)); s {
			case "nearest", "up", "down", "to-zero":
				strategy = s
				first = false
				return true
			}
		}
		first = false
		r, ok := sum(t, a, b, env, depth+1)
		if !ok || len(args) >= 64 {
			bad = true
			return false
		}
		args = append(args, r)
		return true
	})
	if bad || len(args) == 0 {
		return mv{}, false
	}
	same := true
	for _, a := range args[1:] {
		same = same && a.d == args[0].d
	}
	num := func(r mv) bool { return r.d == dimNum }
	switch name {
	case "round":
		if len(args) > 2 || !same && len(args) == 2 {
			return mv{}, false
		}
		step := mv{1, dimNum}
		if len(args) == 2 {
			step = args[1]
		} else if !num(args[0]) {
			return mv{}, false // B may be left out only for a number
		}
		return mv{roundTo(strategy, args[0].v, step.v), args[0].d}, true
	case "mod", "rem":
		if len(args) != 2 || !same {
			return mv{}, false
		}
		a, b := args[0].v, args[1].v
		switch {
		case b == 0 || math.IsInf(a, 0) || math.IsNaN(a) || math.IsNaN(b):
			a = math.NaN()
		case math.IsInf(b, 0):
			if name == "mod" && (a < 0) != (b < 0) && a != 0 {
				a = math.NaN()
			}
		case name == "rem":
			a = math.Mod(a, b)
		default:
			a = math.Mod(a, b)
			if a != 0 && (a < 0) != (b < 0) {
				a += b
			}
		}
		return mv{a, args[0].d}, true
	case "sin", "cos", "tan":
		if len(args) != 1 || !num(args[0]) && args[0].d != dimAng {
			return mv{}, false
		}
		x := args[0].v
		switch name {
		case "sin":
			x = math.Sin(x)
		case "cos":
			x = math.Cos(x)
		default:
			x = math.Tan(x)
		}
		return mv{x, dimNum}, true
	case "asin", "acos", "atan":
		if len(args) != 1 || !num(args[0]) {
			return mv{}, false
		}
		x := args[0].v
		switch name {
		case "asin":
			x = math.Asin(x)
		case "acos":
			x = math.Acos(x)
		default:
			x = math.Atan(x)
		}
		return mv{x, dimAng}, true
	case "atan2":
		if len(args) != 2 || !same {
			return mv{}, false
		}
		return mv{math.Atan2(args[0].v, args[1].v), dimAng}, true
	case "pow":
		if len(args) != 2 || !num(args[0]) || !num(args[1]) {
			return mv{}, false
		}
		return mv{math.Pow(args[0].v, args[1].v), dimNum}, true
	case "sqrt", "exp":
		if len(args) != 1 || !num(args[0]) {
			return mv{}, false
		}
		if name == "sqrt" {
			return mv{math.Sqrt(args[0].v), dimNum}, true
		}
		return mv{math.Exp(args[0].v), dimNum}, true
	case "hypot":
		if !same {
			return mv{}, false
		}
		sq := 0.0
		for _, a := range args {
			sq += a.v * a.v
		}
		return mv{math.Sqrt(sq), args[0].d}, true
	case "log":
		if len(args) > 2 || !num(args[0]) || len(args) == 2 && !num(args[1]) {
			return mv{}, false
		}
		if len(args) == 2 {
			return mv{math.Log(args[0].v) / math.Log(args[1].v), dimNum}, true
		}
		return mv{math.Log(args[0].v), dimNum}, true
	}
	return mv{}, false
}

// roundTo rounds a to a multiple of b by the strategy (Values 4 section
// 10.3). A zero step or an infinite a is NaN; an infinite step rounds to zero
// or to an infinity by the direction.
func roundTo(strategy string, a, b float64) float64 {
	b = math.Abs(b)
	switch {
	case math.IsNaN(a) || math.IsNaN(b) || b == 0 || math.IsInf(a, 0):
		return math.NaN()
	case math.IsInf(b, 0):
		switch {
		case a == 0:
			return a
		case strategy == "up" && a > 0:
			return math.Inf(1)
		case strategy == "down" && a < 0:
			return math.Inf(-1)
		case strategy == "up" && a < 0, strategy == "to-zero" && a < 0, strategy == "nearest" && a < 0:
			return math.Copysign(0, -1)
		}
		return 0
	}
	lo := math.Floor(a/b) * b
	hi := lo + b
	switch strategy {
	case "up":
		return math.Ceil(a/b) * b
	case "down":
		return lo
	case "to-zero":
		return math.Trunc(a/b) * b
	}
	// Nearest; a tie goes to the multiple closer to positive infinity.
	if a-lo < hi-a {
		return lo
	}
	return hi
}
