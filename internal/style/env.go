package style

import (
	"sort"
	"strconv"
	"strings"

	"recursiveai.org/go/onehtml/internal/css"
)

// Environment variables (CSS Environment Variables 1). env(name) and
// env(name, fallback) are replaced by text at computed-value time, like
// var(), from a map the host owns. The map is global to the document, so a
// style that reads it is keyed by the values of the names it reads: two
// elements with the same declarations and parent share a style as long as
// those values agree, and a host that changes the map finds exactly the
// styles whose inputs changed.

// envDefaults are the variables a user agent always defines, with their
// initial values (Environment Variables 1 sections 2.1, 2.2 and 2.4; the
// virtual keyboard inset variables of the VirtualKeyboard API). The title bar
// area and viewport segment variables are undefined until the host sets them:
// there is no title bar overlay or fold by default.
var envDefaults = map[string]string{
	"safe-area-inset-top":        "0px",
	"safe-area-inset-right":      "0px",
	"safe-area-inset-bottom":     "0px",
	"safe-area-inset-left":       "0px",
	"safe-area-max-inset-top":    "0px",
	"safe-area-max-inset-right":  "0px",
	"safe-area-max-inset-bottom": "0px",
	"safe-area-max-inset-left":   "0px",
	"keyboard-inset-top":         "0px",
	"keyboard-inset-right":       "0px",
	"keyboard-inset-bottom":      "0px",
	"keyboard-inset-left":        "0px",
	"keyboard-inset-width":       "0px",
	"keyboard-inset-height":      "0px",
	"preferred-text-scale":       "1",
}

// EnvDefaults returns a copy of the environment variables the user agent
// defines and their initial values.
func EnvDefaults() map[string]string {
	out := make(map[string]string, len(envDefaults))
	for k, v := range envDefaults {
		out[k] = v
	}
	return out
}

// EnvValues is the environment a style reads: the user agent defaults with
// the host's values laid over them. A host entry whose value is not a
// <declaration-value> free of substitutions is ignored, so the default (or no
// value) stays. Names are case-sensitive custom identifiers; the dimensions of
// an indexed variable follow the name, separated by single spaces
// ("viewport-segment-width 0 0").
func EnvValues(host map[string]string) map[string]string {
	out := EnvDefaults()
	for k, v := range host {
		key, ok := normalizeEnvName(k)
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if v != "" {
			t, err := css.Tokenize(v, nil)
			if err != nil || hasSubstFn(t, 0, len(t.Toks)) || !validDeclarationValue(t, 0, len(t.Toks)) {
				continue
			}
		}
		out[key] = v
	}
	return out
}

// normalizeEnvName puts a host-supplied name in the form a lookup uses.
func normalizeEnvName(name string) (string, bool) {
	t, err := css.Tokenize(name, nil)
	if err != nil {
		return "", false
	}
	key, end, ok := envKey(t, 0, len(t.Toks))
	if !ok || t.SkipWS(end, len(t.Toks)) < len(t.Toks) {
		return "", false
	}
	return key, true
}

// envKey reads "<custom-ident> <integer [0,∞]>*" from [lo, hi) and stops at a
// comma or the end. It returns the lookup key.
func envKey(t *css.Tokens, lo, hi int) (key string, end int, ok bool) {
	i := t.SkipWS(lo, hi)
	if i >= hi || t.Kind(i) != css.Ident {
		return "", i, false
	}
	name := t.Value(i)
	if wideFromIdent(name) != wideNone || asciiEq(name, "default") {
		return "", i, false // a custom-ident excludes the CSS-wide keywords and default
	}
	var sb strings.Builder
	sb.WriteString(name)
	for i = t.Next(i); ; {
		i = t.SkipWS(i, hi)
		if i >= hi || t.Kind(i) == css.Comma {
			return sb.String(), i, true
		}
		if t.Kind(i) != css.Number || !t.IsInteger(i) || t.Number(i) < 0 || t.Number(i) > 1<<31 {
			return "", i, false
		}
		sb.WriteByte(' ')
		sb.WriteString(strconv.Itoa(int(t.Number(i))))
		i = t.Next(i)
	}
}

// envFallback finds the start of the fallback of the env() function whose
// arguments are [lo, hi): the token after the first top-level comma.
func envFallback(t *css.Tokens, lo, hi int) (int, bool) {
	c := lo
	for c < hi && t.Kind(c) != css.Comma {
		c = t.Next(c)
	}
	if c >= hi {
		return 0, false
	}
	return t.SkipWS(c+1, hi), true
}

// scanEnv records the env() functions in the range and the variables they
// read. The name of a well-formed env() is always literal, so the list is
// complete.
func (d *Declaration) scanEnv(t *css.Tokens, lo, hi int) {
	for i := lo; i < hi; i++ {
		if t.Kind(i) != css.Function || !asciiEq(t.Value(i), "env") {
			continue
		}
		d.usesEnv = true
		ilo, ihi := t.Inner(i)
		key, _, ok := envKey(t, ilo, ihi)
		if !ok {
			continue
		}
		dup := false
		for _, n := range d.envNames {
			dup = dup || n == key
		}
		if !dup {
			d.envNames = append(d.envNames, key)
		}
	}
	sort.Strings(d.envNames)
}

// validEnvSyntax checks every env() in the range is well formed: a name, any
// number of indices, and an optional fallback that is a <declaration-value>.
func validEnvSyntax(t *css.Tokens, lo, hi int) bool {
	for i := lo; i < hi; i++ {
		if t.Kind(i) != css.Function || !asciiEq(t.Value(i), "env") {
			continue
		}
		ilo, ihi := t.Inner(i)
		_, end, ok := envKey(t, ilo, ihi)
		if !ok {
			return false
		}
		if end < ihi && !validDeclarationValue(t, end+1, ihi) {
			return false
		}
	}
	return true
}

// UsesEnv reports whether any declaration holds an env() function.
func UsesEnv(decls []*Declaration) bool {
	for _, d := range decls {
		if d.usesEnv {
			return true
		}
	}
	return false
}

// ReadsEnv reports whether the style was computed from a declaration that
// holds env(), so a change of the environment may change it.
func (s *Style) ReadsEnv() bool { return s.readsEnv }

// envValue is the value of an environment variable for this element: the
// host's map when the style table was given one, else the defaults.
func (s *Style) envValue(key string) (string, bool) {
	m := envDefaults
	if s != nil && s.el != nil && s.el.Env != nil {
		m = s.el.Env
	}
	v, ok := m[key]
	return v, ok
}
