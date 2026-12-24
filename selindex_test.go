package onehtml_test

import (
	"math/rand"
	"slices"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// A long list is looked up by id, class and name; it has to match exactly what
// its items match one by one, in no-quirks and quirks documents.
func TestLongListMatchesAsItsItems(t *testing.T) {
	items := []string{
		"a.x", "#y", "#Y2", "span", ".Z", ".z", "[data-a]", "em#y.x", "p > b", "i ~ b",
		"div.x em", "*.k", "svg", "foreignObject", ":first-child.q", "B.q", "section", ".m.n",
		"a:not(.x)[data-a]", ":root", "body > .x",
	}
	rng := rand.New(rand.NewSource(1))
	names := []string{"a", "b", "em", "i", "p", "span", "div", "svg", "foreignObject"}
	classes := []string{"x", "X", "z", "Z", "k", "q", "m", "n", "x x x x x x x x x x x x x x x x x x x x x x x x"}
	for _, doctype := range []string{"<!DOCTYPE html>", ""} {
		var page strings.Builder
		page.WriteString(doctype)
		for range 600 {
			n := names[rng.Intn(len(names))]
			page.WriteString("<" + n)
			if rng.Intn(2) == 0 {
				page.WriteString(" class='" + classes[rng.Intn(len(classes))] + " " + classes[rng.Intn(len(classes))] + "'")
			}
			if rng.Intn(4) == 0 {
				page.WriteString(" id=" + []string{"y", "Y", "y2", "Y2"}[rng.Intn(4)])
			}
			if rng.Intn(6) == 0 {
				page.WriteString(" data-a")
			}
			page.WriteString(">")
			if rng.Intn(2) == 0 {
				page.WriteString("</" + n + ">")
			}
		}
		doc, err := onehtml.ParseBytes([]byte(page.String()))
		if err != nil {
			t.Fatal(err)
		}
		for range 40 {
			rng.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
			list := items[:len(items)-rng.Intn(5)]
			query := func(src string) []onehtml.Node {
				sel, err := onehtml.CompileSelector(src)
				if err != nil {
					t.Fatalf("%s: %v", src, err)
				}
				return slices.Collect(sel.All(doc.DocumentElement().Parent()))
			}
			want := map[onehtml.Node]bool{}
			for _, it := range list {
				for _, n := range query("*:is(" + it + ")") {
					want[n] = true
				}
			}
			got := query("*:is(" + strings.Join(list, ",") + ")")
			if len(got) != len(want) {
				t.Fatalf("%q: %v: %d elements, want %d", doctype, list, len(got), len(want))
			}
			for _, n := range got {
				if !want[n] {
					t.Fatalf("%q: %v: matched %s wrongly", doctype, list, n.Name())
				}
			}
		}
	}
}

// A very long class attribute is looked up as a set and matches like a short
// one, in no-quirks and quirks documents.
func TestLongClassAttribute(t *testing.T) {
	pad := strings.Repeat(" pad", 200)
	for _, c := range []struct {
		doctype string
		want    int
	}{{"<!DOCTYPE html>", 1}, {"", 2}} {
		doc, err := onehtml.ParseBytes([]byte(c.doctype + "<p class='Aa" + pad + " z'></p><p class='x" + pad + " aa'></p><p class=aax></p>"))
		if err != nil {
			t.Fatal(err)
		}
		for sel, want := range map[string]int{"p.aa": c.want, "p.pad.z": 1, "p.pa": 0, "p.x.aa": 1} {
			s, err := onehtml.CompileSelector(sel)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(slices.Collect(s.All(doc.DocumentElement().Parent()))); got != want {
				t.Errorf("%q %s: %d elements, want %d", c.doctype, sel, got, want)
			}
		}
	}
}
