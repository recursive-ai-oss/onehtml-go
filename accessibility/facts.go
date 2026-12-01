package accessibility

import (
	"encoding/json"
	"fmt"

	"recursiveai.org/go/onehtml"
)

// Facts are what a browser's layout said about a page: a DOMSnapshot capture
// (Chrome DevTools Protocol, DOMSnapshot.captureSnapshot, protocol 1.3) of the
// same document under the same viewport. They let the tree make the choices a
// browser makes only once layout is known (which generic containers it leaves
// out, layout tables, list markers); see [WithFacts]. A Facts value is
// immutable and safe to share.
type Facts struct {
	doc    snapDoc
	strs   []string
	styles map[string]int // computed style name -> position in layout.styles rows
}

type rareString struct {
	Index []int32 `json:"index"`
	Value []int32 `json:"value"`
}

type rareBool struct {
	Index []int32 `json:"index"`
}

type snapNodes struct {
	ParentIndex    []int32    `json:"parentIndex"`
	NodeType       []int32    `json:"nodeType"`
	NodeName       []int32    `json:"nodeName"`
	NodeValue      []int32    `json:"nodeValue"`
	BackendNodeID  []int32    `json:"backendNodeId"`
	PseudoType     rareString `json:"pseudoType"`
	ShadowRootType rareString `json:"shadowRootType"`
	InputValue     rareString `json:"inputValue"`
	TextValue      rareString `json:"textValue"`
	InputChecked   rareBool   `json:"inputChecked"`
	OptionSelected rareBool   `json:"optionSelected"`
}

type snapLayout struct {
	NodeIndex   []int32     `json:"nodeIndex"`
	Styles      [][]int32   `json:"styles"`
	Bounds      [][]float64 `json:"bounds"`
	Text        []int32     `json:"text"`
	ScrollRects [][]float64 `json:"scrollRects"`
	ClientRects [][]float64 `json:"clientRects"`
}

type snapTextBoxes struct {
	LayoutIndex []int32 `json:"layoutIndex"`
}

type snapDoc struct {
	Nodes     snapNodes     `json:"nodes"`
	Layout    snapLayout    `json:"layout"`
	TextBoxes snapTextBoxes `json:"textBoxes"`
}

const maxFactsBytes = 256 << 20

// ParseFacts reads a DOMSnapshot.captureSnapshot result (the object with
// "documents" and "strings"). computedStyles is the list of property names
// the capture asked for, in order; the result does not carry it. The first
// document is the page's. Malformed input is an error, never a panic.
func ParseFacts(snapshot []byte, computedStyles []string) (*Facts, error) {
	if len(snapshot) > maxFactsBytes {
		return nil, fmt.Errorf("accessibility: snapshot larger than %d bytes", maxFactsBytes)
	}
	var raw struct {
		Documents []snapDoc `json:"documents"`
		Strings   []string  `json:"strings"`
	}
	if err := json.Unmarshal(snapshot, &raw); err != nil {
		return nil, fmt.Errorf("accessibility: reading snapshot: %w", err)
	}
	if len(raw.Documents) == 0 {
		return nil, fmt.Errorf("accessibility: snapshot has no documents")
	}
	f := &Facts{doc: raw.Documents[0], strs: raw.Strings, styles: map[string]int{}}
	for i, n := range computedStyles {
		if _, dup := f.styles[n]; !dup {
			f.styles[n] = i
		}
	}
	if err := f.validate(); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *Facts) str(i int32) string {
	if i < 0 || int(i) >= len(f.strs) {
		return ""
	}
	return f.strs[i]
}

func (f *Facts) validate() error {
	n := &f.doc.Nodes
	cnt := len(n.ParentIndex)
	if len(n.NodeType) != cnt || len(n.NodeName) != cnt {
		return fmt.Errorf("accessibility: snapshot node tables differ in length")
	}
	for i, p := range n.ParentIndex {
		if p >= int32(i) || p < -1 {
			return fmt.Errorf("accessibility: snapshot parent index of node %d is invalid", i)
		}
	}
	l := &f.doc.Layout
	for _, ni := range l.NodeIndex {
		if ni < 0 || int(ni) >= cnt {
			return fmt.Errorf("accessibility: snapshot layout refers to a missing node")
		}
	}
	if len(l.Styles) != 0 && len(l.Styles) != len(l.NodeIndex) {
		return fmt.Errorf("accessibility: snapshot layout styles differ in length")
	}
	for _, li := range f.doc.TextBoxes.LayoutIndex {
		if li < 0 || int(li) >= len(l.NodeIndex) {
			return fmt.Errorf("accessibility: snapshot text box refers to a missing layout item")
		}
	}
	for _, idx := range [][]int32{n.PseudoType.Index, n.ShadowRootType.Index} {
		for _, i := range idx {
			if i < 0 || int(i) >= cnt {
				return fmt.Errorf("accessibility: snapshot rare data refers to a missing node")
			}
		}
	}
	if len(n.PseudoType.Index) != len(n.PseudoType.Value) || len(n.ShadowRootType.Index) != len(n.ShadowRootType.Value) {
		return fmt.Errorf("accessibility: snapshot rare data is inconsistent")
	}
	return nil
}

// genBox is a generated box (::before, ::after, ::marker) of an element.
type genBox struct {
	typ    string // "before", "after", "marker"
	snap   int32  // snapshot node
	layout int32  // layout item, -1 when it has no box
}

// factsView is Facts bound to one document.
type factsView struct {
	f     *Facts
	doc   *onehtml.Document
	snap  []int32 // DOM arena index -> snapshot node, -1 when unmapped
	lay   []int32 // DOM arena index -> layout item, -1 when none
	kids  [][]int32
	gen   map[int32][]genBox // DOM element -> generated boxes
	layOf []int32            // snapshot node -> layout item, -1 when none
	extra map[int32][]int32  // snapshot node -> further layout items (generated text)
	text  map[int32]bool     // layout items with text boxes
	pseud []string           // snapshot node -> pseudo type ("" if none)
	skip  []bool             // snapshot node inside a pseudo or shadow subtree
}

func pseudoName(s string) string {
	switch s {
	case "before", "after", "marker":
		return s
	}
	return ""
}

// bind maps the snapshot onto the document. The document is expected to be
// the DOM the browser ended with (or the original markup when no script
// changed it); a different tree is refused.
func (f *Facts) bind(doc *onehtml.Document) (*factsView, error) {
	n := &f.doc.Nodes
	cnt := len(n.ParentIndex)
	v := &factsView{f: f, doc: doc, gen: map[int32][]genBox{}, text: map[int32]bool{}}
	v.pseud = make([]string, cnt)
	for k, i := range n.PseudoType.Index {
		v.pseud[i] = f.str(n.PseudoType.Value[k])
	}
	v.skip = make([]bool, cnt)
	shadow := map[int32]bool{}
	for _, i := range n.ShadowRootType.Index {
		shadow[i] = true
	}
	for i := 0; i < cnt; i++ {
		p := n.ParentIndex[i]
		if v.pseud[i] != "" || shadow[int32(i)] || (p >= 0 && v.skip[p]) {
			v.skip[i] = true
		}
		// A document fragment (template content) and other documents' roots.
		if n.NodeType[i] == 11 && i > 0 {
			v.skip[i] = true
		}
	}
	v.layOf = make([]int32, cnt)
	for i := range v.layOf {
		v.layOf[i] = -1
	}
	v.extra = map[int32][]int32{}
	for li, ni := range f.doc.Layout.NodeIndex {
		if v.layOf[ni] < 0 {
			v.layOf[ni] = int32(li)
		} else {
			// A generated box lists its text as further layout items of the same node.
			v.extra[ni] = append(v.extra[ni], int32(li))
		}
	}
	for _, li := range f.doc.TextBoxes.LayoutIndex {
		v.text[li] = true
	}
	v.kids = make([][]int32, cnt)
	for i := 0; i < cnt; i++ {
		if p := n.ParentIndex[i]; p >= 0 {
			v.kids[p] = append(v.kids[p], int32(i))
		}
	}
	// Pair snapshot nodes and DOM nodes in document order.
	v.snap = make([]int32, doc.Len())
	v.lay = make([]int32, doc.Len())
	for i := range v.snap {
		v.snap[i], v.lay[i] = -1, -1
	}
	var real []int32
	for i := 0; i < cnt; i++ {
		if v.skip[i] {
			continue
		}
		switch n.NodeType[i] {
		case 1, 3, 9:
			real = append(real, int32(i))
		}
	}
	root := doc.Root()
	j := 0
	pair := func(dn onehtml.Node) error {
		if j >= len(real) {
			return fmt.Errorf("%w: the document has more nodes than the snapshot", ErrFacts)
		}
		s := real[j]
		j++
		switch dn.Kind() {
		case onehtml.ElementNode:
			if n.NodeType[s] != 1 || asciiLower(f.str(n.NodeName[s])) != asciiLower(dn.Name()) {
				return fmt.Errorf("%w: element %q does not match snapshot node %q", ErrFacts, dn.Name(), f.str(n.NodeName[s]))
			}
		case onehtml.TextNode:
			if n.NodeType[s] != 3 {
				return fmt.Errorf("%w: a text node does not match snapshot node %q", ErrFacts, f.str(n.NodeName[s]))
			}
		}
		v.snap[dn.Index()] = s
		v.lay[dn.Index()] = v.layOf[s]
		return nil
	}
	if len(real) == 0 || n.NodeType[real[0]] != 9 {
		return nil, fmt.Errorf("%w: snapshot has no document node", ErrFacts)
	}
	j = 1
	v.snap[root.Index()] = real[0]
	for dn := nextNode(root, root, false); dn.Valid(); dn = nextNode(dn, root, false) {
		if dn.Kind() != onehtml.ElementNode && dn.Kind() != onehtml.TextNode {
			continue
		}
		if err := pair(dn); err != nil {
			return nil, err
		}
	}
	if j != len(real) {
		return nil, fmt.Errorf("%w: the snapshot has more nodes than the document", ErrFacts)
	}
	// Generated boxes belong to their host element.
	for i := 0; i < cnt; i++ {
		if v.pseud[i] == "" {
			continue
		}
		p := n.ParentIndex[i]
		if p < 0 || v.skip[p] {
			continue
		}
		name := pseudoName(v.pseud[i])
		if name == "" {
			continue
		}
		v.gen[p] = append(v.gen[p], genBox{typ: name, snap: int32(i), layout: v.layOf[i]})
	}
	// Re-key generated boxes from snapshot node to DOM index.
	byDOM := map[int32][]genBox{}
	dom := make(map[int32]int32, len(real))
	for di, s := range v.snap {
		if s >= 0 {
			dom[s] = int32(di)
		}
	}
	for p, boxes := range v.gen {
		if d, ok := dom[p]; ok {
			byDOM[d] = boxes
		}
	}
	v.gen = byDOM
	return v, nil
}

// has reports whether the DOM node has a box.
func (v *factsView) has(idx int) bool { return idx < len(v.lay) && v.lay[idx] >= 0 }

// style returns a computed style value of the node's box ("" when the node
// has no box or the property was not captured).
func (v *factsView) style(idx int, name string) string {
	if idx >= len(v.lay) || v.lay[idx] < 0 {
		return ""
	}
	return v.layStyle(v.lay[idx], name)
}

func (v *factsView) layStyle(li int32, name string) string {
	pos, ok := v.f.styles[name]
	if !ok || int(li) >= len(v.f.doc.Layout.Styles) {
		return ""
	}
	row := v.f.doc.Layout.Styles[li]
	if pos >= len(row) {
		return ""
	}
	return v.f.str(row[pos])
}

// snapStyle is a style value of a snapshot node's box.
func (v *factsView) snapStyle(s int32, name string) string {
	if li := v.layOf[s]; li >= 0 {
		return v.layStyle(li, name)
	}
	return ""
}

// textBoxed reports whether a layout item drew text.
func (v *factsView) textBoxed(li int32) bool { return li >= 0 && v.text[li] }

func (v *factsView) layoutText(li int32) string {
	if li < 0 || int(li) >= len(v.f.doc.Layout.Text) {
		return ""
	}
	return v.f.str(v.f.doc.Layout.Text[li])
}
