package accessibility_test

import (
	"runtime"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
)

// deepDoc parses markup with the depth limit lifted.
func deepDoc(t *testing.T, html string) *onehtml.Document {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(html), onehtml.WithLimits(onehtml.Limits{MaxDepth: -1}))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// everything runs the whole public surface over a document and fails when its
// names take more than the work limit or it allocates more than a page that
// size accounts for. Work that grows with the square of the page does one of
// the two; a clock would also fail on a busy machine.
func everything(t *testing.T, name, html string) *accessibility.AXTree {
	t.Helper()
	doc := deepDoc(t, html)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	tr, err := accessibility.Tree(doc)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for n := range doc.Root().Descendants() {
		if n.IsElement() {
			tr.Name(n)
			tr.Description(n)
			if seen++; seen == 5 {
				break
			}
		}
	}
	for range tr.ReadingView().Items() {
	}
	tr.NavigationLists()
	n := 0
	for range tr.Nodes() {
		n++
	}
	runtime.ReadMemStats(&after)
	// A limit reached ends the names, with one look past it per name left.
	if w := accessibility.Work(tr); w > 4<<20+doc.Len() {
		t.Errorf("%s: name work %d", name, w)
	}
	if got, limit := after.TotalAlloc-before.TotalAlloc, uint64(1<<30+4096*doc.Len()); got > limit {
		t.Errorf("%s: %d bytes allocated, more than %d for %d nodes", name, got, limit, doc.Len())
	}
	t.Logf("%s: %d nodes, work %d, %d bytes a node", name, doc.Len(), accessibility.Work(tr), (after.TotalAlloc-before.TotalAlloc)/uint64(doc.Len()))
	return tr
}

// Nothing follows input depth with the Go stack: these nest 100,000 deep.
func TestDeepNesting(t *testing.T) {
	depth := 100000
	if testing.Short() {
		depth = 20000 // the full depth runs without -short
	}
	cases := map[string]string{
		"divs":    `<button>` + strings.Repeat(`<div>`, depth) + `deep`,
		"spans":   `<button>` + strings.Repeat(`<span>`, depth) + `deep`,
		"lists":   strings.Repeat(`<ul><li>`, depth/2) + `deep`,
		"tables":  strings.Repeat(`<table><tr><td>`, 10000) + `deep`,
		"label":   `<input id=i><label for=i>` + strings.Repeat(`<span>`, depth) + `deep`,
		"legends": strings.Repeat(`<fieldset><legend>`, 3000) + `deep`,
		"hidden":  strings.Repeat(`<div aria-hidden=true>`, depth) + `deep`,
	}
	for name, html := range cases {
		t.Run(name, func(t *testing.T) { everything(t, name, html) })
	}
}

// A name reaches text 100,000 elements down.
func TestDeepName(t *testing.T) {
	depth := 100000
	if testing.Short() {
		depth = 20000 // the full depth runs without -short
	}
	tr := everything(t, "deep name", `<button id=b>`+strings.Repeat(`<span>`, depth)+`deep`)
	if got := byID(t, tr, "b").Name(); got != "deep" {
		t.Errorf("name = %q, want deep", got)
	}
}

// aria-owns chains and aria-labelledby chains 100,000 long, and loops.
func TestAdversarialReferences(t *testing.T) {
	n := 100000
	if testing.Short() {
		n = 20000
	}
	var owns, labels, loop strings.Builder
	for i := 0; i < n; i++ {
		next := ""
		if i+1 < n {
			next = ` aria-owns=o` + itoa(i+1)
		}
		owns.WriteString(`<div id=o` + itoa(i) + next + `></div>`)
		l := ""
		if i+1 < n {
			l = ` aria-labelledby=l` + itoa(i+1)
		}
		labels.WriteString(`<div id=l` + itoa(i) + l + `>t` + itoa(i) + `</div>`)
		loop.WriteString(`<div id=c` + itoa(i) + ` aria-labelledby="c` + itoa((i+1)%n) + ` c` + itoa((i+7)%n) + `" aria-owns="c` + itoa((i+3)%n) + `">x</div>`)
	}
	for name, html := range map[string]string{
		"owns chain":   owns.String() + `text`,
		"label chain":  labels.String(),
		"mutual loops": loop.String(),
	} {
		t.Run(name, func(t *testing.T) { everything(t, name, html) })
	}
}

func itoa(i int) string {
	var b [20]byte
	p := len(b)
	if i == 0 {
		return "0"
	}
	for ; i > 0; i /= 10 {
		p--
		b[p] = byte('0' + i%10)
	}
	return string(b[p:])
}
