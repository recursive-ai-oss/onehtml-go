package onehtml

import (
	"fmt"
	"strings"
	"testing"
)

// scaleSheet reads classes, attributes, positions, :has(), :lang(), :dir()
// and form state, so a restyle at scale has every kind of rule to skip.
const scaleSheet = `
.row { color: #333 }
.row.hot { color: red }
.row > .cell:first-child { font-weight: bold }
.row:nth-child(even) { background-color: #eee }
.cell:not(.x) { margin-left: 1px }
li + li { margin-top: 2px }
section:has(> .hot) { border-top-width: 1px; border-top-style: solid }
:lang(fr) .cell { quotes: none }
[dir=rtl] .cell { text-align: right }
input:checked + label { color: green }
input:disabled { color: gray }
a[href^="http"] { text-decoration-line: underline }
.cell[data-k=v] { padding-left: 3px }
`

// scalePage makes a page of about n elements: sections of 100 rows of three
// cells (one of them a link or an input) under a list.
func scalePage(n int) string {
	var sb strings.Builder
	sb.WriteString(`<html lang="en"><head><style>` + scaleSheet + `</style></head><body>`)
	total := 0
	for s := 0; total < n; s++ {
		fmt.Fprintf(&sb, `<section id="s%d"><ul>`, s)
		total += 2
		for r := 0; r < 100 && total < n; r++ {
			fmt.Fprintf(&sb, `<li class="row" data-i="%d"><span class="cell">a%d</span><a class="cell" href="http://x/%d">l</a><input class="cell" type="checkbox"></li>`, r, r, r)
			total += 4
		}
		sb.WriteString(`</ul></section>`)
	}
	sb.WriteString(`</body></html>`)
	return sb.String()
}

func scaleStyles(b *testing.B, n int) (*Document, *Styles, []StyleOption) {
	b.Helper()
	d, err := ParseBytes([]byte(scalePage(n)))
	if err != nil {
		b.Fatal(err)
	}
	var opts []StyleOption
	st := d.Style(opts...)
	for x := range d.Root().Descendants() {
		if x.IsElement() {
			st.ComputedStyle(x).Get("color")
		}
	}
	return d, st, opts
}

func benchScaleEdit(b *testing.B, n int, edit func(d *Document) Edit) {
	d, st, _ := scaleStyles(b, n)
	e := edit(d)
	b.Run("apply", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, _, err := d.Apply(e); err != nil {
				b.Fatal(err)
			}
		}
	})
	_, cs, err := d.Apply(e)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("restyle", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := st.Restyle(cs); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkScaleAttrEdit(b *testing.B) {
	benchScaleEdit(b, 100000, func(d *Document) Edit {
		return SetAttribute(firstMatch(b, d, "section li:nth-child(5) .cell"), "title", "t")
	})
}

func BenchmarkScaleClassEdit(b *testing.B) {
	benchScaleEdit(b, 100000, func(d *Document) Edit {
		return SetAttribute(firstMatch(b, d, "section li:nth-child(5)"), "class", "row hot")
	})
}

func BenchmarkScaleRowInsert(b *testing.B) {
	benchScaleEdit(b, 100000, func(d *Document) Edit {
		return InsertHTMLBefore(firstMatch(b, d, "section li:nth-child(5)"), `<li class="row"><span class="cell">n</span></li>`)
	})
}

// BenchmarkScaleFlatInsert is a row added to one list of 50,000 items under
// rules that read no position but the built-in ones: every child is a sibling.
func BenchmarkScaleFlatInsert(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("<style>.row { color: #333 } li + li { margin-top: 2px }</style><ul>")
	for i := 0; i < 50000; i++ {
		sb.WriteString(`<li class=row>x</li>`)
	}
	sb.WriteString("</ul>")
	d, err := ParseBytes([]byte(sb.String()))
	if err != nil {
		b.Fatal(err)
	}
	st := d.Style()
	li := firstMatch(b, d, "li:nth-child(25000)")
	_, cs, err := d.Apply(InsertHTMLBefore(li, `<li class=row>new</li>`))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := st.Restyle(cs); err != nil {
			b.Fatal(err)
		}
	}
}
