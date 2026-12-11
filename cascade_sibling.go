package onehtml

// siblingPlace gives the 1-based index of element id among its parent's
// element children and their number (CSS Values 5 section 7). The first ask
// for a parent numbers all of its children, so asking for every sibling of a
// long list costs one pass, not one per element. The caller holds s.mu.
func (s *Styles) siblingPlace(id int32) (index, count int) {
	d := s.doc
	p := d.nodes[id].parent
	if p < 0 {
		return 1, 1
	}
	if place, ok := s.sibPlace[id]; ok {
		return int(place[0]), int(place[1])
	}
	if s.sibPlace == nil {
		s.sibPlace = map[int32][2]int32{}
	}
	n := int32(0)
	for c := d.nodes[p].first; c >= 0; c = d.nodes[c].next {
		if d.nodes[c].kind == ElementNode {
			n++
		}
	}
	i := int32(0)
	for c := d.nodes[p].first; c >= 0; c = d.nodes[c].next {
		if d.nodes[c].kind == ElementNode {
			i++
			s.sibPlace[c] = [2]int32{i, n}
		}
	}
	place := s.sibPlace[id]
	return int(place[0]), int(place[1])
}
