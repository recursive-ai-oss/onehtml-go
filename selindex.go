package onehtml

import (
	"recursiveai.org/go/onehtml/internal/selector"
)

// A long list in :is(), :where(), :not() or the parent of nested rules is
// indexed by what each item asks of the element itself, as the rules of a sheet
// are, so that an element is tried against the few items that can match it.

// indexListSize is the length from which a list is indexed.
const indexListSize = 16

// listIndex files every item under one id, class or element name of its last
// compound, in ASCII lower case, or under rest when it names none.
type listIndex struct {
	byID, byClass, byType map[string][]*cComplex
	rest                  []*cComplex
}

func indexList(items []*cComplex) *listIndex {
	x := &listIndex{byID: map[string][]*cComplex{}, byClass: map[string][]*cComplex{}, byType: map[string][]*cComplex{}}
	// Items that read the same share a canonical last compound; one is enough.
	seen := map[*cCompound]bool{}
	for _, c := range items {
		if c.never || len(c.comps) == 0 {
			continue
		}
		last := &c.comps[len(c.comps)-1]
		if seen[last.canon] {
			continue
		}
		seen[last.canon] = true
		var bucket map[string][]*cComplex
		key, rank := "", 0
		for i := range last.simples {
			switch s := &last.simples[i]; {
			case s.Kind == selector.KindID && rank < 3:
				bucket, key, rank = x.byID, s.lname, 3
			case s.Kind == selector.KindClass && rank < 2:
				bucket, key, rank = x.byClass, s.lname, 2
			case s.Kind == selector.KindType && rank < 1:
				bucket, key, rank = x.byType, s.lname, 1
			}
		}
		if rank == 0 {
			x.rest = append(x.rest, c)
		} else {
			bucket[key] = append(bucket[key], c)
		}
	}
	return x
}

func (m *matcher) anyItem(items []*cComplex, id int32) bool {
	for _, c := range items {
		if !c.never && m.complex(c, len(c.comps)-1, id) {
			return true
		}
	}
	return false
}

// anyIndexed is anyOf for an indexed list.
func (m *matcher) anyIndexed(l *cList, id int32) bool {
	x, d := l.index, m.d
	r := &d.nodes[id]
	if m.anyItem(x.rest, id) {
		return true
	}
	if len(x.byType) > 0 && m.anyItem(x.byType[asciiLowerString(d.atomString(r.name))], id) {
		return true
	}
	if len(x.byID) > 0 {
		if v, ok := m.attrByName(r, atomID, "id"); ok && m.anyItem(x.byID[asciiLowerString(string(v))], id) {
			return true
		}
	}
	if len(x.byClass) == 0 {
		return false
	}
	v, ok := m.attrByName(r, atomClass, "class")
	if !ok {
		return false
	}
	// A class repeated many times would try its items as often: past the length
	// of the list, reading the list once is cheaper.
	tried := 0
	for i := 0; i < len(v); {
		for i < len(v) && isASCIISpace(v[i]) {
			i++
		}
		j := i
		for j < len(v) && !isASCIISpace(v[j]) {
			j++
		}
		if j > i {
			es := x.byClass[asciiLowerString(string(v[i:j]))]
			if tried += len(es); tried > len(l.items) {
				return m.anyItem(l.items, id)
			}
			if m.anyItem(es, id) {
				return true
			}
		}
		i = j
	}
	return false
}
