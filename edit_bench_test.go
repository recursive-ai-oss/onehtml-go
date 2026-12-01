package onehtml

import (
	"fmt"
	"testing"
)

// BenchmarkEditCommit measures one edit plus the commit that publishes it,
// at several document sizes: the cost of a snapshot is the node copy, the
// rest is constant.
func BenchmarkEditCommit(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		d, err := ParseBytes([]byte(bigPage(n)))
		if err != nil {
			b.Fatal(err)
		}
		var target, root Node
		for x := range d.Nodes() {
			if v, _ := x.Get("id"); v == "p3" {
				target = x
			} else if v == "root" {
				root = x
			}
		}
		b.Run(fmt.Sprintf("setAttribute/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ed := d.Edit()
				if err := ed.SetAttribute(target, "title", "x"); err != nil {
					b.Fatal(err)
				}
				ed.Commit()
			}
		})
		b.Run(fmt.Sprintf("appendHTML/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ed := d.Edit()
				if err := ed.AppendHTML(root, "<p>new</p>"); err != nil {
					b.Fatal(err)
				}
				ed.Commit()
			}
		})
		b.Run(fmt.Sprintf("tenEditsOneCommit/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ed := d.Edit()
				for i := 0; i < 10; i++ {
					if err := ed.SetAttribute(target, fmt.Sprintf("data-%d", i), "x"); err != nil {
						b.Fatal(err)
					}
				}
				ed.Commit()
			}
		})
	}
}

// BenchmarkEditChain measures a long run of single-edit commits, each from
// the previous snapshot, as an interactive editor would make them.
func BenchmarkEditChain(b *testing.B) {
	d, err := ParseBytes([]byte(bigPage(1000)))
	if err != nil {
		b.Fatal(err)
	}
	var target Node
	for x := range d.Nodes() {
		if v, _ := x.Get("id"); v == "p3" {
			target = x
		}
	}
	idx := target.Index()
	b.ReportAllocs()
	ed := d.Edit()
	i := 0
	for b.Loop() {
		i++
		n := ed.Document().NodeAt(idx)
		if err := ed.SetAttribute(n, "title", fmt.Sprint(i)); err != nil {
			b.Fatal(err)
		}
		ed.Commit()
		if i%5000 == 0 { // keep memory flat: start over from the parse
			ed = d.Edit()
		}
	}
}
