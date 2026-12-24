package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// The browser names of the parts of a color input and of a scroll bar select
// their pseudo-elements, so that the rules are not dropped.
func TestWebkitColorAndScrollbarParts(t *testing.T) {
	for _, name := range []string{"color-swatch-wrapper", "color-swatch", "scrollbar", "scrollbar-thumb", "scrollbar-track", "scrollbar-corner"} {
		part := "-webkit-" + name
		doc, st := styled(t, "<style>#d::"+part+" { color: green }</style><div id=d></div>", onehtml.StyleContext{})
		ps := st.PseudoStyle(byID(t, doc, "d"), part)
		if ps == nil || ps.Get("color") != "rgb(0, 128, 0)" {
			t.Errorf("::%s: style %v", part, ps)
		}
	}
}
