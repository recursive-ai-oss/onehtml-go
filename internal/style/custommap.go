package style

import (
	"hash/maphash"
	"math/bits"
	"sort"
)

// customMap holds the custom properties of one element. It is a persistent
// hash trie: an element that sets a few of its own shares everything else with
// its parent, so many elements under a large set stay small, and a lookup costs
// the same however deep the tree is.
//
// The zero value is the empty map. A customMap is copied freely; only a
// customEdit changes one, and it copies every node it did not make itself.
type customMap struct {
	root *customTrie
	n    int
}

type customTrie struct {
	owner *byte // the edit that made the node and may change it in place
	bits  uint32
	slots []customSlot
}

// customSlot is one entry, or a branch when sub is set.
type customSlot struct {
	key, val string
	sub      *customTrie
}

// Seeded so that a page cannot choose names that collide. The order of the trie
// never reaches a result: names are listed sorted.
var customSeed = maphash.MakeSeed()

// Tests narrow the hash to make names collide.
var customHashMask = ^uint64(0)

func customHash(key string) uint64 { return maphash.String(customSeed, key) & customHashMask }

// Below this many hash bits a node is a plain list.
const customHashBits = 60

func (m *customMap) get(key string) (string, bool) {
	if m == nil || m.root == nil {
		return "", false
	}
	h := customHash(key)
	t := m.root
	for shift := 0; shift < customHashBits; shift += 5 {
		bit := uint32(1) << (h >> shift & 31)
		if t.bits&bit == 0 {
			return "", false
		}
		sl := &t.slots[bits.OnesCount32(t.bits&(bit-1))]
		if sl.sub == nil {
			if sl.key == key {
				return sl.val, true
			}
			return "", false
		}
		t = sl.sub
	}
	for i := range t.slots {
		if t.slots[i].key == key {
			return t.slots[i].val, true
		}
	}
	return "", false
}

// names returns the names in the map, sorted.
func (m *customMap) names() []string {
	out := make([]string, 0, m.n)
	var walk func(t *customTrie)
	walk = func(t *customTrie) { // no deeper than customHashBits/5 + 1
		for i := range t.slots {
			if sub := t.slots[i].sub; sub != nil {
				walk(sub)
			} else {
				out = append(out, t.slots[i].key)
			}
		}
	}
	if m.root != nil {
		walk(m.root)
	}
	sort.Strings(out)
	return out
}

// customEdit changes a map it starts from without touching that map.
type customEdit struct {
	customMap
	owner *byte
}

func editCustoms(from customMap) customEdit { return customEdit{customMap: from} }

func (e *customEdit) own(t *customTrie) *customTrie {
	if e.owner == nil {
		e.owner = new(byte)
	}
	if t != nil && t.owner == e.owner {
		return t
	}
	n := &customTrie{owner: e.owner}
	if t != nil {
		n.bits = t.bits
		n.slots = append(make([]customSlot, 0, len(t.slots)+1), t.slots...)
	}
	return n
}

func (e *customEdit) set(key, val string) {
	if old, ok := e.get(key); ok && old == val {
		return // nothing changes, so keep sharing
	}
	e.root = e.insert(e.root, customHash(key), 0, key, val)
}

func (e *customEdit) insert(t *customTrie, h uint64, shift int, key, val string) *customTrie {
	t = e.own(t)
	if shift >= customHashBits {
		for i := range t.slots {
			if t.slots[i].key == key {
				t.slots[i].val = val
				return t
			}
		}
		t.slots = append(t.slots, customSlot{key: key, val: val})
		e.n++
		return t
	}
	bit := uint32(1) << (h >> shift & 31)
	i := bits.OnesCount32(t.bits & (bit - 1))
	if t.bits&bit == 0 {
		t.bits |= bit
		t.slots = append(t.slots, customSlot{})
		copy(t.slots[i+1:], t.slots[i:])
		t.slots[i] = customSlot{key: key, val: val}
		e.n++
		return t
	}
	sl := t.slots[i]
	switch {
	case sl.sub != nil:
		t.slots[i].sub = e.insert(sl.sub, h, shift+5, key, val)
	case sl.key == key:
		t.slots[i].val = val
	default:
		sub := e.insert(nil, customHash(sl.key), shift+5, sl.key, sl.val)
		e.n-- // moved down, not added
		t.slots[i] = customSlot{sub: e.insert(sub, h, shift+5, key, val)}
	}
	return t
}

func (e *customEdit) del(key string) {
	if _, ok := e.get(key); !ok {
		return
	}
	e.root = e.remove(e.root, customHash(key), 0, key)
	e.n--
}

// remove takes out a key that is there and returns nil for an emptied node.
func (e *customEdit) remove(t *customTrie, h uint64, shift int, key string) *customTrie {
	t = e.own(t)
	var bit uint32
	i := 0
	if shift >= customHashBits {
		for t.slots[i].key != key {
			i++
		}
	} else {
		bit = uint32(1) << (h >> shift & 31)
		i = bits.OnesCount32(t.bits & (bit - 1))
		if sub := t.slots[i].sub; sub != nil {
			if sub = e.remove(sub, h, shift+5, key); sub != nil {
				t.slots[i].sub = sub
				return t
			}
		}
	}
	t.bits &^= bit
	t.slots = append(t.slots[:i], t.slots[i+1:]...)
	if len(t.slots) == 0 {
		return nil
	}
	return t
}
