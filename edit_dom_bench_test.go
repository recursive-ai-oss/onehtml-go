package onehtml

import (
	"fmt"
	"testing"
)

// BenchmarkEditorDOM measures the editor's DOM-style methods and the change
// set helpers at several document sizes, each with its commit. The cost of a
// commit is the node copy; the edits themselves should not grow with the page.
func BenchmarkEditorDOM(b *testing.B) {
	for _, n := range []int{100, 10000} {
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
		b.Run(fmt.Sprintf("toggleClass/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ed := d.Edit()
				if _, err := ed.ToggleClass(target, "on"); err != nil {
					b.Fatal(err)
				}
				ed.Commit()
			}
		})
		b.Run(fmt.Sprintf("fragmentAppend/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ed := d.Edit()
				f, _ := ed.CreateFragment()
				for i := 0; i < 10; i++ {
					e, _ := ed.CreateElement("li", HTML)
					if err := ed.AppendChild(f, e); err != nil {
						b.Fatal(err)
					}
				}
				if err := ed.AppendChild(root, f); err != nil {
					b.Fatal(err)
				}
				ed.Commit()
			}
		})
		b.Run(fmt.Sprintf("setInnerHTML/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ed := d.Edit()
				if err := ed.SetInnerHTML(target, "<b>x</b> and <i>y</i>"); err != nil {
					b.Fatal(err)
				}
				ed.Commit()
			}
		})
		b.Run(fmt.Sprintf("replaceChildren/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ed := d.Edit()
				t, _ := ed.CreateText("t")
				if err := ed.ReplaceChildren(target, t); err != nil {
					b.Fatal(err)
				}
				ed.Commit()
			}
		})
		b.Run(fmt.Sprintf("replaceText/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				ed := d.Edit()
				if err := ed.ReplaceText(target, [2]string{"one", "two"}[i&1]); err != nil {
					b.Fatal(err)
				}
				ed.Commit()
			}
		})
		b.Run(fmt.Sprintf("mergeTenCommits/%d", n), func(b *testing.B) {
			ed := d.Edit()
			var sets []*ChangeSet
			for i := 0; i < 10; i++ {
				if err := ed.SetAttribute(ed.Pending().NodeAt(target.Index()), "data-n", fmt.Sprint(i)); err != nil {
					b.Fatal(err)
				}
				sets = append(sets, ed.Commit())
			}
			b.ReportAllocs()
			for b.Loop() {
				m := sets[0]
				for _, s := range sets[1:] {
					var err error
					if m, err = m.Merge(s); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
