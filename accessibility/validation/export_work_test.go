package validation

import (
	"bytes"
	"encoding/json"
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
