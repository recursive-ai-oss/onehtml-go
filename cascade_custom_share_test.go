package onehtml_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// An element that sets one custom property of its own does not copy the
// thousands it inherits.
func TestCustomPropertiesAreSharedWithTheParent(t *testing.T) {
	const props, depth = 4000, 400
	var b strings.Builder
	b.WriteString("<style>:root{")
	for i := range props {
		b.WriteString("--p" + strconv.Itoa(i) + ":" + strconv.Itoa(i) + ";")
	}
	b.WriteString("}div{--own:var(--p7)}</style>" + strings.Repeat("<div>", depth))
	doc, err := onehtml.ParseBytes([]byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	var divs []onehtml.Node
	for n := range doc.Nodes() {
		if n.Kind() == onehtml.ElementNode && n.Name() == "div" {
			divs = append(divs, n)
		}
	}
	st := doc.Style()
	st.ComputedStyle(divs[0].Parent())
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for _, n := range divs {
		st.ComputedStyle(n)
	}
	runtime.ReadMemStats(&after)
	if per := (after.TotalAlloc - before.TotalAlloc) / uint64(len(divs)); per > 16<<10 {
		t.Errorf("%d bytes allocated per element", per)
	}
	last := st.ComputedStyle(divs[len(divs)-1])
	if got := len(last.CustomNames()); got != props+1 {
		t.Errorf("%d names, want %d", got, props+1)
	}
	if got := last.Get("--own"); got != "7" {
		t.Errorf("--own = %q", got)
	}
}
