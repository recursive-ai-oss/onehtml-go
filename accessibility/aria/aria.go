// Package aria is the WAI-ARIA taxonomy: every role, state and property of
// WAI-ARIA 1.3 (Editor's Draft), the Digital Publishing module 1.1 and the
// Graphics module 1.0, with the characteristics the specifications give
// them: where a role sits in the role hierarchy, which attributes it
// requires, supports, deprecates or prohibits, where its accessible name may
// come from, and what values an attribute accepts.
//
// The data is read-only and generated from the specifications. Looking a name
// up ignores ASCII case, as the HTML and ARIA specifications compare role and
// attribute names. A zero [Role] or [Property] answers empty values, so a
// failed lookup can be used without a check.
//
// The role an element gets in a document, with its origin and the problems
// with its aria-* attributes, is computed by
// [recursiveai.org/go/onehtml/accessibility.AXTree.ElementRole].
package aria

import (
	"errors"
	"iter"
	"slices"
	"strconv"

	data "recursiveai.org/go/onehtml/internal/aria"
)

// Module names the specification that defines a role or property.
type Module uint8

const (
	// ModuleNone is the module of a zero Role or Property.
	ModuleNone Module = iota
	// ModuleARIA is WAI-ARIA itself (the 1.3 Editor's Draft).
	ModuleARIA
	// ModuleDigitalPublishing is Digital Publishing WAI-ARIA 1.1 (doc-* roles).
	ModuleDigitalPublishing
	// ModuleGraphics is WAI-ARIA Graphics 1.0 (graphics-* roles).
	ModuleGraphics
)

// String returns "WAI-ARIA", "DPUB-ARIA", "Graphics-ARIA", or "" for ModuleNone.
func (m Module) String() string {
	switch m {
	case ModuleARIA:
		return "WAI-ARIA"
	case ModuleDigitalPublishing:
		return "DPUB-ARIA"
	case ModuleGraphics:
		return "Graphics-ARIA"
	}
	return ""
}

func moduleOf(s string) Module {
	switch s {
	case "ARIA":
		return ModuleARIA
	case "DigitalPublishing":
		return ModuleDigitalPublishing
	case "Graphics":
		return ModuleGraphics
	}
	return ModuleNone
}

// ValueType is the type of an attribute's value (WAI-ARIA, "Value types").
type ValueType uint8

// The value types of ARIA states and properties.
const (
	// TypeNone is the type of a zero Property.
	TypeNone ValueType = iota
	TypeBoolean
	TypeBooleanUndefined
	TypeTristate
	TypeIDRef
	TypeIDRefList
	TypeInteger
	TypeNumber
	TypeString
	TypeToken
	TypeTokenList
)

var typeNames = [...]string{"", "boolean", "booleanUndefined", "tristate", "idref", "idrefList",
	"integer", "number", "string", "token", "tokenList"}

// String returns the type's camel-case name: "boolean", "booleanUndefined",
// "tristate", "idref", "idrefList", "integer", "number", "string", "token" or
// "tokenList".
func (t ValueType) String() string {
	if int(t) < len(typeNames) {
		return typeNames[t]
	}
	return ""
}

func typeOf(s string) ValueType {
	for i, n := range typeNames {
		if i > 0 && n == s {
			return ValueType(i)
		}
	}
	return TypeNone
}

// A Role is one WAI-ARIA role. It is a small read-only handle: copy it freely.
// The slices its methods return are copies the caller may keep or change.
type Role struct{ r *data.Role }

// LookupRole finds a role by name, ignoring ASCII case. Abstract roles are
// found too; check [Role.Abstract] before using one as an author's role.
func LookupRole(name string) (Role, bool) {
	r, ok := data.LookupRole(name)
	return Role{r}, ok
}

// Roles iterates over every role, abstract ones included, sorted by name.
func Roles() iter.Seq[Role] {
	return func(yield func(Role) bool) {
		for _, r := range data.Roles() {
			if !yield(Role{r}) {
				return
			}
		}
	}
}

// ParseRole resolves a role attribute value the way an author's list of
// fallback roles is resolved: the first space-separated token naming a known,
// non-abstract role wins (WAI-ARIA, "Roles": fallback roles). It reports
// false when no token does. It follows the taxonomy alone, so it accepts
// every role of the three modules, including the 1.3 draft's.
func ParseRole(value string) (Role, bool) {
	for i := 0; i < len(value); {
		for i < len(value) && isSpace(value[i]) {
			i++
		}
		j := i
		for j < len(value) && !isSpace(value[j]) {
			j++
		}
		if j > i {
			if r, ok := data.LookupRole(value[i:j]); ok && !r.Abstract {
				return Role{r}, true
			}
		}
		i = j
	}
	return Role{}, false
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' }

// Name returns the role's name, such as "button".
func (r Role) Name() string {
	if r.r == nil {
		return ""
	}
	return r.r.Name
}

// Module returns the specification that defines the role.
func (r Role) Module() Module {
	if r.r == nil {
		return ModuleNone
	}
	return moduleOf(r.r.Module)
}

// Abstract reports whether the role is abstract: a concept for the role
// hierarchy that authors must not use.
func (r Role) Abstract() bool { return r.r != nil && r.r.Abstract }

// Superclasses returns the role's superclass roles as the specification lists
// them (its direct parents), sorted. [Role.IsA] follows them transitively.
func (r Role) Superclasses() []string {
	return r.list(func(x *data.Role) []string { return x.Superclasses })
}

// IsA reports whether the role is the named role or inherits from it through
// any chain of superclasses. The name is matched ignoring ASCII case.
func (r Role) IsA(name string) bool {
	if r.r == nil {
		return false
	}
	want, ok := data.LookupRole(name)
	if !ok {
		return false
	}
	seen := map[string]bool{}
	stack := []*data.Role{r.r}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if x == want {
			return true
		}
		if seen[x.Name] {
			continue
		}
		seen[x.Name] = true
		for _, s := range x.Superclasses {
			if p, ok := data.LookupRole(s); ok {
				stack = append(stack, p)
			}
		}
	}
	return false
}

// RequiredContext returns the roles one of which must be an ancestor in the
// accessibility tree (the "required context role"), sorted; none for most.
func (r Role) RequiredContext() []string {
	return r.list(func(x *data.Role) []string { return x.RequiredContext })
}

// RequiredOwned returns the roles the role must own, at least one of them
// (the "required owned elements"), sorted. [Role.OwnedClosure] follows them.
func (r Role) RequiredOwned() []string {
	return r.list(func(x *data.Role) []string { return x.RequiredOwned })
}

// OwnedClosure returns every role reachable from the role through required
// owned elements, transitively, sorted. The role itself is included only
// when its own chain leads back to it.
func (r Role) OwnedClosure() []string {
	if r.r == nil {
		return nil
	}
	return data.OwnedClosure(r.r.Name)
}

// Required returns the states and properties the role requires, sorted. It
// includes those required only when the element is focusable, which
// [Role.RequiredWhenFocusable] lists.
func (r Role) Required() []string { return r.list(func(x *data.Role) []string { return x.Required }) }

// RequiredWhenFocusable returns the part of [Role.Required] that applies only
// when the element is focusable (aria-valuenow on a separator).
func (r Role) RequiredWhenFocusable() []string {
	return r.list(func(x *data.Role) []string { return x.RequiredWhenFocusable })
}

// Supported returns every state and property the role supports (its own,
// its required ones and those it inherits), sorted. Deprecated ones are
// included; see [Role.Deprecated].
func (r Role) Supported() []string { return r.list(func(x *data.Role) []string { return x.Supported }) }

// Deprecated returns the supported attributes that are deprecated on this
// role, sorted.
func (r Role) Deprecated() []string {
	return r.list(func(x *data.Role) []string { return x.Deprecated })
}

// Prohibited returns the attributes the role prohibits (aria-label on a
// paragraph), sorted.
func (r Role) Prohibited() []string {
	return r.list(func(x *data.Role) []string { return x.Prohibited })
}

// NameFromAuthor reports whether the accessible name may come from the
// author (aria-label, aria-labelledby).
func (r Role) NameFromAuthor() bool { return r.r != nil && r.r.NameFrom("author") }

// NameFromContents reports whether the accessible name may come from the
// element's content.
func (r Role) NameFromContents() bool { return r.r != nil && r.r.NameFrom("contents") }

// NameProhibited reports whether the role cannot be named.
func (r Role) NameProhibited() bool { return r.r != nil && r.r.NameFrom("prohibited") }

// NameRequired reports whether the role requires an accessible name.
func (r Role) NameRequired() bool { return r.r != nil && r.r.NameRequired }

// ChildrenPresentational reports whether the role's children are
// presentational: a button's content is not exposed as separate nodes.
func (r Role) ChildrenPresentational() bool { return r.r != nil && r.r.ChildrenPresentational }

// ImplicitValue returns the value the role gives the named attribute when the
// author left it out (the scrollbar's aria-orientation is "vertical"), and
// whether the role gives one. The name is matched ignoring ASCII case.
func (r Role) ImplicitValue(attribute string) (string, bool) {
	if r.r == nil {
		return "", false
	}
	for _, kv := range r.r.ImplicitValues {
		if asciiEqual(kv[0], attribute) {
			return kv[1], true
		}
	}
	return "", false
}

// String returns the role's name.
func (r Role) String() string { return r.Name() }

func (r Role) list(f func(*data.Role) []string) []string {
	if r.r == nil {
		return nil
	}
	return slices.Clone(f(r.r))
}

// A Property is one WAI-ARIA state or property: an aria-* attribute. It is a
// small read-only handle; the zero value is the answer to a failed lookup.
type Property struct{ p *data.Property }

// LookupProperty finds a state or property by attribute name ("aria-checked"),
// ignoring ASCII case.
func LookupProperty(name string) (Property, bool) {
	p, ok := data.LookupProperty(name)
	return Property{p}, ok
}

// Properties iterates over every state and property, sorted by name.
func Properties() iter.Seq[Property] {
	return func(yield func(Property) bool) {
		for _, p := range data.Properties() {
			if !yield(Property{p}) {
				return
			}
		}
	}
}

// Name returns the attribute name, such as "aria-checked".
func (p Property) Name() string {
	if p.p == nil {
		return ""
	}
	return p.p.Name
}

// Module returns the specification that defines the property.
func (p Property) Module() Module {
	if p.p == nil {
		return ModuleNone
	}
	return moduleOf(p.p.Module)
}

// IsState reports whether the attribute is a state (it changes with the user's
// interaction) rather than a property.
func (p Property) IsState() bool { return p.p != nil && p.p.IsState }

// ValueType returns the type of the attribute's value.
func (p Property) ValueType() ValueType {
	if p.p == nil {
		return TypeNone
	}
	return typeOf(p.p.Type)
}

// Tokens returns the allowed values of a token or token-list attribute, as
// the specification lists them, sorted. The list for aria-relevant has the
// combined "additions text" among its entries. Other types have none.
func (p Property) Tokens() []string {
	if p.p == nil {
		return nil
	}
	return slices.Clone(p.p.Tokens)
}

// Default returns the value the specification names as the default, and
// whether it names one ("false" for aria-busy, "none" for aria-sort).
func (p Property) Default() (string, bool) {
	if p.p == nil || p.p.Default == "" {
		return "", false
	}
	return p.p.Default, true
}

// Global reports whether the attribute applies to every role (a global state
// or property). A few roles prohibit some global attributes; see
// [Role.Prohibited].
func (p Property) Global() bool { return p.p != nil && p.p.Global }

// GlobalDeprecated reports whether the specification deprecates the attribute
// as a global one; roles that still support it are listed by
// [Role.Deprecated].
func (p Property) GlobalDeprecated() bool { return p.p != nil && p.p.Deprecated }

// String returns the attribute's name.
func (p Property) String() string { return p.Name() }

// Valid reports whether value is well formed for the attribute's type, without
// judging it against any element: "true", "false" (and "undefined" or "mixed"
// where the type has them) for the boolean types, an optionally signed
// decimal for integers, a decimal number, a listed token (ignoring ASCII
// case) or a space-separated list of them, a non-empty ID reference without
// white space, or a non-empty list of them. A string is always valid. A zero
// Property accepts nothing. Whether an ID refers to an element is for the
// caller to decide.
func (p Property) Valid(value string) bool {
	switch p.ValueType() {
	case TypeBoolean:
		return asciiEqual(value, "true") || asciiEqual(value, "false")
	case TypeBooleanUndefined:
		return asciiEqual(value, "true") || asciiEqual(value, "false") || asciiEqual(value, "undefined")
	case TypeTristate:
		return asciiEqual(value, "true") || asciiEqual(value, "false") || asciiEqual(value, "mixed") ||
			asciiEqual(value, "undefined")
	case TypeInteger:
		return isInteger(value)
	case TypeNumber:
		return isNumber(value)
	case TypeString:
		return true
	case TypeIDRef:
		return value != "" && !hasSpace(value)
	case TypeIDRefList:
		return len(fieldsASCII(value)) > 0
	case TypeToken:
		return p.hasToken(value)
	case TypeTokenList:
		words := fieldsASCII(value)
		for _, w := range words {
			if !p.hasToken(w) {
				return false
			}
		}
		return len(words) > 0
	}
	return false
}

// hasToken reports whether s is one of the property's tokens, or a single
// word of a multi-word entry (aria-relevant lists "additions text" as one
// entry but takes each word as a token).
func (p Property) hasToken(s string) bool {
	for _, t := range p.p.Tokens {
		if asciiEqual(t, s) {
			return true
		}
		if hasSpace(t) {
			for _, w := range fieldsASCII(t) {
				if asciiEqual(w, s) {
					return true
				}
			}
		}
	}
	return false
}

func hasSpace(s string) bool {
	for i := 0; i < len(s); i++ {
		if isSpace(s[i]) {
			return true
		}
	}
	return false
}

func fieldsASCII(s string) []string {
	var out []string
	for i := 0; i < len(s); {
		for i < len(s) && isSpace(s[i]) {
			i++
		}
		j := i
		for j < len(s) && !isSpace(s[j]) {
			j++
		}
		if j > i {
			out = append(out, s[i:j])
		}
		i = j
	}
	return out
}

func asciiEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if 'A' <= x && x <= 'Z' {
			x += 'a' - 'A'
		}
		if 'A' <= y && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

func isInteger(s string) bool {
	if s != "" && (s[0] == '-' || s[0] == '+') {
		s = s[1:]
	}
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isNumber accepts the decimal syntax of a floating-point number (optional
// sign, digits with an optional fraction, optional exponent) and nothing
// Go's parser would add: no "inf", "nan", hexadecimal or underscores.
func isNumber(s string) bool {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9', c == '+', c == '-', c == '.', c == 'e', c == 'E':
		default:
			return false
		}
	}
	_, err := strconv.ParseFloat(s, 64)
	if err == nil {
		return true
	}
	// A huge magnitude is still a number; only the syntax matters here.
	return errors.Is(err, strconv.ErrRange)
}
