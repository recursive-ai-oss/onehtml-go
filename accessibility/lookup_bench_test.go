package accessibility

import (
	"fmt"
	"testing"

	"recursiveai.org/go/onehtml"
)

// firstLook reads what a first look at a page reads: the root, its first
// children and their roles, names and states.
func firstLook(t *AXTree) int {
	n := 0
	root := t.Root()
	for c := range root.Children() {
		n += len(c.Name()) + len(c.Role()) + len(c.Properties())
		for g := range c.Children() {
			n += len(g.Name()) + len(g.Role())
			break
		}
		if n > 1<<20 {
			break
		}
	}
	return n
}

// BenchmarkFirstLook times building the tree of a large page and reading the
// root, its children and the first node of each.
func BenchmarkFirstLook(b *testing.B) {
	for _, size := range []int{5000, 50000} {
		doc, err := onehtml.ParseBytes([]byte(benchPage(size)))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				t, err := Tree(doc)
				if err != nil {
					b.Fatal(err)
				}
				firstLook(t)
			}
		})
	}
}

// BenchmarkFirstEdit times the first edit after a first look: build, look,
// change one attribute and update.
func BenchmarkFirstEdit(b *testing.B) {
	for _, size := range []int{5000, 50000} {
		doc, err := onehtml.ParseBytes([]byte(benchPage(size)))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				t, err := Tree(doc)
				if err != nil {
					b.Fatal(err)
				}
				firstLook(t)
				_, cs, err := doc.Apply(onehtml.SetAttribute(benchID(b, doc, "box"), "aria-label", fmt.Sprint("v", i)))
				if err != nil {
					b.Fatal(err)
				}
				nt, err := t.Update(cs, nil)
				if err != nil {
					b.Fatal(err)
				}
				firstLook(nt)
			}
		})
	}
}

// BenchmarkTableBuild times the tree of a table of 10,000 rows (and of 40,000,
// to show the cost grows in step), read in full.
func BenchmarkTableBuild(b *testing.B) {
	for _, rows := range []int{10000, 40000} {
		doc, err := onehtml.ParseBytes([]byte(tablePage(rows)))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprint(rows), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				t, err := Tree(doc)
				if err != nil {
					b.Fatal(err)
				}
				n := 0
				for x := range t.Nodes() {
					if x.Role() == "cell" {
						n++
					}
				}
				if n == 0 {
					b.Fatal("no cells")
				}
			}
		})
	}
}
