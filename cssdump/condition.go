package cssdump

import (
	"fmt"

	"recursiveai.org/go/onehtml/internal/cond"
	"recursiveai.org/go/onehtml/internal/css"
	"recursiveai.org/go/onehtml/internal/selector"
	"recursiveai.org/go/onehtml/internal/style"
)

// MediaEnv is the environment a media query list is evaluated in. A nil
// pointer or empty string leaves the library's default screen.
type MediaEnv struct {
	Type                string // "screen" or "print"
	Width, Height       *float64
	DevicePixelRatio    *float64
	ColorScheme         string
	ReducedMotion       string
	ReducedTransparency string
	ReducedData         string
	Contrast            string
	ForcedColors        *bool
	Hover, AnyHover     string
	Pointer, AnyPointer string
	ColorBits           *int
}

func (m *MediaEnv) env() *cond.Env {
	e := &cond.Env{}
	if m == nil {
		return e
	}
	e.Print = m.Type == "print"
	if m.Width != nil {
		e.Width = *m.Width
	}
	if m.Height != nil {
		e.Height = *m.Height
	}
	if m.DevicePixelRatio != nil {
		e.DevicePixelRatio = *m.DevicePixelRatio
	}
	e.Dark = m.ColorScheme == "dark"
	e.ReducedMotion = m.ReducedMotion == "reduce"
	e.ReducedTransparency = m.ReducedTransparency == "reduce"
	e.ReducedData = m.ReducedData == "reduce"
	if m.Contrast != "no-preference" {
		e.Contrast = m.Contrast
	}
	if m.ForcedColors != nil {
		e.ForcedColors = *m.ForcedColors
	}
	e.HoverNone, e.AnyHoverNone = m.Hover == "none", m.AnyHover == "none"
	e.Pointer, e.AnyPointer = m.Pointer, m.AnyPointer
	if m.ColorBits != nil {
		e.ColorBits, e.Monochrome = *m.ColorBits, *m.ColorBits == 0
	}
	return e
}

// Media parses a media query list. It returns its CSSOM serialization and,
// when env is not nil, whether the list matches that environment.
func Media(text string, env *MediaEnv) (serial string, matches *bool, err error) {
	text = fixSurrogates(text)
	t, err := tokenize(text)
	if err != nil {
		return "", nil, err
	}
	serial = cond.SerializeMediaList(t, 0, len(t.Toks))
	if env != nil {
		m := cond.Matches(t, 0, len(t.Toks), env.env())
		matches = &m
	}
	return serial, matches, nil
}

func tokenize(text string) (*css.Tokens, error) {
	t, err := css.Tokenize(text, nil)
	if err != nil {
		return nil, fmt.Errorf("cssdump: %w", err)
	}
	return t, nil
}

// Supports evaluates an @supports condition against the library's property
// table and selector parser. A bare declaration ("display: grid") is accepted
// as the condition of an @import supports() function is.
func Supports(text string) (bool, error) {
	t, err := tokenize(fixSurrogates(text))
	if err != nil {
		return false, err
	}
	return cond.SupportsImport(t, 0, len(t.Toks), supportsProbes), nil
}

var supportsProbes = &cond.Probes{
	Declaration: func(name string, t *css.Tokens, lo, hi int) bool {
		_, ok := style.NewDeclaration(name, t, lo, hi, false)
		return ok
	},
	Selector: func(t *css.Tokens, lo, hi int) bool {
		l, err := selector.ParseTokens(t, lo, hi, &selector.Options{}, false)
		return err == nil && len(l.Items) == 1 && !l.Items[0].Invalid
	},
}
