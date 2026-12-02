package bench

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"recursiveai.org/go/onehtml"
)

// Both trees are written in one canonical form, so that equal trees give equal
// strings: elements with namespace, name and attributes sorted by name (recent
// x/net/html releases reorder the attributes of some elements, which says
// nothing about tree shape), text with adjacent runs merged, comments,
// doctype names. Template contents are
// the template's children in x/net/html and a separate fragment in onehtml;
// the form below puts them in the same place.

func dumpOurs(d *onehtml.Document) string {
	var sb strings.Builder
	var walk func(n onehtml.Node, depth int)
	var pendingText strings.Builder
	flush := func(depth int) {
		if pendingText.Len() > 0 {
			fmt.Fprintf(&sb, "%s%q\n", strings.Repeat(" ", depth), pendingText.String())
			pendingText.Reset()
		}
	}
	walk = func(n onehtml.Node, depth int) {
		for c := range n.Children() {
			switch c.Kind() {
			case onehtml.TextNode:
				pendingText.WriteString(c.Data())
				continue
			}
			flush(depth)
			switch c.Kind() {
			case onehtml.DoctypeNode:
				dt, _ := c.Doctype()
				fmt.Fprintf(&sb, "%s<!DOCTYPE %s>\n", strings.Repeat(" ", depth), dt.Name)
			case onehtml.CommentNode:
				fmt.Fprintf(&sb, "%s<!--%s-->\n", strings.Repeat(" ", depth), c.Data())
			case onehtml.ElementNode:
				fmt.Fprintf(&sb, "%s<%s %s", strings.Repeat(" ", depth), nsName(c.Namespace()), c.Name())
				var attrs []string
				for a := range c.Attrs() {
					attrs = append(attrs, fmt.Sprintf(" %s=%q", a.Name(), a.Value()))
				}
				sort.Strings(attrs)
				for _, a := range attrs {
					sb.WriteString(a)
				}
				sb.WriteString(">\n")
				if c.Is("template") && c.Namespace() == onehtml.HTML {
					walk(c.TemplateContent(), depth+1)
				} else {
					walk(c, depth+1)
				}
				flush(depth + 1)
			}
		}
	}
	walk(d.Root(), 0)
	flush(0)
	return sb.String()
}

func nsName(ns onehtml.Namespace) string {
	switch ns {
	case onehtml.SVG:
		return "svg"
	case onehtml.MathML:
		return "math"
	}
	return "html"
}

func dumpTheirs(root *html.Node) string {
	var sb strings.Builder
	var walk func(n *html.Node, depth int)
	var pendingText strings.Builder
	flush := func(depth int) {
		if pendingText.Len() > 0 {
			fmt.Fprintf(&sb, "%s%q\n", strings.Repeat(" ", depth), pendingText.String())
			pendingText.Reset()
		}
	}
	walk = func(n *html.Node, depth int) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.TextNode {
				pendingText.WriteString(c.Data)
				continue
			}
			flush(depth)
			switch c.Type {
			case html.DoctypeNode:
				fmt.Fprintf(&sb, "%s<!DOCTYPE %s>\n", strings.Repeat(" ", depth), c.Data)
			case html.CommentNode:
				fmt.Fprintf(&sb, "%s<!--%s-->\n", strings.Repeat(" ", depth), c.Data)
			case html.ElementNode:
				ns := c.Namespace
				if ns == "" {
					ns = "html"
				}
				fmt.Fprintf(&sb, "%s<%s %s", strings.Repeat(" ", depth), ns, c.Data)
				var attrs []string
				for _, a := range c.Attr {
					key := a.Key
					if a.Namespace != "" {
						key = a.Namespace + ":" + key
					}
					attrs = append(attrs, fmt.Sprintf(" %s=%q", key, a.Val))
				}
				sort.Strings(attrs)
				for _, a := range attrs {
					sb.WriteString(a)
				}
				sb.WriteString(">\n")
				walk(c, depth+1)
				flush(depth + 1)
			}
		}
	}
	walk(root, 0)
	flush(0)
	return sb.String()
}

func parseTheirs(tb testing.TB, src []byte) *html.Node {
	// Scripting off, as onehtml's default: with it on, <noscript> content is
	// raw text instead of markup.
	n, err := html.ParseWithOptions(bytes.NewReader(src), html.ParseOptionEnableScripting(false))
	if err != nil {
		tb.Fatal(err)
	}
	return n
}

// TestParseEquivalence is the correctness check for the parse rows: on every
// page of the corpus the two parsers must build the same tree.
func TestParseEquivalence(t *testing.T) {
	for _, name := range corpusNames {
		src := page(t, name)
		ours := dumpOurs(mustParse(t, name))
		theirs := dumpTheirs(parseTheirs(t, src))
		if ours == theirs {
			t.Logf("%s: identical trees (%d bytes of dump)", name, len(ours))
			continue
		}
		ol, tl := strings.Split(ours, "\n"), strings.Split(theirs, "\n")
		for i := 0; i < len(ol) && i < len(tl); i++ {
			if ol[i] != tl[i] {
				t.Errorf("%s: trees differ at dump line %d:\n  onehtml:    %s\n  x/net/html: %s", name, i+1, ol[i], tl[i])
				break
			}
		}
		t.Errorf("%s: %d lines vs %d lines", name, len(ol), len(tl))
	}
}

func BenchmarkParse(b *testing.B) {
	for _, name := range corpusNames {
		src := page(b, name)
		b.Run(strings.TrimSuffix(name, ".html")+"/onehtml", func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := onehtml.ParseBytes(src); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(strings.TrimSuffix(name, ".html")+"/onehtml-reader", func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := onehtml.Parse(bytes.NewReader(src)); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(strings.TrimSuffix(name, ".html")+"/xnet", func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := html.ParseWithOptions(bytes.NewReader(src), html.ParseOptionEnableScripting(false)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
