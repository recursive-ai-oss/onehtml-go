package onehtml

import (
	"runtime"
	"strings"
	"testing"
)

// The kinds the user agent sheet styles on every element (::search-text) are
// left out: those styles exist, so they are kept.
var everyPseudoKind = []string{
	"before", "after", "marker", "placeholder", "first-line", "first-letter", "backdrop",
	"selection", "target-text", "spelling-error", "grammar-error",
	"highlight(a)", "highlight(b)", "file-selector-button", "details-content", "column", "column::scroll-marker",
	"scroll-marker", "scroll-marker-group", "slider-thumb", "slider-track", "slider-fill", "checkmark", "picker-icon",
	"scroll-button(up)", "scroll-button(next)",
}

func heapInUse() uint64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// A style the page does not have costs next to nothing to remember: asking
// every pseudo-element kind of every element of a long list keeps a few bytes
// per element, not an entry per kind.
func TestAbsentPseudoStylesRetainLittle(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("<style>li::before{content:'x'}</style><ul>")
	for range 5000 {
		sb.WriteString("<li>row")
	}
	d, s := parseStyled(t, sb.String())
	var els []Node
	for x := range d.Root().Descendants() {
		if x.Kind() == ElementNode {
			els = append(els, x)
			s.ComputedStyle(x).Get("display")
		}
	}
	before := heapInUse()
	for _, e := range els {
		for _, k := range everyPseudoKind {
			s.PseudoStyle(e, k)
		}
	}
	after := heapInUse()
	runtime.KeepAlive(s)
	per := float64(int64(after)-int64(before)) / float64(len(els))
	t.Logf("%d elements, %d kinds: %.1f bytes retained per element", len(els), len(everyPseudoKind), per)
	if per > 16 {
		t.Errorf("retained %.1f bytes per element for styles that are absent, want at most 16", per)
	}
}

// Asking again for a style that is absent allocates nothing.
func TestAbsentPseudoStyleLookupAllocates0(t *testing.T) {
	d, s := parseStyled(t, "<ul><li id=a>row</ul>")
	var li Node
	for x := range d.Root().Descendants() {
		if x.Kind() == ElementNode && x.Is("li") {
			li = x
		}
	}
	for _, k := range []string{"selection", "target-text", "highlight(a)"} {
		s.PseudoStyle(li, k)
		if n := testing.AllocsPerRun(50, func() { s.PseudoStyle(li, k) }); n != 0 {
			t.Errorf("PseudoStyle(%q) of an absent style allocates %v times", k, n)
		}
	}
}
