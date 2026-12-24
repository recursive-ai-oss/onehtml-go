package validation

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func checked(t *testing.T, html string) *Report {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	r, err := Check(doc)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Saving suggested edits reads no more than its budget of the targets' paths
// and text; the rest are left out, and the others are kept.
func TestSavedEditsAreBounded(t *testing.T) {
	r := checked(t, `<html><title>t</title><body>`+strings.Repeat("<x-"+strings.Repeat("a", 400)+">", 10)+strings.Repeat("<b tabindex=2>x</b>", 6000))
	total := len(r.SuggestedEdits())
	saved := len(r.SuggestedEditFile().Edits)
	if total < 6000 || saved == 0 || saved >= total {
		t.Errorf("%d of %d suggested edits saved", saved, total)
	}
}

// Each SARIF fix rewrites the document, so a large page with many
// suggestions gets fixes for the first of them only.
func TestSARIFFixesAreBounded(t *testing.T) {
	r := checked(t, `<html><title>t</title><body><!--`+strings.Repeat("x", 1<<21)+`-->`+strings.Repeat("<b tabindex=2>x</b>", 100))
	var buf bytes.Buffer
	if err := r.WriteSARIF(&buf); err != nil {
		t.Fatal(err)
	}
	var log struct {
		Runs []struct {
			Results []struct {
				Fixes []json.RawMessage `json:"fixes"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(buf.Bytes(), &log); err != nil {
		t.Fatal(err)
	}
	fixes := 0
	for _, res := range log.Runs[0].Results {
		fixes += len(res.Fixes)
	}
	if fixes == 0 || fixes > maxFixWork>>21 {
		t.Errorf("%d fixes for a 2 MiB page", fixes)
	}
}

func TestLineColumnsOnLongLines(t *testing.T) {
	src := "<p>a\n" + strings.Repeat("é😀x", 500) + "<b>\r\nz"
	doc, err := onehtml.ParseBytes([]byte(src), onehtml.WithEncoding("utf-8"))
	if err != nil {
		t.Fatal(err)
	}
	li := newLineIndex(doc)
	line, col := 1, 1
	for off, c := range src {
		if gl, gc := li.pos(off); gl != line || gc != col {
			t.Fatalf("offset %d: %d:%d, want %d:%d", off, gl, gc, line, col)
		}
		switch {
		case c == '\n':
			line, col = line+1, 1
		case c >= 0x10000:
			col += 2
		case c != '\r':
			col++
		default:
			col++
		}
	}
}

// The ancestors that decide a result's task impact and the language of a text
// are looked for once, however many results and texts lie below them.
func TestAncestorAnswersAreKept(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(`<html lang=en><dialog><form>` + strings.Repeat(`<div>`, 500) + `<b>x</b><i>y</i>`))
	if err != nil {
		t.Fatal(err)
	}
	var b, i onehtml.Node
	for n := range doc.Nodes() {
		switch {
		case n.Is("b"):
			b = n
		case n.Is("i"):
			i = n
		}
	}
	p := &Page{Doc: doc}
	if got := enclosingTask(p, b); got != "form" {
		t.Errorf("task of b: %q, want the nearer form", got)
	}
	if o := langOwner(p, b); !o.Is("html") {
		t.Errorf("language owner %q", o.Name())
	}
	tasks, owners := len(p.tasks), len(p.owners)
	if enclosingTask(p, i) != "form" || !langOwner(p, i).Is("html") || len(p.tasks) != tasks || len(p.owners) != owners+1 {
		t.Errorf("a sibling walked again: %d then %d tasks, %d then %d owners", tasks, len(p.tasks), owners, len(p.owners))
	}
}

// rowBest answers as a walk over every row of every range would.
func TestRowBest(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	more := func(a, b int) bool { return a > b }
	for range 2000 {
		rows := 1 + rnd.Intn(12)
		span := func() (int, int) {
			r0 := rnd.Intn(rows)
			if rnd.Intn(3) == 0 {
				return r0, rows
			}
			return r0, r0 + 1 + rnd.Intn(rows-r0)
		}
		b, want := newRowBest(rows, more), map[int]int{}
		for range rnd.Intn(6) {
			r0, r1 := span()
			v := rnd.Intn(100)
			b.cover(r0, r1, v)
			for r := r0; r < r1; r++ {
				if old, ok := want[r]; !ok || v > old {
					want[r] = v
				}
			}
		}
		b.done()
		for range 10 {
			r0, r1 := span()
			best, found := 0, false
			for r := r0; r < r1; r++ {
				if v, ok := want[r]; ok && (!found || v > best) {
					best, found = v, true
				}
			}
			if v, ok := b.best(r0, r1); ok != found || ok && v != best {
				t.Fatalf("rows %d..%d of %d: %d %v, want %d %v", r0, r1, rows, v, ok, best, found)
			}
		}
	}
}

// The grids of a page are laid out once, and the td of a row is looked for
// once however many th ask.
func TestTableRulesShareTheirWork(t *testing.T) {
	r := checked(t, `<title>t</title><table><tr>`+strings.Repeat(`<th>a`, 3000)+`<tr><th rowspan=0>b<td>c<tr><td>d`)
	if len(r.Results) == 0 {
		t.Fatal("no results")
	}
	doc, _ := onehtml.ParseBytes([]byte(`<table><tr><th>a<th>b<td>c`))
	p := &Page{Doc: doc, Styles: doc.Style()}
	first, second := scanGrids(p), scanGrids(p)
	if len(first) != 1 || &first[0] != &second[0] || len(p.dataRows) != 1 {
		t.Errorf("%d grids, %d rows looked at", len(first), len(p.dataRows))
	}
}

func TestFindingNameIsShortened(t *testing.T) {
	for in, want := range map[string]int{strings.Repeat("a", 1024): 1024, strings.Repeat("a", 5000): 1024 + 3, strings.Repeat("😀", 600): 512*4 + 3} {
		if got := len(shortName(in)); got != want {
			t.Errorf("%d bytes shortened to %d, want %d", len(in), got, want)
		}
	}
}
