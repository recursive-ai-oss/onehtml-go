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
