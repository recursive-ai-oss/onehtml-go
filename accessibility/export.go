package accessibility

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
)

// ExportSchema is the value of the schema member of [AXTree.WriteChromeJSON].
const ExportSchema = "onehtml-ax/1"

// ExportOption configures [AXTree.WriteChromeJSON].
type ExportOption func(*exportConfig)

type exportConfig struct{ indent bool }

// WithIndent writes the JSON indented by two spaces (default: one line).
func WithIndent(on bool) ExportOption { return func(c *exportConfig) { c.indent = on } }

// exportOrder is the fixed order of a node's properties in the export.
var exportOrder = [...]string{
	"busy", "disabled", "editable", "focusable", "invalid", "keyshortcuts", "roledescription", "live", "atomic",
	"relevant", "autocomplete", "hasPopup", "level", "multiselectable", "orientation", "multiline", "readonly",
	"required", "valuemin", "valuemax", "valuetext", "checked", "expanded", "modal", "pressed", "selected",
	"posinset", "setsize", "activedescendant", "controls", "describedby", "details", "errormessage", "flowto",
	"labelledby", "owns", "url",
}

// exportType is the Chrome value type of each property.
var exportType = map[string]string{
	"busy": "boolean", "disabled": "boolean", "editable": "token", "focusable": "boolean", "invalid": "token",
	"keyshortcuts": "string", "roledescription": "string", "live": "token", "atomic": "boolean",
	"relevant": "tokenList", "autocomplete": "token", "hasPopup": "token", "level": "integer",
	"multiselectable": "boolean", "orientation": "token", "multiline": "boolean", "readonly": "boolean",
	"required": "boolean", "valuemin": "number", "valuemax": "number", "valuetext": "string",
	"checked": "tristate", "expanded": "booleanOrUndefined", "modal": "boolean", "pressed": "tristate",
	"selected": "booleanOrUndefined", "posinset": "integer", "setsize": "integer", "url": "string",
}

type jbuf struct{ bytes.Buffer }

func (b *jbuf) str(s string) {
	j, _ := json.Marshal(s)
	b.Write(j)
}

func (b *jbuf) val(typ string, v func()) {
	b.WriteString(`{"type":"` + typ + `","value":`)
	v()
	b.WriteByte('}')
}

// WriteChromeJSON writes the tree in the shape of Chrome's
// Accessibility.getFullAXTree result under a schema member:
//
//	{"schema":"onehtml-ax/1","nodes":[...]}
//
// Nodes come in tree order. Each has nodeId (the tree index as a string),
// ignored, role, parentId and childIds; an ignored node has the role none and
// its ignoredReasons; other nodes have name (with the one source that
// supplied it), description when not empty, value and properties in a fixed
// order. backendDOMNodeId is the document's node index and is absent for the
// document and for nodes made up from layout. The output is deterministic.
// InlineTextBox nodes are not part of the tree, so none is written.
func (t *AXTree) WriteChromeJSON(w io.Writer, options ...ExportOption) error {
	var cfg exportConfig
	for _, o := range options {
		if o != nil {
			o(&cfg)
		}
	}
	t.fillAll()
	var b jbuf
	b.WriteString(`{"schema":"` + ExportSchema + `","nodes":[`)
	if t.ok() {
		for i := range t.nodes {
			if i > 0 {
				b.WriteByte(',')
			}
			t.writeChromeNode(&b, Node{t, int32(i)})
		}
	}
	b.WriteString("]}")
	out := b.Bytes()
	if cfg.indent {
		var ib bytes.Buffer
		if err := json.Indent(&ib, out, "", "  "); err != nil {
			return err
		}
		ib.WriteByte('\n')
		out = ib.Bytes()
	}
	_, err := w.Write(out)
	return err
}

func (t *AXTree) writeChromeNode(b *jbuf, n Node) {
	ax := n.rec()
	b.WriteString(`{"nodeId":"` + strconv.Itoa(n.Index()) + `","ignored":`)
	b.WriteString(strconv.FormatBool(ax.ignored))
	if ax.ignored {
		if len(ax.reasons) > 0 {
			b.WriteString(`,"ignoredReasons":[`)
			for i, r := range ax.reasons {
				if i > 0 {
					b.WriteByte(',')
				}
				b.WriteString(`{"name":`)
				b.str(r)
				b.WriteString(`,"value":{"type":"boolean","value":true}}`)
			}
			b.WriteByte(']')
		}
		b.WriteString(`,"role":{"type":"role","value":"none"}`)
	} else {
		role := n.ChromeRole()
		if role == "" {
			role = "generic"
		}
		typ := "internalRole"
		if knownRoles[role] || role == "generic" {
			typ = "role"
		}
		b.WriteString(`,"role":{"type":"` + typ + `","value":`)
		b.str(role)
		b.WriteByte('}')
		b.WriteString(`,"name":{"type":"computedString","value":`)
		b.str(ax.name)
		b.WriteString(`,"sources":[`)
		t.writeNameSource(b, ax)
		b.WriteString(`]}`)
		if ax.desc != "" {
			b.WriteString(`,"description":`)
			b.val("computedString", func() { b.str(ax.desc) })
		}
		if ax.hasVal {
			b.WriteString(`,"value":`)
			b.val("string", func() { b.str(ax.value) })
		}
	}
	b.WriteString(`,"properties":[`)
	t.writeChromeProps(b, n)
	b.WriteByte(']')
	if n.id != 0 {
		b.WriteString(`,"parentId":"` + strconv.Itoa(int(ax.parent)) + `"`)
	}
	b.WriteString(`,"childIds":[`)
	for i, c := range ax.kids {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`"` + strconv.Itoa(int(c)) + `"`)
	}
	b.WriteByte(']')
	if ax.dom >= 0 && ax.kind != kDocument {
		b.WriteString(`,"backendDOMNodeId":` + strconv.Itoa(int(ax.dom)))
	}
	b.WriteByte('}')
}

func (t *AXTree) writeNameSource(b *jbuf, ax *axNode) {
	src := ax.nameSrc.src
	if ax.name == "" || src.kind == srcNone {
		return
	}
	typ := "contents"
	switch src.kind {
	case srcAttribute:
		typ = "attribute"
	case srcRelated:
		typ = "relatedElement"
	case srcPlaceholder:
		typ = "placeholder"
	}
	b.WriteString(`{"type":"` + typ + `","value":`)
	b.val("computedString", func() { b.str(ax.name) })
	if src.attr != "" {
		b.WriteString(`,"attribute":`)
		b.str(src.attr)
	}
	b.WriteByte('}')
}

func (t *AXTree) writeChromeProps(b *jbuf, n Node) {
	ax := n.rec()
	first := true
	emit := func(name, typ string, v func()) {
		if !first {
			b.WriteByte(',')
		}
		first = false
		b.WriteString(`{"name":"` + name + `","value":`)
		b.val(typ, v)
		b.WriteByte('}')
	}
	if ax.ignored {
		for _, r := range ax.reasons {
			switch r {
			case "ariaHiddenElement", "ariaHiddenSubtree", "inertElement", "inertSubtree", "notVisible", "notRendered":
				emit("hidden", "boolean", func() { b.WriteString("true") })
				return
			}
		}
		return
	}
	have := map[string]Property{}
	for _, p := range ax.props {
		have[p.Name] = p
	}
	var rels map[string]Relation
	for _, name := range exportOrder {
		switch name {
		case "activedescendant", "controls", "describedby", "details", "errormessage", "flowto", "labelledby", "owns":
			if rels == nil {
				rels = map[string]Relation{}
				for _, r := range n.Relations() {
					rels[r.Kind] = r
				}
			}
			t.writeRelation(b, &first, name, rels[name], n)
			continue
		}
		p, ok := have[name]
		if !ok {
			continue
		}
		typ := exportType[name]
		emit(name, typ, func() {
			switch p.Kind {
			case PropBool:
				b.WriteString(strconv.FormatBool(p.Bool))
			case PropInt, PropNumber:
				b.WriteString(formatNum(p.Num))
			default:
				b.str(p.Str)
			}
		})
	}
}

func (t *AXTree) writeRelation(b *jbuf, first *bool, name string, r Relation, n Node) {
	type target struct {
		dom int
		id  string
	}
	var ts []target
	for _, tg := range r.Targets {
		id, _ := tg.Get("id")
		ts = append(ts, target{tg.Index(), id})
	}
	if name == "labelledby" && len(ts) == 0 {
		// A native label names the control through a relation as well.
		for l := range n.Labels() {
			ts = append(ts, target{l.Index(), ""})
		}
	}
	if len(ts) == 0 {
		return
	}
	if !*first {
		b.WriteByte(',')
	}
	*first = false
	typ := "idrefList"
	if name == "activedescendant" {
		typ = "idref"
	}
	b.WriteString(`{"name":"` + name + `","value":{"type":"` + typ + `","relatedNodes":[`)
	for i, tg := range ts {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"backendDOMNodeId":` + strconv.Itoa(tg.dom))
		if tg.id != "" {
			b.WriteString(`,"idref":`)
			b.str(tg.id)
		}
		b.WriteByte('}')
	}
	b.WriteString(`]}}`)
}
