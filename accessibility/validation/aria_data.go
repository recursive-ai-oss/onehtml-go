package validation

import (
	"recursiveai.org/go/onehtml/internal/aria"
)

// ARIA data comes from the generated WAI-ARIA taxonomy (internal/aria): the
// roles with their required and supported attributes, and each attribute's
// value type and tokens. The overrides below are where the checker follows
// WAI-ARIA 1.2 and the ACT rules over the 1.3 draft.

type attrKind uint8

const (
	kString attrKind = iota
	kBool            // true | false
	kBoolU           // true | false | undefined
	kTri             // true | false | mixed | undefined
	kToken
	kTokens
	kInt
	kNum
	kID
	kIDs
)

type attrDef struct {
	kind   attrKind
	values []string // for tokens
	global bool
}

var attrDefs = map[string]*attrDef{}

var kindOf = map[string]attrKind{"boolean": kBool, "booleanUndefined": kBoolU, "tristate": kTri, "idref": kID,
	"idrefList": kIDs, "integer": kInt, "number": kNum, "string": kString, "token": kToken, "tokenList": kTokens}

func init() {
	for _, p := range aria.Properties() {
		d := &attrDef{kind: kindOf[p.Type], global: p.Global}
		if d.kind == kToken || d.kind == kTokens {
			d.values = p.Tokens
		}
		attrDefs[p.Name] = d
	}
	// The 1.3 draft makes these two lists of IDs and drops the deprecated
	// states from the global ones; 1.2 (which the ACT rules follow) keeps
	// them single, global and valid.
	attrDefs["aria-details"].kind = kID
	attrDefs["aria-errormessage"].kind = kID
	for _, n := range []string{"disabled", "errormessage", "haspopup", "invalid"} {
		attrDefs["aria-"+n].global = true
	}
	// "additions text" is one token of 1.3's list, not two.
	attrDefs["aria-relevant"].values = []string{"additions", "all", "removals", "text"}
}

type roleDef struct {
	supported map[string]bool
	required  []string
}

var roles = map[string]*roleDef{}

// legacySupported are attributes 1.2 lists on a role and the 1.3 draft
// dropped; they stay valid there.
var legacySupported = map[string][]string{"listitem": {"aria-level"}, "toolbar": {"aria-orientation"}}

// required1_2 are the required attributes where WAI-ARIA 1.2 differs from the
// draft: a combobox and a scrollbar require aria-controls, and a separator
// requires nothing (the draft asks for aria-valuenow on a focusable one).
var required1_2 = map[string][]string{"combobox": {"aria-controls", "aria-expanded"},
	"scrollbar": {"aria-controls", "aria-valuenow"}, "separator": nil}

func init() {
	for _, r := range aria.Roles() {
		if r.Abstract {
			continue
		}
		d := &roleDef{supported: map[string]bool{}, required: r.Required}
		if req, ok := required1_2[r.Name]; ok {
			d.required = req
			for _, a := range req {
				d.supported[a] = true
			}
		}
		for _, a := range r.Supported {
			d.supported[a] = true
		}
		for _, a := range legacySupported[r.Name] {
			d.supported[a] = true
		}
		roles[r.Name] = d
		if len(r.Prohibited) > 0 {
			prohibited[r.Name] = map[string]bool{}
			for _, a := range r.Prohibited {
				prohibited[r.Name][a] = true
			}
		}
	}
	// "presentation" is the synonym of "none"; the generated table lists
	// the prohibitions on the one name only.
	if m := prohibited["none"]; m != nil {
		prohibited["presentation"] = m
	}
}

// prohibited maps a role to the states and properties WAI-ARIA lists as
// prohibited on it (ARIA 1.2, 5.2.5), taken from the generated taxonomy.
var prohibited = map[string]map[string]bool{}

// nameProhibited lists the roles that prohibit aria-label and aria-labelledby (and
// the braille and description cousins): ARIA 1.2 "Naming prohibited".
var nameProhibited = map[string]bool{"caption": true, "code": true, "deletion": true, "emphasis": true, "generic": true,
	"insertion": true, "none": true, "paragraph": true, "presentation": true, "strong": true, "subscript": true,
	"superscript": true}

// validRole reports whether the token is a non-abstract WAI-ARIA, DPUB-ARIA or
// Graphics-ARIA role. "image" is accepted as the synonym of "img" that
// browsers and the Graphics module treat alike.
func validRole(tok string) bool {
	tok = lower(tok)
	if tok == "image" {
		return true
	}
	_, ok := roles[tok]
	return ok
}

func isWidgetRole(r string) bool {
	switch r {
	case "button", "checkbox", "combobox", "link", "listbox", "menu", "menubar", "menuitem", "menuitemcheckbox",
		"menuitemradio", "option", "radio", "scrollbar", "searchbox", "slider", "spinbutton", "switch", "tab",
		"textbox", "tree", "treeitem", "gridcell", "grid", "treegrid", "tablist":
		return true
	}
	return false
}

// globalAttr reports whether the name is a global ARIA state or property.
func globalAttr(name string) bool {
	d, ok := attrDefs[name]
	return ok && d.global
}
