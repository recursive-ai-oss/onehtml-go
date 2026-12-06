package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// A relative length in a colour channel is an invalid declaration (Color 4
// section 4): the cascade drops it and the colour stays as inherited, from a
// stylesheet and from a style attribute alike.
func TestCascadeColorChannelLength(t *testing.T) {
	for _, v := range []string{"lch(0em 0 0)", "rgb(1rem 0 0)", "lch(1vw 0 0)", "rgb(calc(1em) 0 0)",
		"color-mix(in srgb, rgb(1em 0 0), red)", "rgb(from red calc(r + 1vh) g b)"} {
		doc, err := onehtml.Parse(strings.NewReader(`<style>p{color:` + v + `}</style><p id=a>x</p><p id=b style="color:` + v + `">y</p>`))
		if err != nil {
			t.Fatal(err)
		}
		styles := doc.Style()
		for _, id := range []string{"#a", "#b"} {
			n, _ := doc.SelectFirst(id)
			if got := styles.ComputedStyle(n).Get("color"); got != "rgb(0, 0, 0)" {
				t.Errorf("%s color:%s computed %q, want the initial rgb(0, 0, 0)", id, v, got)
			}
		}
	}
}
