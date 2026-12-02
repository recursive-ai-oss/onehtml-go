package accessibility

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml"
)

// AttrCheck says how strictly the attributes of the snapshot must match the
// document's when [Facts.Map] pairs them.
type AttrCheck uint8

const (
	// AttrValues (the default): every element has the same attribute names
	// with the same values, in any order.
	AttrValues AttrCheck = iota
	// AttrNames: the same attribute names; values may differ (a script may
	// have changed them).
	AttrNames
	// AttrNone: attributes are not compared.
	AttrNone
)

type mapConfig struct {
	attrs    AttrCheck
	docIndex int
	vw, vh   float64
	hasVP    bool
}

// MapOption configures [Facts.Map].
type MapOption func(*mapConfig)

// WithAttributeCheck sets how attributes are compared (default [AttrValues]).
func WithAttributeCheck(c AttrCheck) MapOption { return func(m *mapConfig) { m.attrs = c } }

// WithDocumentIndex maps the snapshot's document of that index instead of
// the first (the page's).
func WithDocumentIndex(i int) MapOption { return func(m *mapConfig) { m.docIndex = i } }

// WithViewport states the viewport the capture was taken in, in CSS pixels.
// Background samples taken in another viewport are refused. Without it the
// document's content size stands in.
func WithViewport(width, height float64) MapOption {
	return func(m *mapConfig) { m.vw, m.vh, m.hasVP = width, height, true }
}

func refusal(reason, format string, a ...any) error {
	return &FactsError{Kind: "refused", Reason: reason, Msg: fmt.Sprintf(format, a...)}
}

// checkAttrs compares an element's attributes with snapshot node s.
func (f *Facts) checkAttrs(dn onehtml.Node, s int32, mode AttrCheck) error {
	if mode == AttrNone {
		return nil
	}
	var row []int32
	if int(s) < len(f.doc.Nodes.Attributes) {
		row = f.doc.Nodes.Attributes[s]
	}
	have := make(map[string]string, len(row)/2)
	for i := 0; i+1 < len(row); i += 2 {
		have[asciiLower(f.str(row[i]))] = f.str(row[i+1])
	}
	count := 0
	for a := range dn.Attrs() {
		count++
		v, ok := have[asciiLower(a.Name())]
		if !ok || mode == AttrValues && !sameText(v, a.Value()) {
			return refusal("attribute-mismatch", "attribute %q of <%s> differs from the snapshot's", a.Name(), dn.Name())
		}
	}
	if count != len(have) {
		return refusal("attribute-mismatch", "<%s> has other attributes than the snapshot's", dn.Name())
	}
	return nil
}

// FactsAccounting says what became of the snapshot's nodes and layout items.
type FactsAccounting struct {
	// TotalNodes is the number of snapshot nodes in all documents, and
	// LayoutItems the number of layout items of the mapped document of layout items.
	TotalNodes, LayoutItems int
	// Every layout item is counted once: LayoutMapped (the first item of a
	// node paired with a document node), LayoutDuplicate (a further item of
	// such a node, such as generated text), LayoutPseudo (an item of a
	// ::before, ::after or ::marker box), LayoutShadow (inside a shadow tree
	// or a template) or LayoutUnmapped (anything else).
	LayoutMapped, LayoutDuplicate, LayoutPseudo, LayoutShadow, LayoutUnmapped int
	// IsComplete is true when no layout item is unmapped.
	IsComplete bool
}

// NodeFacts is what the snapshot says about one node of the document.
type NodeFacts struct {
	// HasLayout is true when the node has a layout box.
	HasLayout bool
	// BorderBox is x, y, width and height in CSS pixels (zero without a box).
	BorderBox [4]float64
	// ClientRect and ScrollRect are the browser's client and scroll
	// rectangles (x, y, width, height); zero when it recorded none. A box
	// whose scroll rectangle is larger than its client rectangle overflows.
	ClientRect, ScrollRect [4]float64
	// Clickable is the browser's isClickable mark.
	Clickable bool
	// Background holds the colour samples attached with
	// [FactsMap.WithBackgroundSamples]; nil without.
	Background *Background
}

// FactsMap is a snapshot paired with one document, node by node. It is
// immutable and safe for concurrent reads.
type FactsMap struct {
	f          *Facts
	v          *factsView
	acct       FactsAccounting
	clickable  map[int32]bool
	vw, vh     float64
	background map[int]*Background
}

// Map pairs the snapshot's nodes with doc's, in document order. It refuses
// (a [*FactsError] of Kind "refused", matching [ErrFacts]) a document that is
// not the one the browser captured: reasons "document-index-out-of-range",
// "node-count-mismatch", "structure-mismatch", "text-mismatch" and
// "attribute-mismatch".
func (f *Facts) Map(doc *onehtml.Document, options ...MapOption) (*FactsMap, error) {
	if f == nil || doc == nil || doc.Len() == 0 {
		return nil, ErrNoDocument
	}
	cfg := mapConfig{}
	for _, o := range options {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.docIndex < 0 || cfg.docIndex >= len(f.docs) {
		return nil, refusal("document-index-out-of-range", "the snapshot has %d documents, not %d", len(f.docs), cfg.docIndex+1)
	}
	ff := *f
	ff.doc = f.docs[cfg.docIndex]
	v, err := ff.bind(doc, &cfg)
	if err != nil {
		return nil, err
	}
	m := &FactsMap{f: &ff, v: v, clickable: map[int32]bool{}}
	for _, i := range ff.doc.Nodes.IsClickable.Index {
		m.clickable[i] = true
	}
	if cfg.hasVP {
		m.vw, m.vh = cfg.vw, cfg.vh
	} else {
		m.vw, m.vh = ff.doc.ContentWidth, ff.doc.ContentHeight
	}
	m.account()
	return m, nil
}

func (m *FactsMap) account() {
	d := &m.f.doc
	a := &m.acct
	a.TotalNodes, a.LayoutItems = m.f.TotalNodeCount(), len(d.Layout.NodeIndex)
	mapped := make([]bool, len(d.Nodes.ParentIndex))
	for _, s := range m.v.snap {
		if s >= 0 {
			mapped[s] = true
		}
	}
	for li, ni := range d.Layout.NodeIndex {
		switch {
		case mapped[ni] && m.v.layOf[ni] == int32(li):
			a.LayoutMapped++
		case mapped[ni]:
			a.LayoutDuplicate++
		case m.v.pseud[ni] != "":
			a.LayoutPseudo++
		case m.v.skip[ni]:
			a.LayoutShadow++
		case m.isPseudoChild(ni):
			a.LayoutPseudo++
		default:
			a.LayoutUnmapped++
		}
	}
	a.IsComplete = a.LayoutUnmapped == 0
}

// isPseudoChild reports a node below a generated box (its text).
func (m *FactsMap) isPseudoChild(ni int32) bool {
	for p := m.f.doc.Nodes.ParentIndex[ni]; p >= 0; p = m.f.doc.Nodes.ParentIndex[p] {
		if m.v.pseud[p] != "" {
			return true
		}
	}
	return false
}

// Accounting reports what became of the snapshot's layout items.
func (m *FactsMap) Accounting() FactsAccounting {
	if m == nil {
		return FactsAccounting{}
	}
	return m.acct
}

// SnapshotNode returns the index of the snapshot node paired with a node of
// the mapped document, and false when there is none.
func (m *FactsMap) SnapshotNode(n onehtml.Node) (int, bool) {
	if m == nil || !n.Valid() || n.Index() >= len(m.v.snap) || m.v.snap[n.Index()] < 0 {
		return 0, false
	}
	return int(m.v.snap[n.Index()]), true
}

// Node returns the facts about a node of the mapped document; false when the
// snapshot has no counterpart for it (a comment, say).
func (m *FactsMap) Node(n onehtml.Node) (NodeFacts, bool) {
	s, ok := m.SnapshotNode(n)
	if !ok {
		return NodeFacts{}, false
	}
	var nf NodeFacts
	if li := m.v.lay[n.Index()]; li >= 0 {
		nf.HasLayout = true
		if int(li) < len(m.f.doc.Layout.Bounds) && len(m.f.doc.Layout.Bounds[li]) >= 4 {
			copy(nf.BorderBox[:], m.f.doc.Layout.Bounds[li])
		}
	}
	if li := m.v.lay[n.Index()]; li >= 0 {
		l := &m.f.doc.Layout
		if int(li) < len(l.ClientRects) && len(l.ClientRects[li]) >= 4 {
			copy(nf.ClientRect[:], l.ClientRects[li])
		}
		if int(li) < len(l.ScrollRects) && len(l.ScrollRects[li]) >= 4 {
			copy(nf.ScrollRect[:], l.ScrollRects[li])
		}
	}
	nf.Clickable = m.clickable[int32(s)]
	nf.Background = m.background[n.Index()]
	return nf, true
}

// Color is an sRGB colour with an alpha of 0 to 1.
type Color struct {
	R, G, B uint8
	A       float64
}

// Background is the sampled background colour behind a node: the median of
// the sampled pixels and the 5th and 95th percentiles.
type Background struct {
	Median, P5, P95 Color
}

type bgSample struct {
	backend  *int64
	snapshot *int
	bg       Background
}

// BackgroundSamples are background colours measured behind elements, read by
// [ParseBackgroundSamples].
type BackgroundSamples struct {
	samples []bgSample
	vw, vh  float64
	hasVP   bool
}

// ParseBackgroundSamples reads a samples document:
//
//	{"format":"onehtml-background-samples","version":1,
//	 "viewport":{"width":1280,"height":800},
//	 "samples":[{"backendNodeId":9,"median":"#102030","p5":"#fff","p95":"rgb(0,0,0)","pixels":42}]}
//
// A sample names its element by backendNodeId or, without one, by
// snapshotNode; colours are #rgb, #rgba, #rrggbb, #rrggbbaa, rgb() and rgba()
// with comma-separated numbers. p5 and p95 default to the median. Unknown
// members are ignored. Anything else is a [*FactsError] of Kind "format".
func ParseBackgroundSamples(b []byte) (*BackgroundSamples, error) {
	if len(b) > 64<<20 {
		return nil, limitErr("maxInputBytes", 64<<20)
	}
	if jsonDepth(b, 16) > 16 {
		return nil, limitErr("maxJsonDepth", 16)
	}
	var raw struct {
		Format   string `json:"format"`
		Version  int    `json:"version"`
		Viewport *struct {
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
		} `json:"viewport"`
		Samples []struct {
			Backend  *int64  `json:"backendNodeId"`
			Snapshot *int    `json:"snapshotNode"`
			Median   string  `json:"median"`
			P5       *string `json:"p5"`
			P95      *string `json:"p95"`
			Pixels   *int64  `json:"pixels"`
		} `json:"samples"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, formatErr("reading background samples: %v", err)
	}
	if raw.Format != "onehtml-background-samples" || raw.Version != 1 {
		return nil, formatErr("not a version 1 onehtml-background-samples document")
	}
	bs := &BackgroundSamples{}
	if raw.Viewport != nil {
		bs.vw, bs.vh, bs.hasVP = raw.Viewport.Width, raw.Viewport.Height, true
	}
	for _, s := range raw.Samples {
		med, ok := parseColor(s.Median)
		if !ok {
			return nil, formatErr("background colour %q is not a colour", s.Median)
		}
		smp := bgSample{backend: s.Backend, snapshot: s.Snapshot, bg: Background{Median: med, P5: med, P95: med}}
		for _, p := range []struct {
			in  *string
			dst *Color
		}{{s.P5, &smp.bg.P5}, {s.P95, &smp.bg.P95}} {
			if p.in == nil {
				continue
			}
			c, ok := parseColor(*p.in)
			if !ok {
				return nil, formatErr("background colour %q is not a colour", *p.in)
			}
			*p.dst = c
		}
		if s.Pixels != nil && *s.Pixels < 0 {
			return nil, formatErr("negative pixel count")
		}
		if s.Backend == nil && s.Snapshot == nil {
			return nil, formatErr("a sample names no node")
		}
		bs.samples = append(bs.samples, smp)
	}
	return bs, nil
}

func parseColor(s string) (Color, bool) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		h := s[1:]
		var v [8]int
		switch len(h) {
		case 3, 4:
			for i := 0; i < len(h); i++ {
				d := unhexByte(h[i])
				if d < 0 {
					return Color{}, false
				}
				v[i*2], v[i*2+1] = d, d
			}
			if len(h) == 3 {
				v[6], v[7] = 15, 15
			}
		case 6, 8:
			for i := 0; i < len(h); i++ {
				d := unhexByte(h[i])
				if d < 0 {
					return Color{}, false
				}
				v[i] = d
			}
			if len(h) == 6 {
				v[6], v[7] = 15, 15
			}
		default:
			return Color{}, false
		}
		return Color{R: uint8(v[0]*16 + v[1]), G: uint8(v[2]*16 + v[3]), B: uint8(v[4]*16 + v[5]), A: float64(v[6]*16+v[7]) / 255}, true
	}
	low := asciiLower(s)
	if (strings.HasPrefix(low, "rgb(") || strings.HasPrefix(low, "rgba(")) && strings.HasSuffix(low, ")") {
		inner := low[strings.IndexByte(low, '(')+1 : len(low)-1]
		parts := strings.Split(inner, ",")
		if len(parts) != 3 && len(parts) != 4 {
			return Color{}, false
		}
		var ch [3]uint8
		for i := 0; i < 3; i++ {
			n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
			if err != nil || n < 0 || n > 255 {
				return Color{}, false
			}
			ch[i] = uint8(n)
		}
		a := 1.0
		if len(parts) == 4 {
			f, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
			if err != nil || math.IsNaN(f) || f < 0 || f > 1 {
				return Color{}, false
			}
			a = f
		}
		return Color{ch[0], ch[1], ch[2], a}, true
	}
	return Color{}, false
}

func unhexByte(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	case b >= 'A' && b <= 'F':
		return int(b-'A') + 10
	}
	return -1
}

// WithBackgroundSamples returns a copy of the map with the samples attached
// to the nodes they name, and how many samples found their node and how many
// did not. A later sample for the same node replaces an earlier one. Samples
// taken in another viewport than the capture's are refused with a
// [*FactsError] of Kind "refused" and Reason "viewport-mismatch".
func (m *FactsMap) WithBackgroundSamples(bs *BackgroundSamples) (out *FactsMap, applied, unmatched int, err error) {
	if m == nil {
		return nil, 0, 0, ErrNoDocument
	}
	if bs != nil && bs.hasVP && (bs.vw != m.vw || bs.vh != m.vh) {
		return nil, 0, 0, refusal("viewport-mismatch", "samples were taken in a %gx%g viewport, the capture in %gx%g", bs.vw, bs.vh, m.vw, m.vh)
	}
	cp := *m
	cp.background = make(map[int]*Background, len(m.background))
	for k, v := range m.background {
		cp.background[k] = v
	}
	if bs == nil {
		return &cp, 0, 0, nil
	}
	byBackend := map[int64]int32{}
	for i, b := range m.f.doc.Nodes.BackendNodeID {
		if _, dup := byBackend[int64(b)]; !dup {
			byBackend[int64(b)] = int32(i)
		}
	}
	dom := make(map[int32]int, len(m.v.snap))
	for di, s := range m.v.snap {
		if s >= 0 {
			dom[s] = di
		}
	}
	for _, s := range bs.samples {
		sn := int32(-1)
		switch {
		case s.backend != nil:
			if v, ok := byBackend[*s.backend]; ok {
				sn = v
			}
		case s.snapshot != nil:
			if *s.snapshot >= 0 && *s.snapshot < len(m.f.doc.Nodes.ParentIndex) {
				sn = int32(*s.snapshot)
			}
		}
		di, ok := dom[sn]
		if sn < 0 || !ok {
			unmatched++
			continue
		}
		bg := s.bg
		if _, replaced := cp.background[di]; !replaced {
			applied++
		}
		cp.background[di] = &bg
	}
	return &cp, applied, unmatched, nil
}

// sameText compares two values of the document and the snapshot ignoring line
// breaks. The document is parsed from markup, where input preprocessing turns
// CR LF and CR into LF (HTML section 13.2.3.5), while a browser's DOM keeps a
// CR that came from a character reference or a script; and a snapshot may
// stand a blank value in as line breaks. Neither changes layout.
func sameText(a, b string) bool {
	return stripBreaks(a) == stripBreaks(b)
}

func stripBreaks(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	return strings.NewReplacer("\r", "", "\n", "").Replace(s)
}

// Style returns the computed style value the browser recorded for the node's
// box ("" when the node has no box or the property was not captured; a
// property is captured only if it was named when the facts were parsed).
func (m *FactsMap) Style(n onehtml.Node, property string) string {
	if m == nil || !n.Valid() {
		return ""
	}
	return m.v.style(n.Index(), property)
}

// DrawnText returns the text the browser laid out for a text node, after
// style transforms and white-space collapsing, and false when the text node
// has no layout (it was not drawn).
func (m *FactsMap) DrawnText(n onehtml.Node) (string, bool) {
	if m == nil || !n.Valid() || n.Index() >= len(m.v.lay) || m.v.lay[n.Index()] < 0 {
		return "", false
	}
	return m.v.layoutText(m.v.lay[n.Index()]), true
}

// Viewport returns the viewport size the facts were taken at: the one given to
// [WithViewport], else the snapshot's content size.
func (m *FactsMap) Viewport() (width, height float64) {
	if m == nil {
		return 0, 0
	}
	return m.vw, m.vh
}

// TextLines returns how many lines the browser broke a text node's text into:
// the number of distinct vertical positions of its text boxes. It is 0 for a
// text node with no layout or no boxes.
func (m *FactsMap) TextLines(n onehtml.Node) int {
	if m == nil || !n.Valid() || n.Index() >= len(m.v.lay) || m.v.lay[n.Index()] < 0 {
		return 0
	}
	li := m.v.lay[n.Index()]
	tb := &m.f.doc.TextBoxes
	seen := map[int64]bool{}
	for i, l := range tb.LayoutIndex {
		if l != li || i >= len(tb.Bounds) || len(tb.Bounds[i]) < 2 {
			continue
		}
		seen[int64(math.Round(tb.Bounds[i][1]*10))] = true
	}
	return len(seen)
}
