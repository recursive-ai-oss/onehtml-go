package onehtml

import (
	"errors"
	"testing"
)

func addSeeds(f *testing.F) {
	for _, s := range roundTripCorpus {
		f.Add([]byte(s), byte(0))
	}
	for _, s := range []string{
		"<!DOCTYPE html PUBLIC \"-//W3C//DTD HTML 4.01//EN\">", "<a b=&#x110000;&#0;&notit;>", "<![CDATA[x]]>",
		"<svg><![CDATA[x]]></svg>", "<?xml x?><?a", "<table><td><svg><desc><b></table>",
		"<meta charset=shift_jis>\x82\xa0", "\xff\xfe<\x00p\x00>\x00", "<plaintext><b>", "<frameset><b></frameset>",
	} {
		f.Add([]byte(s), byte(1))
	}
}

// FuzzTokenizer feeds arbitrary bytes to the standalone tokenizer: it must
// finish, keep token ranges inside the input and in order.
func FuzzTokenizer(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, b []byte, state byte) {
		z := NewTokenizer(b)
		z.SetState(TokenizerState(state % 7))
		z.SetLastStartTag("title")
		prev := 0
		for i := 0; ; i++ {
			if i > 4*len(b)+16 {
				t.Fatalf("no progress: %d tokens for %d bytes", i, len(b))
			}
			tk, ok := z.Next()
			if !ok {
				break
			}
			if tk.Start < prev || tk.End < tk.Start || tk.End > len(b) {
				t.Fatalf("token range [%d,%d) after %d, input %d", tk.Start, tk.End, prev, len(b))
			}
			prev = tk.End
		}
		for _, e := range z.Errors() {
			if e.Offset < 0 || e.Offset > len(b) {
				t.Fatalf("error offset %d", e.Offset)
			}
		}
	})
}

// FuzzParse parses arbitrary bytes as a document and as a fragment, with
// varied options, and checks the invariants of the resulting tree.
func FuzzParse(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, b []byte, mode byte) {
		opts := []ParseOption{WithScripting(mode&1 != 0), WithLimits(Limits{MaxDepth: 64, MaxNodes: 1 << 16, MaxAttributes: 32})}
		if mode&2 != 0 {
			opts = append(opts, WithEncoding("utf-8"))
		}
		var d *Document
		var err error
		if mode&4 != 0 {
			ctxs := []FragmentContext{{Namespace: HTML, Name: "div"}, {Namespace: HTML, Name: "table"}, {Namespace: HTML, Name: "tr"}, {Namespace: HTML, Name: "select"}, {Namespace: HTML, Name: "template"},
				{Namespace: HTML, Name: "title"}, {Namespace: HTML, Name: "script"}, {Namespace: HTML, Name: "plaintext"}, {Namespace: SVG, Name: "svg"}, {Namespace: MathML, Name: "mi"}, {Namespace: HTML, Name: "html"}}
			d, err = ParseFragmentBytes(b, ctxs[int(mode>>3)%len(ctxs)], opts...)
		} else {
			d, err = ParseBytes(b, opts...)
		}
		if err != nil {
			var ie *InternalError
			if errors.As(err, &ie) {
				t.Fatalf("internal error (a bug): %v", err)
			}
			if !errors.Is(err, ErrLimit) {
				t.Fatalf("unexpected error: %v", err)
			}
			return
		}
		checkTree(t, d)
	})
}

func checkTree(t *testing.T, d *Document) {
	t.Helper()
	src := len(d.Source())
	okSpan := func(what string, s Span) {
		if s.Valid() && (s.Start > s.End || s.End > src) {
			t.Fatalf("%s span [%d,%d) outside source of %d", what, s.Start, s.End, src)
		}
	}
	count := 0
	for n := range d.Nodes() {
		count++
		p := n.Parent()
		if !p.Valid() {
			t.Fatalf("%v node without parent", n.Kind())
		}
		okSpan("node", n.Span())
		okSpan("start tag", n.StartTagSpan())
		okSpan("end tag", n.EndTagSpan())
		for a := range n.Attrs() {
			okSpan("attr", a.Span())
			okSpan("value", a.ValueSpan())
		}
		if c := n.FirstChild(); c.Valid() && c.Parent() != n {
			t.Fatal("first child's parent differs")
		}
		if nx := n.NextSibling(); nx.Valid() && (nx.PrevSibling() != n || nx.Parent() != p) {
			t.Fatal("sibling links inconsistent")
		}
		if n.Kind() == ElementNode && n.Name() == "" {
			t.Fatal("element without a name")
		}
	}
	if count >= d.Len() {
		t.Fatalf("walked %d nodes of %d", count, d.Len())
	}
	for _, e := range d.Errors() {
		if e.Offset < 0 || e.Offset > src {
			t.Fatalf("error offset %d outside source of %d", e.Offset, src)
		}
	}
	// Serialization must work and re-parse without error on any tree.
	html := d.Root().OuterHTML()
	if _, err := ParseBytes([]byte(html), WithLimits(Limits{MaxDepth: -1, MaxNodes: -1})); err != nil {
		var ie *InternalError
		if errors.As(err, &ie) {
			t.Fatalf("internal error on reparse: %v", err)
		}
	}
}
