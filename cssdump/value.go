package cssdump

import (
	"sort"

	"recursiveai.org/go/onehtml/internal/style"
)

// LengthContext supplies what relative lengths measure; see the library's
// style package for the defaults.
type LengthContext = style.LengthContext

// ValueArgs select and parameterise one value-layer function for [Value].
type ValueArgs struct {
	Kind        string // quantity, calc, color, expand, validate, property or var
	Allow       []string
	PercentBase *float64
	Context     LengthContext
	Scheme      string // "light" or "dark"
	ConvertTo   string
	Property    string
	Name        string
	Properties  map[string]string
}

// Value applies one value-layer function to text and returns the answer's
// fields as JSON-ready values.
func Value(a ValueArgs, text string) (map[string]any, error) {
	text = fixSurrogates(text)
	switch a.Kind {
	case "quantity", "calc":
		q := style.ParseQuantity(text, style.QuantityOptions{Allow: a.Allow, PercentBase: a.PercentBase, Context: a.Context})
		out := map[string]any{"valid": q.Valid}
		if q.Valid {
			out["css"] = q.CSS
			out["dimension"] = q.Dimension
			out["contains_percentage"] = q.ContainsPercentage
			if q.HasResolved {
				out["resolved"] = q.Resolved
			}
		}
		return out, nil
	case "color":
		c := style.ParseColorInfo(text, a.Scheme == "dark", a.ConvertTo)
		out := map[string]any{"valid": c.Valid}
		if !c.Valid {
			return out, nil
		}
		if c.CurrentColor {
			out["current_color"] = true
			return out, nil
		}
		out["current_color"] = false
		out["space"] = c.Space
		out["components"] = components(c.Components, c.Missing)
		out["alpha"] = alpha(c.Alpha, c.AlphaNone)
		out["rgba8"] = []any{c.RGBA8[0], c.RGBA8[1], c.RGBA8[2], c.RGBA8[3]}
		if c.SystemName != "" {
			out["system_name"] = c.SystemName
		}
		if c.HasConverted {
			out["converted"] = map[string]any{"space": c.Converted.Space,
				"components": components(c.Converted.Components, c.Converted.Missing),
				"alpha":      alpha(c.Converted.Alpha, c.Converted.AlphaNone)}
		}
		return out, nil
	case "expand":
		status, lh := style.ExpandShorthand(a.Property, text)
		list := []any{}
		for _, l := range lh {
			list = append(list, map[string]any{"name": l.Name, "value": l.Value})
		}
		return map[string]any{"status": status, "longhands": list}, nil
	case "validate":
		return map[string]any{"valid": style.ValidDeclaration(a.Property, text)}, nil
	case "property":
		p := style.LookupProperty(a.Name)
		out := map[string]any{"known": p.Known}
		if !p.Known {
			return out, nil
		}
		out["name"] = p.Name
		out["alias_of"] = nilIfEmpty(p.AliasOf)
		out["shorthand"] = p.Shorthand
		out["longhands"] = strs(p.Longhands)
		out["reset_longhands"] = strs(p.ResetLonghands)
		out["logical_group"] = nilIfEmpty(p.LogicalGroup)
		switch p.Inherited {
		case 1:
			out["inherited"] = true
		case 0:
			out["inherited"] = false
		default:
			out["inherited"] = nil
		}
		out["initial"] = nilIfEmpty(p.Initial)
		return out, nil
	case "var":
		res, ok, props := style.SubstituteVar(text, a.Properties)
		out := map[string]any{"valid": ok}
		if ok {
			out["text"] = res
		} else {
			out["text"] = nil
		}
		cp := map[string]any{}
		for k, v := range props {
			cp[k] = v
		}
		out["custom_properties"] = cp
		return out, nil
	}
	return nil, errUnknown(a.Kind)
}

type errUnknown string

func (e errUnknown) Error() string { return "cssdump: unknown value kind " + string(e) }

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func strs(l []string) []any {
	l = append([]string(nil), l...)
	sort.Strings(l)
	out := make([]any, len(l))
	for i, s := range l {
		out[i] = s
	}
	return out
}

func components(c [3]float64, miss [3]bool) []any {
	out := make([]any, 3)
	for i := range out {
		if miss[i] {
			out[i] = nil
		} else {
			out[i] = c[i]
		}
	}
	return out
}

func alpha(a float64, none bool) any {
	if none {
		return nil
	}
	return a
}
