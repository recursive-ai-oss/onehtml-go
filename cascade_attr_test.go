package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

func TestTypedAttr(t *testing.T) {
	cases := []styleCase{
		{"color type", `<style>#x{background: attr(data-test type(<color>))}</style><span id=x data-test=green>`, "x", "background-color", "rgb(0, 128, 0)"},
		{"length invalid cast uses the fallback", `<style>#x{width: attr(data-test type(<length>), 200px)}</style><div id=x data-test=qqffuutt>`, "x", "width", "200px"},
		{"unit keyword", `<style>div{width: attr(w px)}</style><div id=x w=40>`, "x", "width", "40px"},
		{"attribute name is case-insensitive in HTML", `<style>div{width: attr(W px)}</style><div id=x w=40>`, "x", "width", "40px"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}

	t.Run("pseudo-element", func(t *testing.T) {
		doc, st := styled(t, `<style>div::before{content: attr(title)}</style><div id=x title=hi>`, onehtml.StyleContext{})
		ps := st.PseudoStyle(byID(t, doc, "x"), "before")
		if got := ps.Get("content"); got != `"hi"` {
			t.Errorf("content = %q", got)
		}
	})

	// attr-style-sharing-3: the same rule, one element with the attribute and one without.
	t.Run("style sharing", func(t *testing.T) {
		doc, st := styled(t, `<style>span{background-color: attr(data-foo type(<color>))}</style><span id=a data-foo=green></span><span id=b></span><span id=c data-foo=green></span>`, onehtml.StyleContext{})
		for id, want := range map[string]string{"a": "rgb(0, 128, 0)", "b": "rgba(0, 0, 0, 0)", "c": "rgb(0, 128, 0)"} {
			if got := st.ComputedStyle(byID(t, doc, id)).Get("background-color"); got != want {
				t.Errorf("%s: %q, want %q", id, got, want)
			}
		}
	})
}

// The conditions and features added to the cascade, read through a document.
func TestCompatibilityConditions(t *testing.T) {
	const el = `<p id=x>`
	for _, c := range []struct {
		name, css, want string
		dpr             float64
	}{
		{"webkit min dpr holds", `@media (-webkit-min-device-pixel-ratio: 2){p{text-indent:1px}}`, "1px", 2},
		{"webkit min dpr fails", `@media (-webkit-min-device-pixel-ratio: 2){p{text-indent:1px}}`, "0px", 1},
		{"webkit max dpr", `@media (-webkit-max-device-pixel-ratio: 1.5){p{text-indent:1px}}`, "1px", 1},
		{"webkit dpr equality", `@media (-webkit-device-pixel-ratio: 2){p{text-indent:1px}}`, "1px", 2},
		{"font-tech", `@supports font-tech(color-COLRv1){p{text-indent:1px}}`, "1px", 1},
		{"font-tech unknown", `@supports font-tech(bogus){p{text-indent:1px}}`, "0px", 1},
		{"font-format", `@supports font-format(woff2){p{text-indent:1px}}`, "1px", 1},
		{"masonry is not a track list", `@supports (grid-template-columns: masonry){p{text-indent:1px}}`, "0px", 1},
		{"masonry declaration dropped", `p{grid-template-columns: 1px; grid-template-columns: masonry}`, "", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, `<style>`+c.css+`</style>`+el, onehtml.StyleContext{DevicePixelRatio: c.dpr})
			cs := st.ComputedStyle(byID(t, doc, "x"))
			if c.want == "" {
				if got := cs.Get("grid-template-columns"); got != "1px" {
					t.Errorf("grid-template-columns = %q, want 1px", got)
				}
				return
			}
			if got := cs.Get("text-indent"); got != c.want {
				t.Errorf("text-indent = %q, want %q", got, c.want)
			}
		})
	}
}

func TestMulticolAndCurrentColor(t *testing.T) {
	for _, c := range []styleCase{
		{"columns shorthand", `<style>#x{columns: 3 100px}</style><div id=x>`, "x", "column-count", "3"},
		{"column-width", `<style>#x{columns: 3 100px}</style><div id=x>`, "x", "column-width", "100px"},
		{"zero count is invalid", `<style>#x{column-count:2;column-count:0}</style><div id=x>`, "x", "column-count", "2"},
		{"currentcolor border follows color", `<style>#x{color:red;border:1px solid}#y{color:blue}</style><div id=x><p id=y>`, "x", "border-top-color", "rgb(255, 0, 0)"},
		{"explicit currentcolor inherits as a keyword", `<style>#x{color:red;border:1px solid currentcolor}#y{color:blue;border-top-color:inherit}</style><div id=x><p id=y>`, "y", "border-top-color", "rgb(0, 0, 255)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}
