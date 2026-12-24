package accessibility

import (
	"runtime"
	"strings"
	"testing"
)

// Cells that span a thousand columns and many rows are not marked slot by
// slot, and the td of a wide row is looked for once, not once per th.
func TestTableWork(t *testing.T) {
	tr := nameTree(t, `<table>`+strings.Repeat(`<tr><td colspan=1000 rowspan=65534>x</td><th>a</th></tr>`, 500))
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	tr.ReadingView()
	runtime.ReadMemStats(&b)
	if got := b.TotalAlloc - a.TotalAlloc; got > 4<<20 {
		t.Errorf("%d bytes allocated to read 500 spanning rows", got)
	}

	for want, html := range map[string]string{
		"columnheader": `<table><tr>` + strings.Repeat(`<th>a`, 200),
		"rowheader":    `<table><tr>` + strings.Repeat(`<th>a`, 200) + `<td>b`,
	} {
		tr = nameTree(t, html)
		heads := 0
		for n := range tr.Nodes() {
			if n.Role() == want {
				heads++
			}
		}
		kept := 0
		tr.dataRows.Range(func(_, _ any) bool { kept++; return true })
		if heads != 200 || kept != 1 {
			t.Errorf("%s: %d header cells, %d rows kept", want, heads, kept)
		}
	}
}
