package style

import (
	"encoding/binary"
	"sync"
	"sync/atomic"
)

var styleIDs atomic.Uint64

// Table de-duplicates styles: two elements with the same parent style and the
// same winning declarations (the same Declaration values, in the same order)
// get the same *Style. Equal declarations under different parent styles are
// not merged, because values resolved against the parent (em, currentcolor,
// inheritance) would differ.
//
// A Table is safe for concurrent use. It keeps every style it has made until it
// is dropped, so give each document its own.
type Table struct {
	ctx *Context
	mu  sync.Mutex
	m   map[string]*Style
}

// NewTable returns an empty style table computing under ctx (nil for the
// defaults).
func NewTable(ctx *Context) *Table { return &Table{ctx: ctx, m: map[string]*Style{}} }

// Len reports how many distinct styles the table holds.
func (t *Table) Len() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.m)
}

// Compute returns the shared style for the parent and declarations, building it
// on first use. decls are in ascending precedence, as for the package-level
// Compute.
func (t *Table) Compute(parent *Style, decls []*Declaration) *Style {
	var small [256]byte
	key := small[:0]
	var pid uint64
	if parent != nil {
		pid = parent.id & (1<<56 - 1)
	}
	key = binary.LittleEndian.AppendUint64(key, pid)
	for _, d := range decls {
		key = binary.LittleEndian.AppendUint64(key, d.id)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if s, ok := t.m[string(key)]; ok {
		return s
	}
	s := Compute(t.ctx, parent, decls)
	t.m[string(key)] = s
	return s
}

// Registered returns the table's @property registrations, sorted by name.
func (t *Table) Registered() []*Registration {
	if t.ctx == nil {
		return nil
	}
	t.ctx.prep()
	out := make([]*Registration, len(t.ctx.names))
	for i, n := range t.ctx.names {
		out[i] = t.ctx.Registered[n]
	}
	return out
}

// Registration returns the registration of a custom property, or nil.
func (t *Table) Registration(name string) *Registration {
	if t.ctx == nil {
		return nil
	}
	return t.ctx.Registered[name]
}
