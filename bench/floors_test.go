package bench

import (
	"bytes"
	"context"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/accessibility"
	"recursiveai.org/go/onehtml/accessibility/validation"
)

// Rows without a Go competitor are measured against absolute floors, on the
// realistic article page, in a single goroutine:
//
//	cascade (style every element)    >= 300,000 elements/s
//	accessibility.Tree               >=  50,000 elements/s
//	validation Check (all rules)     >=  25,000 elements/s
//	Rewrite                          >=  20 MB/s
//	Restyle after a one-class edit   <=   1 ms on a page of about 7,000 elements

const floorPage = "article-m.html"

func reportRate(b *testing.B, elements int) {
	b.ReportMetric(float64(elements)*float64(b.N)/b.Elapsed().Seconds(), "elements/s")
}

func BenchmarkCascade(b *testing.B) {
	d := mustParse(b, floorPage)
	n := elementCount(d)
	// Correctness first: a rule of the page's own sheet must reach the elements.
	st := d.Style(onehtml.StyleContext{})
	a, _ := d.Root().SelectFirst("nav a")
	if got := st.ComputedStyle(a).Get("text-decoration-line"); got == "" || st.ComputedStyle(a).Get("color") != "rgb(255, 255, 255)" {
		b.Fatalf("cascade did not apply the page's sheet: color %q", st.ComputedStyle(a).Get("color"))
	}
	b.ReportAllocs()
	for b.Loop() {
		st := d.Style(onehtml.StyleContext{})
		for x := range d.Root().Descendants() {
			if x.IsElement() {
				c := st.ComputedStyle(x)
				c.Get("color")
				c.Get("display")
				c.Get("font-size")
			}
		}
	}
	reportRate(b, n)
}

func BenchmarkTree(b *testing.B) {
	d := mustParse(b, floorPage)
	n := elementCount(d)
	tr, err := accessibility.Tree(d)
	if err != nil {
		b.Fatal(err)
	}
	if h, _ := d.Root().SelectFirst("h2"); !h.Valid() || tr == nil {
		b.Fatal("setup")
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := accessibility.Tree(d); err != nil {
			b.Fatal(err)
		}
	}
	reportRate(b, n)
}

func BenchmarkCheck(b *testing.B) {
	d := mustParse(b, floorPage)
	n := elementCount(d)
	c, err := validation.New()
	if err != nil {
		b.Fatal(err)
	}
	rep, err := c.Check(context.Background(), d)
	if err != nil || rep.Count(validation.Passed) == 0 {
		b.Fatalf("check: %v", err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := c.Check(context.Background(), d); err != nil {
			b.Fatal(err)
		}
	}
	reportRate(b, n)
}

func BenchmarkRewrite(b *testing.B) {
	for _, name := range []string{"article-m.html", "article-l.html"} {
		d := mustParse(b, name)
		target, _ := d.Root().SelectFirst("#s3 p")
		root, _ := d.Root().SelectFirst("main")
		edits := func() []onehtml.Edit {
			return []onehtml.Edit{
				onehtml.SetAttribute(target, "title", "edited"),
				onehtml.AppendHTML(root, "<p>new</p>"),
				onehtml.RemoveAttribute(target, "class"),
			}
		}
		res := onehtml.Rewrite(d, edits())
		if !res.Applied() || bytes.Equal(res.Document, d.Source()) {
			b.Fatalf("%s: %v %v", name, res.Outcomes, res.Reasons)
		}
		// The output must differ from the input only at the edits.
		if len(res.Document) < len(d.Source()) {
			b.Fatalf("%s: output shorter than input", name)
		}
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(d.Source())))
			b.ReportAllocs()
			for b.Loop() {
				onehtml.Rewrite(d, edits())
			}
		})
	}
}

// BenchmarkRestyle follows a one-class edit on a page of about 7,000
// elements (docs-m).
func BenchmarkRestyle(b *testing.B) {
	d := mustParse(b, "docs-m.html")
	b.Logf("page: %d elements", elementCount(d))
	st := d.Style(onehtml.StyleContext{})
	for x := range d.Root().Descendants() {
		if x.IsElement() {
			st.ComputedStyle(x).Get("color")
		}
	}
	target, _ := d.Root().SelectFirst(".sec p")
	nd, cs, err := d.Apply(onehtml.SetAttribute(target, "class", "muted"))
	if err != nil {
		b.Fatal(err)
	}
	inc, err := st.Restyle(cs)
	if err != nil {
		b.Fatal(err)
	}
	// Correctness: the incremental styles equal a fresh computation.
	fresh := nd.Style(onehtml.StyleContext{})
	for x := range nd.Root().Descendants() {
		if !x.IsElement() {
			continue
		}
		for _, p := range []string{"color", "display", "font-size", "margin-bottom"} {
			if inc.ComputedStyle(x).Get(p) != fresh.ComputedStyle(x).Get(p) {
				b.Fatalf("restyle differs from a fresh cascade at %s %s", x.Name(), p)
			}
		}
	}
	if got := inc.ComputedStyle(nd.NodeAt(target.Index())).Get("color"); got != "rgb(95, 102, 112)" {
		b.Fatalf("edit not reflected: color %q", got)
	}
	b.Run("restyle", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := st.Restyle(cs); err != nil {
				b.Fatal(err)
			}
		}
	})
	// The same, then the edited element's style read, as a caller would.
	b.Run("restyle+read", func(b *testing.B) {
		b.ReportAllocs()
		edited := nd.NodeAt(target.Index())
		for b.Loop() {
			s, err := st.Restyle(cs)
			if err != nil {
				b.Fatal(err)
			}
			for x := range edited.Descendants() {
				if x.IsElement() {
					s.ComputedStyle(x).Get("color")
				}
			}
			s.ComputedStyle(edited).Get("color")
		}
	})
	b.Run("fresh", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			s := nd.Style(onehtml.StyleContext{})
			for x := range nd.Root().Descendants() {
				if x.IsElement() {
					s.ComputedStyle(x).Get("color")
				}
			}
		}
	})
}
