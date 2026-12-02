package onehtml

import (
	"bytes"
	"fmt"
	"testing"
)

func benchTarget(b *testing.B, d *Document, id string) Node {
	for x := range d.Nodes() {
		if v, _ := x.Get("id"); v == id {
			return x
		}
	}
	b.Fatal("no target " + id)
	return Node{}
}

// BenchmarkRewrite measures edits written as bytes, at several document
// sizes. The output is checked once before timing.
func BenchmarkRewrite(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		d, err := ParseBytes([]byte(bigPage(n)))
		if err != nil {
			b.Fatal(err)
		}
		p3 := benchTarget(b, d, "p3")
		root := benchTarget(b, d, "root")
		cases := []struct {
			name  string
			edits func() []Edit
		}{
			{"setAttribute", func() []Edit { return []Edit{SetAttribute(p3, "title", "x")} }},
			{"appendHTML", func() []Edit { return []Edit{AppendHTML(root, "<p>new</p>")} }},
			{"ten", func() []Edit {
				var es []Edit
				for i := 0; i < 10; i++ {
					es = append(es, SetAttribute(p3, fmt.Sprintf("data-%d", i), "x"))
				}
				return es
			}},
		}
		for _, c := range cases {
			if res := Rewrite(d, c.edits()); !res.Applied() || bytes.Equal(res.Document, d.Source()) {
				b.Fatalf("%s: %v %v", c.name, res.Outcomes, res.Reasons)
			}
			b.Run(fmt.Sprintf("%s/%d", c.name, n), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(d.Source())))
				for b.Loop() {
					Rewrite(d, c.edits())
				}
			})
		}
	}
}

// BenchmarkReplay measures a saved envelope of five edits, locators and
// fingerprints resolved, replayed against a page.
func BenchmarkReplay(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		d, err := ParseBytes([]byte(bigPage(n)))
		if err != nil {
			b.Fatal(err)
		}
		ix := NewLocatorIndex(d)
		f := &EditFile{}
		for _, id := range []string{"p1", "p3", "p5", "p7", "p9"} {
			tg, ok := ix.Target(benchTarget(b, d, id))
			if !ok {
				b.Fatal("no target")
			}
			e := SavedEdit{Op: "setAttribute", Target: tg, Name: "title", Value: "x"}
			e.Set(MemberName | MemberValue)
			f.Edits = append(f.Edits, e)
		}
		if res := Replay(d, f); !res.Applied() {
			b.Fatalf("%v %v", res.Outcomes, res.Reasons)
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Replay(d, f)
			}
		})
	}
}

// BenchmarkReadEditFile measures decoding an envelope of 1,000 edits.
func BenchmarkReadEditFile(b *testing.B) {
	var buf bytes.Buffer
	buf.WriteString(`{"format":"onehtml-edits","version":1,"edits":[`)
	for i := 0; i < 1000; i++ {
		if i > 0 {
			buf.WriteByte(',')
		}
		fmt.Fprintf(&buf, `{"op":"setAttribute","target":{"locator":"#p%d","fingerprint":{"tag":"p","attrs":{"id":"p%d"},"text":"sha256:00","path":"sha256:11"}},"name":"title","value":"x"}`, i, i)
	}
	buf.WriteString(`]}`)
	data := buf.Bytes()
	if _, err := ReadEditFile(data); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		ReadEditFile(data)
	}
}
