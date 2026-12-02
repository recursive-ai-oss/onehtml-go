package accessibility

import (
	"encoding/json"
	"fmt"
	"strings"

	"recursiveai.org/go/onehtml"
)

// FactsLimits bound what [ParseFacts] accepts. A field of zero uses its
// default; a negative field is a limit of zero (none of the thing is allowed). Every limit is checked before the work it guards, and a limit
// error names the field.
type FactsLimits struct {
	MaxInputBytes         int // default 256 MiB
	MaxJSONDepth          int // default 64
	MaxDocuments          int // default 64
	MaxStrings            int // default 4,194,304
	MaxStringChars        int // default 16,777,216 (in bytes)
	MaxNodes              int // per document, default 4,194,304
	MaxLayoutNodes        int // per document, default 4,194,304
	MaxTextBoxes          int // per document, default 4,194,304
	MaxArrayElements      int // longest single array, default 16,777,216
	MaxNodeDepth          int // depth of the node tree, default 4096
	MaxComputedStyleNames int // default 1024
}

func (l FactsLimits) withDefaults() FactsLimits {
	def := func(v *int, d int) {
		switch {
		case *v == 0:
			*v = d
		case *v < 0:
			*v = 0
		}
	}
	def(&l.MaxInputBytes, 256<<20)
	def(&l.MaxJSONDepth, 64)
	def(&l.MaxDocuments, 64)
	def(&l.MaxStrings, 4<<20)
	def(&l.MaxStringChars, 16<<20)
	def(&l.MaxNodes, 4<<20)
	def(&l.MaxLayoutNodes, 4<<20)
	def(&l.MaxTextBoxes, 4<<20)
	def(&l.MaxArrayElements, 16<<20)
	def(&l.MaxNodeDepth, 4096)
	def(&l.MaxComputedStyleNames, 1024)
	return l
}

// FactsOption configures [ParseFacts].
type FactsOption func(*FactsLimits)

// WithFactsLimits sets the limits; fields left zero keep their defaults.
func WithFactsLimits(l FactsLimits) FactsOption { return func(c *FactsLimits) { *c = l } }

// FactsError is the error of reading or mapping facts. It matches [ErrFacts]
// with [errors.Is], and a Kind of "limit" also matches [onehtml.ErrLimit].
type FactsError struct {
	// Kind is "format" (the input is not a snapshot), "limit" (a limit of
	// [FactsLimits] was exceeded) or "refused" (a valid snapshot that does
	// not describe the document or viewport it was given).
	Kind string
	// Limit names the exceeded limit, for Kind "limit".
	Limit string
	// Reason is the short code of a refusal, for Kind "refused":
	// "document-index-out-of-range", "node-count-mismatch",
	// "structure-mismatch", "text-mismatch", "attribute-mismatch" or
	// "viewport-mismatch".
	Reason string
	Msg    string
}

// Error implements error. A limit error's text begins with the limit's name
// and a colon.
func (e *FactsError) Error() string {
	if e.Kind == "limit" {
		return e.Limit + ": " + e.Msg
	}
	return "accessibility: " + e.Msg
}

// Is matches [ErrFacts], and [onehtml.ErrLimit] for a limit.
func (e *FactsError) Is(target error) bool {
	return target == ErrFacts || e.Kind == "limit" && target == onehtml.ErrLimit
}

func formatErr(format string, a ...any) error {
	return &FactsError{Kind: "format", Msg: fmt.Sprintf(format, a...)}
}

func limitErr(name string, n int) error {
	return &FactsError{Kind: "limit", Limit: name, Msg: fmt.Sprintf("more than %d", n)}
}

// jsonDepth returns the deepest nesting of arrays and objects in b, stopping
// as soon as it exceeds max. It reads strings only to skip them.
func jsonDepth(b []byte, max int) int {
	depth, deepest := 0, 0
	for i := 0; i < len(b); i++ {
		switch b[i] {
		case '"':
			for i++; i < len(b) && b[i] != '"'; i++ {
				if b[i] == '\\' {
					i++
				}
			}
		case '{', '[':
			depth++
			if depth > deepest {
				deepest = depth
				if deepest > max {
					return deepest
				}
			}
		case '}', ']':
			depth--
		}
	}
	return deepest
}

// ParseFacts reads a DOMSnapshot.captureSnapshot result, given as the
// snapshot itself (the object with "documents" and "strings"), as a protocol
// response ({"result": snapshot}) or as a capture record ({"format": {...},
// "snapshot": snapshot}). computedStyles lists the property names the capture
// asked for, in order; when it is nil a capture record's own list is used.
// Malformed input is a [*FactsError] of Kind "format" and an exceeded limit
// one of Kind "limit"; nothing panics. Without options the limits of
// [FactsLimits] apply.
//
// A capture record must say method captureSnapshot and a protocol version
// 1.x. The first document is the page's; [Facts.Map] can use another.
func ParseFacts(b []byte, computedStyles []string, options ...FactsOption) (*Facts, error) {
	var lim FactsLimits
	for _, o := range options {
		if o != nil {
			o(&lim)
		}
	}
	lim = lim.withDefaults()
	if len(b) > lim.MaxInputBytes {
		return nil, limitErr("maxInputBytes", lim.MaxInputBytes)
	}
	if jsonDepth(b, lim.MaxJSONDepth) > lim.MaxJSONDepth {
		return nil, limitErr("maxJsonDepth", lim.MaxJSONDepth)
	}
	var top struct {
		Format *struct {
			Domain          string `json:"domain"`
			Method          string `json:"method"`
			ProtocolVersion string `json:"protocolVersion"`
			Product         string `json:"product"`
			Parameters      struct {
				ComputedStyles []string `json:"computedStyles"`
			} `json:"parameters"`
		} `json:"format"`
		Snapshot  json.RawMessage `json:"snapshot"`
		Result    json.RawMessage `json:"result"`
		Documents json.RawMessage `json:"documents"`
		Strings   []string        `json:"strings"`
	}
	if err := json.Unmarshal(b, &top); err != nil {
		return nil, formatErr("reading snapshot: %v", err)
	}
	f := &Facts{styles: map[string]int{}}
	inner := b
	switch {
	case top.Format != nil || len(top.Snapshot) > 0:
		fm := top.Format
		if fm != nil {
			if fm.Method != "" && fm.Method != "captureSnapshot" {
				return nil, formatErr("capture of method %q, not captureSnapshot", fm.Method)
			}
			if fm.ProtocolVersion != "" && !strings.HasPrefix(fm.ProtocolVersion, "1.") {
				return nil, formatErr("protocol version %q is not 1.x", fm.ProtocolVersion)
			}
			f.product, f.protocol = fm.Product, fm.ProtocolVersion
			if computedStyles == nil {
				computedStyles = fm.Parameters.ComputedStyles
			}
		}
		if len(top.Snapshot) == 0 {
			return nil, formatErr("capture has no snapshot")
		}
		inner = top.Snapshot
	case len(top.Result) > 0:
		inner = top.Result
	}
	if len(computedStyles) > lim.MaxComputedStyleNames {
		return nil, limitErr("maxComputedStyleNames", lim.MaxComputedStyleNames)
	}
	var raw struct {
		Documents []snapDoc `json:"documents"`
		Strings   []string  `json:"strings"`
	}
	if err := json.Unmarshal(inner, &raw); err != nil {
		return nil, formatErr("reading snapshot: %v", err)
	}
	if len(raw.Documents) == 0 {
		return nil, formatErr("snapshot has no documents")
	}
	if len(raw.Documents) > lim.MaxDocuments {
		return nil, limitErr("maxDocuments", lim.MaxDocuments)
	}
	if len(raw.Strings) > lim.MaxStrings {
		return nil, limitErr("maxStrings", lim.MaxStrings)
	}
	for _, s := range raw.Strings {
		if len(s) > lim.MaxStringChars {
			return nil, limitErr("maxStringChars", lim.MaxStringChars)
		}
	}
	f.docs, f.strs, f.doc = raw.Documents, raw.Strings, raw.Documents[0]
	for i, n := range computedStyles {
		if _, dup := f.styles[n]; !dup {
			f.styles[n] = i
		}
	}
	for i := range f.docs {
		if err := f.checkDoc(&f.docs[i], lim); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// checkDoc validates one document's tables: limits first, then lengths and
// references, so a later pass can index without checks.
func (f *Facts) checkDoc(d *snapDoc, lim FactsLimits) error {
	n, l := &d.Nodes, &d.Layout
	cnt := len(n.ParentIndex)
	if cnt > lim.MaxNodes {
		return limitErr("maxNodes", lim.MaxNodes)
	}
	if len(l.NodeIndex) > lim.MaxLayoutNodes {
		return limitErr("maxLayoutNodes", lim.MaxLayoutNodes)
	}
	if len(d.TextBoxes.LayoutIndex) > lim.MaxTextBoxes {
		return limitErr("maxTextBoxes", lim.MaxTextBoxes)
	}
	for _, c := range [...]int{cnt, len(n.NodeType), len(n.NodeName), len(n.NodeValue), len(n.BackendNodeID), len(n.Attributes), len(l.NodeIndex), len(l.Styles), len(l.Bounds), len(l.Text), len(d.TextBoxes.LayoutIndex)} {
		if c > lim.MaxArrayElements {
			return limitErr("maxArrayElements", lim.MaxArrayElements)
		}
	}
	if len(f.strs) > lim.MaxArrayElements {
		return limitErr("maxArrayElements", lim.MaxArrayElements)
	}
	if len(n.NodeType) != cnt || len(n.NodeName) != cnt {
		return formatErr("snapshot node tables differ in length")
	}
	for _, t := range [...]int{len(n.NodeValue), len(n.BackendNodeID), len(n.Attributes)} {
		if t != 0 && t != cnt {
			return formatErr("snapshot node tables differ in length")
		}
	}
	depth := make([]int32, cnt)
	for i, p := range n.ParentIndex {
		if p >= int32(i) || p < -1 {
			return formatErr("snapshot parent index of node %d is invalid", i)
		}
		if p >= 0 {
			depth[i] = depth[p] + 1
			if int(depth[i]) > lim.MaxNodeDepth {
				return limitErr("maxNodeDepth", lim.MaxNodeDepth)
			}
		}
	}
	ns := int32(len(f.strs))
	badStr := func(v int32) bool { return v < -1 || v >= ns }
	for _, v := range n.NodeName {
		if badStr(v) {
			return formatErr("snapshot string index out of range")
		}
	}
	for _, v := range n.NodeValue {
		if badStr(v) {
			return formatErr("snapshot string index out of range")
		}
	}
	for _, row := range n.Attributes {
		if len(row)%2 != 0 {
			return formatErr("snapshot attributes of odd length")
		}
		for _, v := range row {
			if badStr(v) {
				return formatErr("snapshot string index out of range")
			}
		}
	}
	for _, rs := range []rareString{n.PseudoType, n.ShadowRootType} {
		for _, v := range rs.Value {
			if badStr(v) {
				return formatErr("snapshot string index out of range")
			}
		}
	}
	for _, p := range []*int32{d.DocumentURL, d.BaseURL, d.Title, d.ContentLanguage, d.EncodingName} {
		if p != nil && badStr(*p) {
			return formatErr("snapshot string index out of range")
		}
	}
	cntL := len(l.NodeIndex)
	for _, ni := range l.NodeIndex {
		if ni < 0 || int(ni) >= cnt {
			return formatErr("snapshot layout refers to a missing node")
		}
	}
	if len(l.Styles) > cntL || len(l.Bounds) > cntL || len(l.Text) > cntL {
		return formatErr("snapshot layout table is longer than the layout")
	}
	if len(l.Styles) != 0 && len(l.Styles) != cntL {
		return formatErr("snapshot layout styles differ in length")
	}
	for _, row := range l.Styles {
		for _, v := range row {
			if badStr(v) {
				return formatErr("snapshot string index out of range")
			}
		}
	}
	for _, v := range l.Text {
		if badStr(v) {
			return formatErr("snapshot string index out of range")
		}
	}
	for _, li := range d.TextBoxes.LayoutIndex {
		if li < 0 || int(li) >= cntL {
			return formatErr("snapshot text box refers to a missing layout item")
		}
	}
	for _, idx := range [][]int32{n.PseudoType.Index, n.ShadowRootType.Index, n.IsClickable.Index} {
		for _, i := range idx {
			if i < 0 || int(i) >= cnt {
				return formatErr("snapshot rare data refers to a missing node")
			}
		}
	}
	if len(n.PseudoType.Index) != len(n.PseudoType.Value) || len(n.ShadowRootType.Index) != len(n.ShadowRootType.Value) {
		return formatErr("snapshot rare data is inconsistent")
	}
	return nil
}

// FactsDocument describes one document of a snapshot.
type FactsDocument struct {
	NodeCount, LayoutCount, TextBoxCount int
	URL, BaseURL, Title, Language        string
	// Encoding is the document's character encoding as the browser names it.
	Encoding                    string
	ContentWidth, ContentHeight float64
}

// Documents describes every document of the snapshot, the page's first.
func (f *Facts) Documents() []FactsDocument {
	if f == nil {
		return nil
	}
	s := func(p *int32) string {
		if p == nil {
			return ""
		}
		return f.str(*p)
	}
	out := make([]FactsDocument, len(f.docs))
	for i := range f.docs {
		d := &f.docs[i]
		out[i] = FactsDocument{
			NodeCount: len(d.Nodes.ParentIndex), LayoutCount: len(d.Layout.NodeIndex), TextBoxCount: len(d.TextBoxes.LayoutIndex),
			URL: s(d.DocumentURL), BaseURL: s(d.BaseURL), Title: s(d.Title), Language: s(d.ContentLanguage),
			Encoding: s(d.EncodingName), ContentWidth: d.ContentWidth, ContentHeight: d.ContentHeight,
		}
	}
	return out
}

// Product is the browser that made the capture ("Chrome/156..."), or "" when
// the facts were read from a bare snapshot.
func (f *Facts) Product() string {
	if f == nil {
		return ""
	}
	return f.product
}

// ProtocolVersion is the DevTools protocol version of the capture, or "".
func (f *Facts) ProtocolVersion() string {
	if f == nil {
		return ""
	}
	return f.protocol
}

// TotalNodeCount is the number of snapshot nodes in all documents.
func (f *Facts) TotalNodeCount() int {
	n := 0
	if f != nil {
		for i := range f.docs {
			n += len(f.docs[i].Nodes.ParentIndex)
		}
	}
	return n
}
