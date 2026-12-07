package cond

import (
	"math"
	"testing"

	"recursiveai.org/go/onehtml/internal/css"
)

func TestContainerConditions(t *testing.T) {
	nan := math.NaN()
	both := &ContainerEnv{Width: 400, Height: 200, InlineSize: 400, BlockSize: 200}
	inline := &ContainerEnv{Width: 400, Height: nan, InlineSize: 400, BlockSize: nan}
	styled := &ContainerEnv{Width: nan, Height: nan, InlineSize: nan, BlockSize: nan,
		StyleFeature: func(t *css.Tokens, lo, hi int) (bool, bool) {
			s := t.Text(lo, hi)
			switch s {
			case "--a: 1":
				return true, true
			case "--b: 1":
				return false, true
			}
			return false, false
		}}
	for _, c := range []struct {
		q    string
		env  *ContainerEnv
		name string
		want bool
	}{
		{"(min-width: 300px)", both, "", true},
		{"(width > 400px)", both, "", false},
		{"(width >= 400px)", both, "", true},
		{"(min-height: 200px) and (max-height: 200px)", both, "", true},
		{"(aspect-ratio: 2/1)", both, "", true},
		{"(min-aspect-ratio: 3/1)", both, "", false},
		{"(orientation: landscape)", both, "", true},
		{"(orientation: portrait)", both, "", false},
		{"(width)", both, "", true},
		{"(inline-size >= 1px) and (block-size >= 1px)", both, "", true},
		{"(min-height: 1px)", inline, "", false},
		{"not (min-height: 1px)", inline, "", false}, // unknown stays unknown
		{"(min-width: 1px) or (min-height: 1px)", inline, "", true},
		{"(orientation: landscape)", inline, "", false},
		{"card (min-width: 300px)", both, "card", true},
		{"card", both, "card", true},
		{"(min-width: 10em)", &ContainerEnv{Width: 100, Height: 1, FontSize: 10}, "", true},
		{"(min-width: 11em)", &ContainerEnv{Width: 100, Height: 1, FontSize: 10}, "", false},
		{"(min-width: 100px) and (nonsense)", both, "", false},
		{"((min-width: 100px))", both, "", true},
		{"(min-width: calc(100px + 100px))", both, "", true},
		{"style(--a: 1)", styled, "", true},
		{"style(--b: 1)", styled, "", false},
		{"not style(--b: 1)", styled, "", true},
		{"style(--c: 9)", styled, "", false},
		{"not style(--c: 9)", styled, "", false}, // unknown
		{"style((--a: 1) and (--b: 1))", styled, "", false},
		{"style((--a: 1) or (--b: 1))", styled, "", true},
		{"style(not (--b: 1))", styled, "", true},
		{"style(--a: 1) and (min-width: 1px)", styled, "", false}, // no width: unknown
		{"scroll-state(stuck: top)", both, "", false},
	} {
		tk, err := css.Tokenize(c.q, nil)
		if err != nil {
			t.Fatal(err)
		}
		q, ok := ParseContainerPrelude(tk, 0, len(tk.Toks))
		if !ok {
			t.Errorf("%q: prelude rejected", c.q)
			continue
		}
		if q.Name != c.name {
			t.Errorf("%q: name %q, want %q", c.q, q.Name, c.name)
		}
		if got := ContainerMatches(tk, q, &Env{Container: c.env}); got != c.want {
			t.Errorf("%q: %v, want %v", c.q, got, c.want)
		}
	}
	for _, bad := range []string{"", "none", "and (min-width: 1px)", "or"} {
		tk, _ := css.Tokenize(bad, nil)
		if _, ok := ParseContainerPrelude(tk, 0, len(tk.Toks)); ok {
			t.Errorf("%q should not parse", bad)
		}
	}
}

// FuzzContainerCondition: any prelude parses and evaluates without a panic,
// against every container shape, and the answer is the same twice.
func FuzzContainerCondition(f *testing.F) {
	for _, s := range []string{
		"(min-width: 300px)", "card (width > 1px) and (height < 2em)", "not (orientation: portrait)",
		"style(--a: 1) or style(not (--b))", "((((width))))", "(1px < width < calc(2px * (3 + 4)))",
		"x style(--a: b c) and (aspect-ratio: 16/9)", "(inline-size: infinite) or (block-size = 0)",
	} {
		f.Add(s, 400.0, 300.0)
	}
	f.Fuzz(func(t *testing.T, src string, w, h float64) {
		tk, err := css.Tokenize(src, nil)
		if err != nil {
			return
		}
		q, ok := ParseContainerPrelude(tk, 0, len(tk.Toks))
		if !ok {
			return
		}
		for _, env := range []*ContainerEnv{
			{Width: w, Height: h, InlineSize: w, BlockSize: h, FontSize: 12},
			{Width: w, Height: math.NaN(), InlineSize: w, BlockSize: math.NaN()},
			{Width: math.NaN(), Height: math.NaN(), InlineSize: math.NaN(), BlockSize: math.NaN(),
				StyleFeature: func(t *css.Tokens, lo, hi int) (bool, bool) { return hi-lo > 3, lo%2 == 0 }},
		} {
			a := ContainerMatches(tk, q, &Env{Container: env})
			if b := ContainerMatches(tk, q, &Env{Container: env}); a != b {
				t.Fatalf("unstable: %v then %v", a, b)
			}
		}
	})
}
