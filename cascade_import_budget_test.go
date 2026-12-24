package onehtml_test

import (
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// A sheet that imports ten more of itself, level after level, stops at the
// bytes brought in, not at thousands of sheets of them.
func TestMaxImportedBytes(t *testing.T) {
	var b strings.Builder
	for i := range 10 {
		fmt.Fprintf(&b, "@import '%d';", i)
	}
	b.WriteString(strings.Repeat("a{color:red}", 1000))
	sheet := []byte(b.String())
	calls := 0
	doc, err := onehtml.ParseBytes([]byte("<style>@import 'x';</style><a></a>"))
	if err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{0, 2 * len(sheet)} {
		calls = 0
		st := doc.Style(onehtml.WithStylesheetResolver(func(string) ([]byte, bool) { calls++; return sheet, true }),
			onehtml.WithStyleLimits(onehtml.StyleLimits{MaxImportedBytes: limit}))
		want := 4<<20/len(sheet) + 1 // the user agent sheet is apart
		if limit != 0 {
			want = 3
		}
		if got := len(st.Sheets()); got > want+1 || calls > want+200 {
			t.Errorf("limit %d: %d sheets after %d calls, want about %d", limit, got, calls, want)
		}
		found := false
		for _, d := range st.Diagnostics() {
			found = found || d.Kind == onehtml.DiagLimit
		}
		if !found {
			t.Errorf("limit %d: no limit diagnostic in %d", limit, len(st.Diagnostics()))
		}
	}
}
