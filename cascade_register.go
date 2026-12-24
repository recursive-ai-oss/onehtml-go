package onehtml

import (
	"errors"
	"slices"
	"strconv"

	"recursiveai.org/go/onehtml/internal/css"
	"recursiveai.org/go/onehtml/internal/style"
)

var (
	// ErrPropertySyntax is matched by [errors.Is] for a registration that is
	// not valid, a SyntaxError of CSS.registerProperty.
	ErrPropertySyntax = errors.New("onehtml: invalid property registration")
	// ErrPropertyRegistered is matched by [errors.Is] for a second
	// registration of a name, an InvalidModificationError of
	// CSS.registerProperty.
	ErrPropertyRegistered = errors.New("onehtml: property already registered")
)

// PropertyError is the error of [WithRegisteredProperties].
type PropertyError struct {
	// Name is the name of the refused registration.
	Name string
	// Reason says why it was refused.
	Reason string
	// Err is [ErrPropertySyntax] or [ErrPropertyRegistered].
	Err error
}

// Error describes the refused registration.
func (e *PropertyError) Error() string {
	return "onehtml: register property " + strconv.Quote(e.Name) + ": " + e.Reason
}

// Unwrap returns Err.
func (e *PropertyError) Unwrap() error { return e.Err }

// WithRegisteredProperties registers custom properties for the host, as
// CSS.registerProperty does (CSS Properties and Values API 1, section 4). A
// registration made here wins over an @property rule of any sheet for the same
// name, and [Styles.Registrations] lists it.
//
// Of each [PropertyRegistration], Name is "--name", taken as it is (no CSS
// escapes are read). An empty Syntax is "*", any value. Inherits defaults to
// false. The property has an initial value when HasInitialValue is set or
// InitialValue is not empty; only the universal syntax may have none, and for
// any other syntax it must match the syntax without depending on an element (no
// relative units, no var()).
//
// The error is a [*PropertyError] for the first registration that is refused,
// and the option is then nil, which [Document.Style] ignores: nothing is
// registered. A name twice in one call is an error; when two options register a
// name, the first one applied keeps it.
//
// As the user style sheets, the registrations stay with the styles through
// [Styles.Restyle]; pass the option again to a [Styles.WithContext] that reads
// its options.
func WithRegisteredProperties(props ...PropertyRegistration) (StyleOption, error) {
	regs := make([]*style.Registration, 0, len(props))
	seen := make(map[string]bool, len(props))
	for _, p := range props {
		refuse := func(reason string, err error) (StyleOption, error) {
			return nil, &PropertyError{Name: p.Name, Reason: reason, Err: err}
		}
		if len(p.Name) < 3 || p.Name[:2] != "--" {
			return refuse("not a custom property name", ErrPropertySyntax)
		}
		if seen[p.Name] {
			return refuse("registered twice", ErrPropertyRegistered)
		}
		seen[p.Name] = true
		syntax := p.Syntax
		if syntax == "" {
			syntax = "*"
		}
		if !style.ValidSyntax(syntax) {
			return refuse("invalid syntax "+strconv.Quote(p.Syntax), ErrPropertySyntax)
		}
		hasInitial := p.HasInitialValue || p.InitialValue != ""
		if hasInitial && !declarationValue(p.InitialValue) {
			return refuse("the initial value is not a declaration value", ErrPropertySyntax)
		}
		r, ok := style.NewRegistration(p.Name, syntax, p.Inherits, p.InitialValue, hasInitial)
		switch {
		case !ok && !hasInitial:
			return refuse("the syntax needs an initial value", ErrPropertySyntax)
		case !ok:
			return refuse("the initial value does not match the syntax or depends on the element", ErrPropertySyntax)
		}
		regs = append(regs, r)
	}
	return func(c *styleConfig) {
		// A config is filled once, so appending in order and keeping the first
		// of a name is all there is to do.
		for _, r := range regs {
			if !slices.ContainsFunc(c.registered, func(o *style.Registration) bool { return o.Name == r.Name }) {
				c.registered = append(c.registered, r)
			}
		}
	}, nil
}

// declarationValue reports whether s can be the value of a declaration (CSS
// Syntax 3, <declaration-value>): no broken string or url, no closing bracket
// without its opening one, and no ";" or "!" outside brackets.
func declarationValue(s string) bool {
	t, err := css.Tokenize(s, nil)
	if err != nil {
		return false
	}
	var open []css.Kind // the closers awaited
	for i := range t.Toks {
		switch k := t.Kind(i); k {
		case css.BadString, css.BadURL:
			return false
		case css.Function, css.LParen:
			open = append(open, css.RParen)
		case css.LBracket:
			open = append(open, css.RBracket)
		case css.LBrace:
			open = append(open, css.RBrace)
		case css.RParen, css.RBracket, css.RBrace:
			if len(open) == 0 || open[len(open)-1] != k {
				return false
			}
			open = open[:len(open)-1]
		case css.Semicolon:
			if len(open) == 0 {
				return false
			}
		case css.Delim:
			if len(open) == 0 && t.DelimRune(i) == '!' {
				return false
			}
		}
	}
	return true
}
