// Package cssdump renders the results of the CSS Syntax parsing algorithms as
// JSON-ready values in the form of the css-parsing-tests suite, so that the
// conformance kit and the tests can compare them with the suite's expectations.
//
// It is a helper for conformance testing, not part of the onehtml library: it
// is a separate module (see go.mod in this directory, which replaces the
// library with the checkout above it), so it is outside the library's
// compatibility promise and is not in the library module's zip.
package cssdump

import (
	"fmt"

	"recursiveai.org/go/onehtml/internal/css"
)

// valueJSON renders tokens [lo,hi) in the form of the css-parsing-tests suite.
func valueJSON(t *css.Tokens, lo, hi int) []any {
	out := []any{}
	for i := lo; i < hi; i = t.Next(i) {
		out = appendValueJSON(out, t, i)
	}
	return out
}

func numType(t *css.Tokens, i int) string {
	if t.IsInteger(i) {
		return "integer"
	}
	return "number"
}

func appendValueJSON(out []any, t *css.Tokens, i int) []any {
	tok := &t.Toks[i]
	switch tok.Kind {
	case css.Whitespace:
		return append(out, " ")
	case css.Delim:
		return append(out, string(t.DelimRune(i)))
	case css.Colon:
		return append(out, ":")
	case css.Semicolon:
		return append(out, ";")
	case css.Comma:
		return append(out, ",")
	case css.CDO:
		return append(out, "<!--")
	case css.CDC:
		return append(out, "-->")
	case css.Ident:
		return append(out, []any{"ident", t.Value(i)})
	case css.AtKeyword:
		return append(out, []any{"at-keyword", t.Value(i)})
	case css.Hash:
		typ := "unrestricted"
		if tok.Flags&css.FlagID != 0 {
			typ = "id"
		}
		return append(out, []any{"hash", t.Value(i), typ})
	case css.String:
		out = append(out, []any{"string", t.Value(i)})
		if tok.Flags&css.FlagEOF != 0 {
			out = append(out, []any{"error", "eof-in-string"})
		}
		return out
	case css.BadString:
		return append(out, []any{"error", "bad-string"})
	case css.URL:
		out = append(out, []any{"url", t.Value(i)})
		if tok.Flags&css.FlagEOF != 0 {
			out = append(out, []any{"error", "eof-in-url"})
		}
		return out
	case css.BadURL:
		return append(out, []any{"error", "bad-url"})
	case css.Number:
		return append(out, []any{"number", t.Repr(i), t.Number(i), numType(t, i)})
	case css.Percentage:
		return append(out, []any{"percentage", t.Repr(i), t.Number(i), numType(t, i)})
	case css.Dimension:
		return append(out, []any{"dimension", t.Repr(i), t.Number(i), numType(t, i), t.Unit(i)})
	case css.UnicodeRange:
		return append(out, []any{"unicode-range", tok.A, tok.B})
	case css.RBrace:
		return append(out, []any{"error", "}"})
	case css.RBracket:
		return append(out, []any{"error", "]"})
	case css.RParen:
		return append(out, []any{"error", ")"})
	}
	lo, hi := t.Inner(i)
	var head []any
	switch tok.Kind {
	case css.Function:
		head = []any{"function", t.Value(i)}
	case css.LBrace:
		head = []any{"{}"}
	case css.LBracket:
		head = []any{"[]"}
	default:
		head = []any{"()"}
	}
	return append(out, append(head, valueJSON(t, lo, hi)...))
}

func nodeJSON(s *css.Sheet, n int) any {
	nd := &s.Nodes[n]
	switch nd.Kind {
	case css.NodeAtRule:
		lo, hi := s.Prelude(n)
		var block any
		if blo, bhi, ok := s.BlockRange(n); ok {
			block = valueJSON(s.Tokens, blo, bhi)
		}
		return []any{"at-rule", s.NodeName(n), valueJSON(s.Tokens, lo, hi), block}
	case css.NodeQualifiedRule:
		lo, hi := s.Prelude(n)
		blo, bhi, _ := s.BlockRange(n)
		return []any{"qualified rule", valueJSON(s.Tokens, lo, hi), valueJSON(s.Tokens, blo, bhi)}
	case css.NodeDeclaration:
		lo, hi := s.DeclValue(n)
		v := valueJSON(s.Tokens, lo, hi)
		if css.EqualFold(s.NodeName(n), "unicode-range") {
			u := s.UnicodeRangeValue(n)
			v = valueJSON(u, 0, len(u.Toks))
		}
		return []any{"declaration", s.NodeName(n), v, nd.Flags&css.NodeImportant != 0}
	}
	return []any{"error", "invalid"}
}

func childrenJSON(s *css.Sheet) []any {
	out := []any{}
	for c := range s.Children(css.Root) {
		out = append(out, nodeJSON(s, c))
	}
	return out
}

func statusJSON(s *css.Sheet, st css.Status) any {
	if st != css.StatusOK {
		return []any{"error", st.String()}
	}
	return nodeJSON(s, int(s.Nodes[css.Root].FirstChild))
}

// Entry points accepted by [Parse].
const (
	ComponentValueList = "component-value-list"
	ComponentValue     = "component-value"
	Declaration        = "declaration"
	Rule               = "rule"
	DeclarationList    = "declaration-list"
	BlockContents      = "block-contents"
	Stylesheet         = "stylesheet"
	RuleList           = "rule-list"
	AnPlusB            = "an+b"
)

// Parse applies one entry point of CSS Syntax to src and returns the result
// in the suite's form: nested []any, strings, numbers and booleans, nil for
// a JSON null. An unknown entry or a parser limit is an error.
func Parse(entry, src string) (any, error) {
	switch entry {
	case ComponentValueList:
		t, err := css.Tokenize(src, nil)
		if err != nil {
			return nil, err
		}
		return valueJSON(t, 0, len(t.Toks)), nil
	case ComponentValue:
		t, err := css.Tokenize(src, nil)
		if err != nil {
			return nil, err
		}
		i, st := t.ParseComponentValue(0, len(t.Toks))
		if st != css.StatusOK {
			return []any{"error", st.String()}, nil
		}
		return appendValueJSON(nil, t, i)[0], nil
	case Declaration:
		s, st, err := css.ParseDeclaration(src, nil)
		if err != nil {
			return nil, err
		}
		return statusJSON(s, st), nil
	case Rule:
		s, st, err := css.ParseRule(src, nil)
		if err != nil {
			return nil, err
		}
		return statusJSON(s, st), nil
	case DeclarationList:
		s, err := css.ParseDeclarationList(src, nil)
		if err != nil {
			return nil, err
		}
		return childrenJSON(s), nil
	case BlockContents:
		s, err := css.ParseBlockContents(src, nil)
		if err != nil {
			return nil, err
		}
		return childrenJSON(s), nil
	case Stylesheet, RuleList:
		s, err := css.ParseStylesheet(src, nil)
		if err != nil {
			return nil, err
		}
		return childrenJSON(s), nil
	case AnPlusB:
		t, err := css.Tokenize(src, nil)
		if err != nil {
			return nil, err
		}
		a, b, ok := t.ParseANB(0, len(t.Toks))
		if !ok {
			return nil, nil
		}
		return []any{a, b}, nil
	}
	return nil, fmt.Errorf("cssdump: unknown entry %q", entry)
}

// ParseStylesheetBytes decodes the bytes of a stylesheet (protocol and
// environment are the transport's and the referring document's encoding
// labels, either may be empty), parses it, and returns the list of rules and
// the lower-case name of the encoding used.
func ParseStylesheetBytes(b []byte, protocol, environment string) (rules any, encoding string, err error) {
	text, enc := css.DecodeStylesheet(b, protocol, environment, css.StdEncodings)
	s, err := css.ParseStylesheet(text, nil)
	if err != nil {
		return nil, "", err
	}
	return childrenJSON(s), enc, nil
}
