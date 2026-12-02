package cssdump

import (
	"fmt"

	"recursiveai.org/go/onehtml/internal/aria"
)

func list(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Taxonomy answers one WAI-ARIA taxonomy question as JSON-ready values. kind
// is "role" or "property" (looked up by name), "owned-closure" (by name),
// "roles" or "properties". A lookup answers {"found": bool, "record": ...},
// a closure {"closure": [...]}, a list {"names": [...]}.
func Taxonomy(kind, name string) (map[string]any, error) {
	switch kind {
	case "role":
		r, ok := aria.LookupRole(name)
		if !ok {
			return map[string]any{"found": false}, nil
		}
		from := []string{}
		for _, s := range []string{"author", "contents", "prohibited"} {
			if r.NameFrom(s) {
				from = append(from, s)
			}
		}
		return map[string]any{"found": true, "record": map[string]any{
			"name": r.Name, "abstract": r.Abstract, "superclasses": list(r.Superclasses),
			"requiredContext": list(r.RequiredContext), "requiredOwned": list(r.RequiredOwned),
			"required": list(r.Required), "supported": list(r.Supported), "deprecated": list(r.Deprecated),
			"prohibited": list(r.Prohibited), "nameFrom": from, "nameRequired": r.NameRequired,
			"childrenPresentational": r.ChildrenPresentational}}, nil
	case "property":
		p, ok := aria.LookupProperty(name)
		if !ok {
			return map[string]any{"found": false}, nil
		}
		return map[string]any{"found": true, "record": map[string]any{
			"name": p.Name, "isState": p.IsState, "type": p.Type, "tokens": list(p.Tokens),
			"global": p.Global, "deprecated": p.Deprecated}}, nil
	case "owned-closure":
		return map[string]any{"closure": list(aria.OwnedClosure(name))}, nil
	case "roles":
		names := []string{}
		for _, r := range aria.Roles() {
			names = append(names, r.Name)
		}
		return map[string]any{"names": names}, nil
	case "properties":
		names := []string{}
		for _, p := range aria.Properties() {
			names = append(names, p.Name)
		}
		return map[string]any{"names": names}, nil
	}
	return nil, fmt.Errorf("unknown taxonomy kind %q", kind)
}
