package onehtml

import "testing"

// benchRestyle sets up a warm Styles over the article page and one commit.
func benchRestyle(b *testing.B, edit func(d *Document) Edit) (st *Styles, nd *Document, cs *ChangeSet, opts []StyleOption) {
	b.Helper()
	d, opts, _ := benchStyleDoc(b)
	st = d.Style(StyleContext{}, opts...)
	for n := range d.Root().Descendants() {
		if n.IsElement() {
			st.ComputedStyle(n).Get("color")
		}
	}
	nd, cs, err := d.Apply(edit(d))
	if err != nil {
		b.Fatal(err)
	}
	inc, err := st.Restyle(cs)
	if err != nil {
		b.Fatal(err)
	}
	compareStyles(b, inc, nd.Style(StyleContext{}, opts...), "benchmark setup")
	return st, nd, cs, opts
}

func firstMatch(b *testing.B, d *Document, sel string) Node {
	b.Helper()
	n, err := d.Root().SelectFirst(sel)
	if err != nil || !n.Valid() {
		b.Fatalf("no %s", sel)
	}
	return n
}

// BenchmarkRestyleClassEdit is the cost of following a class change on one
// element of a page of a thousand elements, against BenchmarkRestyleFull.
func BenchmarkRestyleClassEdit(b *testing.B) {
	st, _, cs, _ := benchRestyle(b, func(d *Document) Edit {
		return SetAttribute(firstMatch(b, d, "section p"), "class", "lead")
	})
	b.ReportAllocs()
	for b.Loop() {
		if _, err := st.Restyle(cs); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRestyleInsert follows a list item appended to a list.
func BenchmarkRestyleInsert(b *testing.B) {
	st, _, cs, _ := benchRestyle(b, func(d *Document) Edit {
		return AppendHTML(firstMatch(b, d, "ul"), "<li>new</li>")
	})
	b.ReportAllocs()
	for b.Loop() {
		if _, err := st.Restyle(cs); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkRestyleFull is what following the same edit costs without
// Restyle: styles of every element of the new snapshot, gathered and computed.
func BenchmarkRestyleFull(b *testing.B) {
	_, nd, _, opts := benchRestyle(b, func(d *Document) Edit {
		return SetAttribute(firstMatch(b, d, "section p"), "class", "lead")
	})
	b.ReportAllocs()
	for b.Loop() {
		s := nd.Style(StyleContext{}, opts...)
		for n := range nd.Root().Descendants() {
			if n.IsElement() {
				s.ComputedStyle(n).Get("color")
			}
		}
	}
}
