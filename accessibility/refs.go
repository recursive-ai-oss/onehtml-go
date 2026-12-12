package accessibility

import (
	"sync"

	"recursiveai.org/go/onehtml"
)

// refAttrs are the attributes whose values name other elements by ID. A tree
// that is patched after an edit follows them backwards: when an element
// changes, the elements that name it may read it again.
var refAttrs = map[string]bool{
	"aria-labelledby": true, "aria-describedby": true, "aria-controls": true, "aria-details": true,
	"aria-errormessage": true, "aria-flowto": true, "aria-activedescendant": true, "aria-owns": true,
	"for": true, "list": true, "popovertarget": true, "commandfor": true,
}

// refIndex answers which elements name an ID in one of refAttrs.
type refIndex struct {
	by map[string][]int32 // ID to the arena indexes of the elements naming it, each once
}

// refState is the lazily built index of a tree.
type refState struct {
	mu  sync.Mutex
	idx *refIndex
}

// refs returns the index of the tree's document, built on first use.
func (t *AXTree) refs() *refIndex {
	t.ref.mu.Lock()
	defer t.ref.mu.Unlock()
	if t.ref.idx == nil {
		ix := &refIndex{by: map[string][]int32{}}
		root := t.doc.Root()
		for n := nextNode(root, root, false); n.Valid(); n = nextNode(n, root, false) {
			if n.IsElement() {
				ix.add(n, t.cfg.maxIDRefs)
			}
		}
		t.ref.idx = ix
	}
	return t.ref.idx
}

// builtRefs returns the index if it has been built.
func (t *AXTree) builtRefs() *refIndex {
	t.ref.mu.Lock()
	defer t.ref.mu.Unlock()
	return t.ref.idx
}

// add records the ID references an element states.
func (ix *refIndex) add(n onehtml.Node, limit int) {
	for a := range n.Attrs() {
		name := a.Name()
		if !refAttrs[name] && !refAttrs[asciiLower(name)] {
			continue
		}
		v := a.Value()
		idx := int32(n.Index())
		note := func(id string) {
			l := ix.by[id]
			for _, x := range l {
				if x == idx {
					return
				}
			}
			ix.by[id] = append(l, idx)
		}
		if v != "" {
			note(v)
		}
		for i, id := range fields(v) {
			if i >= limit {
				break
			}
			note(id)
		}
	}
}

// statesRefs reports whether an element states any ID reference.
func statesRefs(n onehtml.Node) bool {
	for a := range n.Attrs() {
		if name := a.Name(); refAttrs[name] || refAttrs[asciiLower(name)] {
			return true
		}
	}
	return false
}
