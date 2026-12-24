package onehtml

import (
	"errors"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// parseAllocated parses src and returns the bytes allocated doing so.
func parseAllocated(t *testing.T, src string, opts ...ParseOption) (*Document, uint64, error) {
	t.Helper()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	d, err := ParseBytes([]byte(src), opts...)
	runtime.ReadMemStats(&after)
	return d, after.TotalAlloc - before.TotalAlloc, err
}

func attrNames(n Node) []string {
	var out []string
	for a := range n.Attrs() {
		out = append(out, a.Name()+"="+a.Value())
	}
	return out
}

// Each repeated html or body tag used to copy every attribute gathered so far.
func TestRepeatedRootTagsAllocateLinearly(t *testing.T) {
	for _, tag := range []string{"body", "html"} {
		var b strings.Builder
		for i := range 4000 {
			// The <p> in between keeps any block from staying last.
			b.WriteString("<" + tag + " a" + strconv.Itoa(i) + "=1><p b=1>")
		}
		d, n, err := parseAllocated(t, b.String())
		if err != nil {
			t.Fatal(err)
		}
		if n > 32<<20 {
			t.Errorf("%s: allocated %d MB for %d bytes", tag, n>>20, b.Len())
		}
		el := d.Root().FirstChild()
		if tag == "body" {
			el = el.LastChild()
		}
		if el.Name() != tag || el.AttrCount() != 4000 {
			t.Fatalf("%s: element %s has %d attributes", tag, el.Name(), el.AttrCount())
		}
	}
}

// Looking the names up again for every tag would be quadratic too.
func TestRepeatedRootTagsReuseTheNameIndex(t *testing.T) {
	var b strings.Builder
	b.WriteString("<body")
	for i := range 4000 {
		b.WriteString(" a" + strconv.Itoa(i))
	}
	b.WriteString(">")
	rep := "<body a1 a2 a3 a4 a5 a6 a7 a8 a9 a10 a11 a12 a13 a14 a15 a16 a17>"
	b.WriteString(strings.Repeat(rep, 500))
	_, n, err := parseAllocated(t, b.String())
	if err != nil {
		t.Fatal(err)
	}
	if n > 16<<20 {
		t.Errorf("allocated %d MB for %d bytes", n>>20, b.Len())
	}
}

func TestRepeatedRootTagsMerge(t *testing.T) {
	d, err := ParseBytes([]byte(`<html a=1><body x=1 q><body x=2 y=3><p><html a=2 b=4><body z=5 y=6></p><body></body>`))
	if err != nil {
		t.Fatal(err)
	}
	html := d.Root().FirstChild()
	if got, want := attrNames(html), []string{"a=1", "b=4"}; !slices.Equal(got, want) {
		t.Errorf("html: %q, want %q", got, want)
	}
	if got, want := attrNames(html.LastChild()), []string{"x=1", "q=", "y=3", "z=5"}; !slices.Equal(got, want) {
		t.Errorf("body: %q, want %q", got, want)
	}
}

func TestRepeatedRootTagsAttributeLimit(t *testing.T) {
	lim := WithLimits(Limits{MaxAttributes: 3})
	for _, tag := range []string{"body", "html"} {
		if _, err := ParseBytes([]byte("<"+tag+" a b><"+tag+" b c><"+tag+" a c>"), lim); err != nil {
			t.Errorf("%s at the limit: %v", tag, err)
		}
		_, err := ParseBytes([]byte("<"+tag+" a b><"+tag+" b c><"+tag+" d>"), lim)
		var le *LimitError
		if !errors.As(err, &le) || le.Limit != LimitAttributes {
			t.Errorf("%s past the limit: %v", tag, err)
		}
	}
	// The total counts what is still waiting to be written.
	_, err := ParseBytes([]byte("<body a b><body c d>"), WithLimits(Limits{MaxTotalAttributes: 3}))
	var le *LimitError
	if !errors.As(err, &le) || le.Limit != LimitTotalAttributes {
		t.Errorf("total: %v", err)
	}
}
