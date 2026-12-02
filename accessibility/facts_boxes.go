package accessibility

import (
	"recursiveai.org/go/onehtml"
)

// BoxFact says an element has a layout box.
type BoxFact struct {
	// Element is the element of the document the box belongs to.
	Element onehtml.Node
	// BorderBox is x, y, width and height in CSS pixels.
	BorderBox [4]float64
}

// FactsFromBoxes builds [Facts] for doc from boxes alone, for a renderer
// that is not a browser: an element with a box is drawn, an element with none
// is treated as display: none by the layout-aware choices of the tree, and
// the non-blank text of a drawn element is drawn inside its box. No computed
// styles are carried, so the choices that read a style (list markers,
// generated boxes) are not made. An element given twice keeps its last box;
// nodes of another document are ignored.
func FactsFromBoxes(doc *onehtml.Document, boxes []BoxFact) (*Facts, error) {
	if doc == nil || doc.Len() == 0 {
		return nil, ErrNoDocument
	}
	box := map[int]([4]float64){}
	for _, b := range boxes {
		if b.Element.Valid() && b.Element.Document() == doc && b.Element.IsElement() {
			box[b.Element.Index()] = b.BorderBox
		}
	}
	strs := []string{}
	intern := map[string]int32{}
	str := func(s string) int32 {
		if i, ok := intern[s]; ok {
			return i
		}
		i := int32(len(strs))
		strs = append(strs, s)
		intern[s] = i
		return i
	}
	var d snapDoc
	n := &d.Nodes
	add := func(parent int32, typ int32, name, value string) int32 {
		i := int32(len(n.ParentIndex))
		n.ParentIndex = append(n.ParentIndex, parent)
		n.NodeType = append(n.NodeType, typ)
		n.NodeName = append(n.NodeName, str(name))
		n.NodeValue = append(n.NodeValue, str(value))
		return i
	}
	layout := func(node int32, b [4]float64, text string, drawn bool) {
		li := int32(len(d.Layout.NodeIndex))
		d.Layout.NodeIndex = append(d.Layout.NodeIndex, node)
		d.Layout.Bounds = append(d.Layout.Bounds, []float64{b[0], b[1], b[2], b[3]})
		d.Layout.Text = append(d.Layout.Text, str(text))
		if drawn {
			d.TextBoxes.LayoutIndex = append(d.TextBoxes.LayoutIndex, li)
		}
	}
	root := doc.Root()
	snap := map[int]int32{root.Index(): add(-1, 9, "#document", "")}
	for dn := nextNode(root, root, false); dn.Valid(); dn = nextNode(dn, root, false) {
		p, ok := snap[dn.Parent().Index()]
		if !ok {
			continue
		}
		switch dn.Kind() {
		case onehtml.ElementNode:
			i := add(p, 1, dn.Name(), "")
			snap[dn.Index()] = i
			if b, ok := box[dn.Index()]; ok {
				layout(i, b, "", false)
			}
		case onehtml.TextNode:
			i := add(p, 3, "#text", dn.Data())
			snap[dn.Index()] = i
			if pb, ok := box[dn.Parent().Index()]; ok && trimSpace(dn.Data()) != "" {
				layout(i, pb, dn.Data(), true)
			}
		}
	}
	return &Facts{doc: d, docs: []snapDoc{d}, strs: strs, styles: map[string]int{}}, nil
}
