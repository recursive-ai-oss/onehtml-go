package onehtml

import (
	"bytes"
	"runtime"
	"testing"
)

// The arena is sized from the number of "<" in the input. A hostile input made
// only of them must not make that estimate larger than the node limit allows.
func TestArenaSizingBounded(t *testing.T) {
	src := bytes.Repeat([]byte("<"), 8<<20)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	d, err := ParseBytes(src, WithLimits(Limits{MaxNodes: 100}))
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatal(err)
	}
	_ = d
	// The text itself is 8 MiB; the arena for 100 nodes is a few kilobytes.
	if got := after.TotalAlloc - before.TotalAlloc; got > 64<<20 {
		t.Errorf("allocated %d MiB for a 8 MiB input with MaxNodes 100", got>>20)
	}
	// A tag-dense document is sized once, not grown by doubling.
	doc := bytes.Repeat([]byte("<p>x</p>"), 20000)
	if n := testing.AllocsPerRun(3, func() { ParseBytes(doc) }); n > 1000 {
		t.Errorf("%v allocations for a flat document", n)
	}
}
