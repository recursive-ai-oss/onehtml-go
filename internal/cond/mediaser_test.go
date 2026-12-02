package cond

import (
	"testing"

	"recursiveai.org/go/onehtml/internal/css"
)

func TestSerializeMediaList(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"  ", ""},
		{"SCREEN AND (MIN-WIDTH:100px)", "screen and (min-width: 100px)"},
		{"not (color)", "not (color)"},
		{"(400px<=width<=800px)", "(400px <= width <= 800px)"},
		{"(aspect-ratio:16/9)", "(aspect-ratio: 16 / 9)"},
		{"screen,print", "screen, print"},
		{",", "not all, not all"},
		{" foo,", "foo, not all"},
		{"(color", "(color)"},
		{"color)", "not all"},
		{"only (color)", "not all"},
		{"screen and", "not all"},
		{"(color) and (hover) or (grid)", "not all"},
		{"(min-resolution: calc(1x))", "(min-resolution: calc(1dppx))"},
		{"(resolution: calc(1x + 2x))", "(resolution: calc(3dppx))"},
		{"(width: calc(1em + 2px))", "(width: calc(1em + 2px))"},
	} {
		tk, err := css.Tokenize(c.in, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := SerializeMediaList(tk, 0, len(tk.Toks)); got != c.want {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}

func TestEnvFeatures(t *testing.T) {
	for _, c := range []struct {
		q    string
		env  Env
		want bool
	}{
		{"(resolution: 2dppx)", Env{DevicePixelRatio: 2}, true},
		{"(min-resolution: 192dpi)", Env{DevicePixelRatio: 2}, true},
		{"(monochrome)", Env{HasColorBits: true}, true},
		{"(color)", Env{HasColorBits: true}, false},
		{"(min-color: 10)", Env{HasColorBits: true, ColorBits: 10}, true},
		{"(hover: none)", Env{Hover: "none"}, true},
		{"(any-pointer: fine)", Env{AnyPointer: "coarse"}, false},
		{"(prefers-reduced-transparency: reduce)", Env{ReducedTransparency: true}, true},
		{"(prefers-reduced-data)", Env{ReducedData: true}, true},
	} {
		if got := MatchesText(c.q, &c.env); got != c.want {
			t.Errorf("%s: got %v, want %v", c.q, got, c.want)
		}
	}
}
