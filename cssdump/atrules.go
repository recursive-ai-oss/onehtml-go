package cssdump

import "recursiveai.org/go/onehtml/internal/css"

// knownAtRules are the at-rules whose kind is their lower-cased name; any
// other at-rule is "unknown".
var knownAtRules = map[string]bool{
	"font-face": true, "keyframes": true, "page": true, "scope": true, "property": true,
	"counter-style": true, "font-feature-values": true, "font-palette-values": true,
	"starting-style": true, "position-try": true, "view-transition": true, "viewport": true,
	"document": true, "custom-media": true,
}

// atRules lists the at-rules of a sheet in document order (nested ones after
// their parent) with the typed fields of their kind.
func (v *viewer) atRules(s *css.Sheet) []any {
	out := []any{}
	// Pre-order walk with an explicit stack; children are pushed in reverse.
	stack := []int32{css.Root}
	var kids []int32
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if s.Nodes[n].Kind == css.NodeAtRule {
			out = append(out, v.atRule(s, int(n)))
		}
		kids = kids[:0]
		for c := s.Nodes[n].FirstChild; c != css.None; c = s.Nodes[c].NextSib {
			kids = append(kids, c)
		}
		for k := len(kids) - 1; k >= 0; k-- {
			stack = append(stack, kids[k])
		}
	}
	return out
}

func (v *viewer) text(sp css.Span) string { return v.t.Src[sp.Start:sp.End] }

func (v *viewer) atRule(s *css.Sheet, n int) map[string]any {
	t := v.t
	name := s.NodeName(n)
	lower := css.ASCIILower(name)
	o := map[string]any{"name": name}
	lo, hi := s.Prelude(n)
	lo, hi = t.TrimWS(lo, hi)
	prelude := v.text(t.SpanOf(lo, hi))
	hasBlock := s.Nodes[n].Block != css.None
	switch lower {
	case "media":
		o["kind"] = "media"
		o["queries"] = prelude
	case "supports":
		o["kind"] = "supports"
		o["condition"] = prelude
	case "layer":
		o["kind"] = "layer"
		o["statement"] = !hasBlock
		names := []any{}
		t.SplitComma(lo, hi, func(a, b int) bool {
			a, b = t.TrimWS(a, b)
			if b > a {
				names = append(names, t.Text(a, b))
			}
			return true
		})
		o["names"] = names
	case "import":
		o["kind"] = "import"
		v.importFields(o, lo, hi)
	case "namespace":
		o["kind"] = "namespace"
		var prefix, uri any
		for i := lo; i < hi; i = t.Next(i) {
			switch t.Toks[i].Kind {
			case css.Ident:
				if prefix == nil && uri == nil {
					prefix = t.Value(i)
				}
			case css.String, css.URL:
				if uri == nil {
					uri = t.Value(i)
				}
			case css.Function:
				if uri == nil && t.ValueEquals(i, "url") {
					uri = v.innerString(i)
				}
			}
		}
		o["prefix"], o["uri"] = prefix, uri
	case "container":
		o["kind"] = "container"
		var cname any
		first := lo
		if first < hi && t.Toks[first].Kind == css.Ident && !t.ValueEquals(first, "not") {
			cname = t.Value(first)
			first = t.SkipWS(first+1, hi)
		}
		o["container_name"] = cname
		o["condition"] = v.text(t.SpanOf(first, hi))
	case "charset":
		o["kind"] = "charset"
		var enc any
		if lo < hi && t.Toks[lo].Kind == css.String {
			enc = t.Value(lo)
		}
		o["encoding"] = enc
	default:
		if knownAtRules[lower] {
			o["kind"] = lower
		} else {
			o["kind"] = "unknown"
		}
	}
	return o
}

// innerString is the string inside url("...") written as a function.
func (v *viewer) innerString(i int) any {
	lo, hi := v.t.Inner(i)
	lo, hi = v.t.TrimWS(lo, hi)
	if lo < hi && v.t.Toks[lo].Kind == css.String {
		return v.t.Value(lo)
	}
	return nil
}

// importFields reads the prelude of @import (CSS Cascade 5, "@import"): a
// url, then optional layer, supports() and a media query list.
func (v *viewer) importFields(o map[string]any, lo, hi int) {
	t := v.t
	i := lo
	var url any
	switch {
	case i < hi && (t.Toks[i].Kind == css.String || t.Toks[i].Kind == css.URL):
		url = t.Value(i)
		i = t.Next(i)
	case i < hi && t.Toks[i].Kind == css.Function && t.ValueEquals(i, "url"):
		url = v.innerString(i)
		i = t.Next(i)
	}
	o["url"] = url
	o["has_layer"] = false
	o["layer_name"] = nil
	o["supports"] = nil
	i = t.SkipWS(i, hi)
	if i < hi && t.Toks[i].Kind == css.Ident && t.ValueEquals(i, "layer") {
		o["has_layer"] = true
		i = t.SkipWS(i+1, hi)
	} else if i < hi && t.Toks[i].Kind == css.Function && t.ValueEquals(i, "layer") {
		o["has_layer"] = true
		a, b := t.Inner(i)
		a, b = t.TrimWS(a, b)
		o["layer_name"] = t.Text(a, b)
		i = t.SkipWS(t.Next(i), hi)
	}
	if i < hi && t.Toks[i].Kind == css.Function && t.ValueEquals(i, "supports") {
		a, b := t.Inner(i)
		a, b = t.TrimWS(a, b)
		o["supports"] = t.Text(a, b)
		i = t.SkipWS(t.Next(i), hi)
	}
	o["media"] = v.text(t.SpanOf(i, hi))
}
