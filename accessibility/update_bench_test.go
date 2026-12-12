package accessibility

import (
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// benchPage builds a page of about n DOM nodes: a labelled form, a link list
// and a table, the mix a real application page has.
func benchPage(n int) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><title>t</title><nav><ul id=list>`)
	items := n / 6
	for i := 0; i < items; i++ {
		fmt.Fprintf(&b, `<li><a href="/p/%d">Item <b>%d</b></a></li>`, i, i)
	}
	b.WriteString(`</ul></nav><form id=f>`)
	for i := 0; i < items/4; i++ {
		fmt.Fprintf(&b, `<div><label for=i%d>Field %d</label><input id=i%d value=v><span id=h%d>hint %d</span></div>`, i, i, i, i, i)
	}
	b.WriteString(`</form><p id=para>Some text</p><div id=box aria-label="box">content</div>`)
	return b.String()
}

func benchSetup(b *testing.B, n int) (*onehtml.Document, *AXTree) {
	b.Helper()
	doc, err := onehtml.ParseBytes([]byte(benchPage(n)))
	if err != nil {
		b.Fatal(err)
	}
	t, err := Tree(doc)
	if err != nil {
		b.Fatal(err)
	}
	return doc, t
}

func benchID(b *testing.B, d *onehtml.Document, id string) onehtml.Node {
	for n := range d.Root().Descendants() {
		if v, ok := n.Get("id"); ok && v == id {
			return n
		}
	}
	b.Fatalf("no #%s", id)
	return onehtml.Node{}
}

// BenchmarkUpdateAttribute times one aria-label edit on a page of about 5,000
// nodes: the edit, the restyle and the tree update.
func BenchmarkUpdateAttribute(b *testing.B) {
	doc, tree := benchSetup(b, 5000)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		nd, cs, err := doc.Apply(onehtml.SetAttribute(benchID(b, doc, "box"), "aria-label", fmt.Sprint("v", i)))
		if err != nil {
			b.Fatal(err)
		}
		tree, err = tree.Update(cs, nil)
		if err != nil {
			b.Fatal(err)
		}
		doc = nd
	}
}

// BenchmarkUpdateText times one text edit inside a label's hint.
func BenchmarkUpdateText(b *testing.B) {
	doc, tree := benchSetup(b, 5000)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		h := benchID(b, doc, "h7")
		nd, cs, err := doc.Apply(onehtml.ReplaceText(h.FirstChild(), fmt.Sprint("hint ", i)))
		if err != nil {
			b.Fatal(err)
		}
		tree, err = tree.Update(cs, nil)
		if err != nil {
			b.Fatal(err)
		}
		doc = nd
	}
}

// BenchmarkUpdateRowInsert times inserting and removing a list item on the
// same page, alternately.
func BenchmarkUpdateRowInsert(b *testing.B) {
	doc, tree := benchSetup(b, 5000)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		var e onehtml.Edit
		if i%2 == 1 {
			e = onehtml.InsertHTMLBefore(benchID(b, doc, "list").FirstChild(), `<li id=new><a href="/n">New</a></li>`)
		} else {
			e = onehtml.RemoveNode(benchID(b, doc, "new"))
		}
		nd, cs, err := doc.Apply(e)
		if err != nil {
			b.Fatal(err)
		}
		tree, err = tree.Update(cs, nil)
		if err != nil {
			b.Fatal(err)
		}
		doc = nd
	}
}

// BenchmarkTreeFresh times a fresh build of the same page, for scale.
func BenchmarkTreeFresh(b *testing.B) {
	doc, _ := benchSetup(b, 5000)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Tree(doc); err != nil {
			b.Fatal(err)
		}
	}
}

// tablePage is a table of rows rows of three cells under a caption.
func tablePage(rows int) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><title>t</title><table id=t><caption>Rows</caption><thead><tr><th>A</th><th>B</th><th>C</th></tr></thead><tbody id=tb>`)
	for i := 0; i < rows; i++ {
		fmt.Fprintf(&b, `<tr id=r%d><td>%d</td><td>x</td><td><a href="/%d">go</a></td></tr>`, i, i, i)
	}
	b.WriteString(`</tbody></table>`)
	return b.String()
}

// BenchmarkUpdateTableRowInsert times a row added in the middle of a table of
// 1,500 rows, and the row removed again: the edit, the restyle and the tree
// update.
func BenchmarkUpdateTableRowInsert(b *testing.B) {
	doc, err := onehtml.ParseBytes([]byte(tablePage(1500)))
	if err != nil {
		b.Fatal(err)
	}
	tree, err := Tree(doc)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	patched := 0
	for b.Loop() {
		nd, cs, err := doc.Apply(onehtml.InsertHTMLBefore(benchID(b, doc, "r700"), `<tr id=nr><td>n</td><td>y</td><td>z</td></tr>`))
		if err != nil {
			b.Fatal(err)
		}
		tree, err = tree.Update(cs, nil)
		if err != nil {
			b.Fatal(err)
		}
		if tree.UpdateInfo().Incremental {
			patched++
		}
		doc = nd
		nd, cs, err = doc.Apply(onehtml.RemoveNode(benchID(b, doc, "nr")))
		if err != nil {
			b.Fatal(err)
		}
		tree, err = tree.Update(cs, nil)
		if err != nil {
			b.Fatal(err)
		}
		doc = nd
	}
	b.ReportMetric(float64(patched)/float64(b.N), "patched/op")
}
