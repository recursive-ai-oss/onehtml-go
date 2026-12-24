package accessibility

import (
	"context"
	"errors"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// ends is a context that is done after it has been looked at n times.
type ends struct {
	context.Context
	n int
}

func (c *ends) Err() error {
	if c.n--; c.n < 0 {
		return context.Canceled
	}
	return nil
}

func TestWithCancel(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte(strings.Repeat(`<button><b>x</b></button>`, 2000)))
	if err != nil {
		t.Fatal(err)
	}
	// Done at the start, during the first passes and during the names.
	for _, n := range []int{0, 3, 60} {
		if tr, err := Tree(doc, WithCancel(&ends{context.Background(), n})); tr != nil || !errors.Is(err, context.Canceled) {
			t.Errorf("after %d looks: tree %v, error %v", n, tr != nil, err)
		}
	}
	// Once built, a tree reads the same whatever became of the context.
	c := &ends{context.Background(), 1 << 30}
	tr, err := Tree(doc, WithCancel(c), WithLazyBuild(0))
	if err != nil {
		t.Fatal(err)
	}
	c.n = 0
	if total := readNames(tr); total < 4000 {
		t.Errorf("%d bytes of names", total)
	}
}

// counting is a context that counts how often it is looked at.
type counting struct {
	context.Context
	looks int
}

func (c *counting) Err() error { c.looks++; return nil }

// The context also reaches the matching of the style rules, which on a page
// of few elements and many rules is nearly all of the work.
func TestWithCancelStopsStyleWork(t *testing.T) {
	doc, err := onehtml.ParseBytes([]byte("<style>" + strings.Repeat("x div{color:red}", 4000) + "</style>" + strings.Repeat("<div></div>", 60)))
	if err != nil {
		t.Fatal(err)
	}
	c := &counting{Context: context.Background()}
	if _, err := Tree(doc, WithCancel(c)); err != nil {
		t.Fatal(err)
	}
	// 240,000 rules tried, looked at every 16,384 steps; the build itself
	// looks only a few times at so small a page.
	if c.looks < 14 {
		t.Errorf("context looked at %d times", c.looks)
	}
	// Done while the rules are matched: no tree made from part of them.
	if tr, err := Tree(doc, WithCancel(&ends{context.Background(), 4})); tr != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("tree %v, error %v", tr != nil, err)
	}
}
