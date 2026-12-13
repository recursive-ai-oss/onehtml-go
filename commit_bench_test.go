package onehtml

import (
	"fmt"
	"strings"
	"testing"
)

// listPage is a list of n rows, each an item holding a span holding text:
// three nodes a row.
func listPage(n int) string {
	var b strings.Builder
	b.WriteString("<!doctype html><ul id=list>")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, `<li id=r%d class=row><span>row %d</span></li>`, i, i)
	}
	b.WriteString("</ul>")
	return b.String()
}

func benchByID(b *testing.B, d *Document, id string) Node {
	b.Helper()
	n := d.ElementByID(id)
	if !n.Valid() {
		b.Fatalf("no #%s", id)
	}
	return n
}

// BenchmarkCommitValues measures a commit that changes only a character of
// text, or only the value of an attribute, on a page of about 50,000 nodes.
func BenchmarkCommitValues(b *testing.B) {
	d, err := ParseBytes([]byte(listPage(16000)))
	if err != nil {
		b.Fatal(err)
	}
	d.ElementByID("r5") // build the ID index once
	b.Run("text", func(b *testing.B) {
		b.ReportAllocs()
		cur := d
		i := 0
		for b.Loop() {
			i++
			t := benchByID(b, cur, "r7").FirstChild().FirstChild()
			ed := cur.Edit()
			if err := ed.ReplaceText(t, fmt.Sprint("row ", i%10)); err != nil {
				b.Fatal(err)
			}
			ed.Commit()
			cur = ed.Document()
		}
	})
	b.Run("attribute", func(b *testing.B) {
		b.ReportAllocs()
		cur := d
		i := 0
		for b.Loop() {
			i++
			ed := cur.Edit()
			if err := ed.SetAttribute(benchByID(b, cur, "r7"), "class", fmt.Sprint("row c", i%10)); err != nil {
				b.Fatal(err)
			}
			ed.Commit()
			cur = ed.Document()
		}
	})
}

// BenchmarkCommitRowInsert measures inserting one row into a list of 20,000
// rows and removing it again, alternately.
func BenchmarkCommitRowInsert(b *testing.B) {
	d, err := ParseBytes([]byte(listPage(20000)))
	if err != nil {
		b.Fatal(err)
	}
	d.ElementByID("r5")
	b.ReportAllocs()
	cur := d
	i := 0
	for b.Loop() {
		i++
		ed := cur.Edit()
		if i%2 == 1 {
			if err := ed.InsertHTMLBefore(benchByID(b, cur, "r10000"), `<li id=new class=row><span>new</span></li>`); err != nil {
				b.Fatal(err)
			}
		} else if err := ed.Remove(benchByID(b, cur, "new")); err != nil {
			b.Fatal(err)
		}
		ed.Commit()
		cur = ed.Document()
	}
}
