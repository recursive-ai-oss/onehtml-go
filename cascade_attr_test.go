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
