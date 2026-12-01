package css

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The kit cases live outside this repository. Point ONEHTML_KIT at a checkout
// of the conformance kit to run them.
func kitDir(t *testing.T) string {
	t.Helper()
	d := os.Getenv("ONEHTML_KIT")
	if d == "" {
		t.Skip("ONEHTML_KIT is not set")
	}
	return d
}

// testEncodings knows the labels of UTF-8, UTF-16 and the two ISO 8859 parts
// the stylesheet byte cases use.
type testEncodings struct{}

func (testEncodings) Lookup(label string) (string, bool) {
	if n, ok := lookupBuiltin(label); ok {
		return n, true
	}
	switch ASCIILower(strings.Trim(label, " \t\n\r\f")) {
	case "iso-8859-2", "iso8859-2", "latin2":
		return "iso-8859-2", true
	case "iso-8859-5", "iso8859-5", "cyrillic":
		return "iso-8859-5", true
	}
	return "", false
}

func (testEncodings) Decode(name string, b []byte) string {
	tab, ok := testTables[name]
	if !ok {
		return decodeUTF8(b)
	}
	var sb strings.Builder
	for _, c := range b {
		if c < 0x80 {
			sb.WriteByte(c)
		} else {
			sb.WriteRune(tab[c-0x80])
		}
	}
	return sb.String()
}

// valueJSON renders tokens [lo,hi) in the form of the css-parsing-tests suite.
func valueJSON(t *Tokens, lo, hi int) []any {
	out := []any{}
	for i := lo; i < hi; i = t.Next(i) {
		out = appendValueJSON(out, t, i)
	}
	return out
}

func numType(t *Tokens, i int) string {
	if t.IsInteger(i) {
		return "integer"
	}
	return "number"
}

func appendValueJSON(out []any, t *Tokens, i int) []any {
	tok := &t.Toks[i]
	switch tok.Kind {
	case Whitespace:
		return append(out, " ")
	case Delim:
		return append(out, string(t.DelimRune(i)))
	case Colon:
		return append(out, ":")
	case Semicolon:
		return append(out, ";")
	case Comma:
		return append(out, ",")
	case CDO:
		return append(out, "<!--")
	case CDC:
		return append(out, "-->")
	case Ident:
		return append(out, []any{"ident", t.Value(i)})
	case AtKeyword:
		return append(out, []any{"at-keyword", t.Value(i)})
	case Hash:
		typ := "unrestricted"
		if tok.Flags&FlagID != 0 {
			typ = "id"
		}
		return append(out, []any{"hash", t.Value(i), typ})
	case String:
		out = append(out, []any{"string", t.Value(i)})
		if tok.Flags&FlagEOF != 0 {
			out = append(out, []any{"error", "eof-in-string"})
		}
		return out
	case BadString:
		return append(out, []any{"error", "bad-string"})
	case URL:
		out = append(out, []any{"url", t.Value(i)})
		if tok.Flags&FlagEOF != 0 {
			out = append(out, []any{"error", "eof-in-url"})
		}
		return out
	case BadURL:
		return append(out, []any{"error", "bad-url"})
	case Number:
		return append(out, []any{"number", t.Repr(i), t.Number(i), numType(t, i)})
	case Percentage:
		return append(out, []any{"percentage", t.Repr(i), t.Number(i), numType(t, i)})
	case Dimension:
		return append(out, []any{"dimension", t.Repr(i), t.Number(i), numType(t, i), t.Unit(i)})
	case UnicodeRange:
		return append(out, []any{"unicode-range", tok.A, tok.B})
	case RBrace:
		return append(out, []any{"error", "}"})
	case RBracket:
		return append(out, []any{"error", "]"})
	case RParen:
		return append(out, []any{"error", ")"})
	}
	lo, hi := t.Inner(i)
	var head []any
	switch tok.Kind {
	case Function:
		head = []any{"function", t.Value(i)}
	case LBrace:
		head = []any{"{}"}
	case LBracket:
		head = []any{"[]"}
	default:
		head = []any{"()"}
	}
	return append(out, append(head, valueJSON(t, lo, hi)...))
}

func nodeJSON(s *Sheet, n int) any {
	nd := &s.Nodes[n]
	switch nd.Kind {
	case NodeAtRule:
		lo, hi := s.Prelude(n)
		var block any
		if blo, bhi, ok := s.BlockRange(n); ok {
			block = valueJSON(s.Tokens, blo, bhi)
		}
		return []any{"at-rule", s.NodeName(n), valueJSON(s.Tokens, lo, hi), block}
	case NodeQualifiedRule:
		lo, hi := s.Prelude(n)
		blo, bhi, _ := s.BlockRange(n)
		return []any{"qualified rule", valueJSON(s.Tokens, lo, hi), valueJSON(s.Tokens, blo, bhi)}
	case NodeDeclaration:
		lo, hi := s.DeclValue(n)
		v := valueJSON(s.Tokens, lo, hi)
		if EqualFold(s.NodeName(n), "unicode-range") {
			u := s.UnicodeRangeValue(n)
			v = valueJSON(u, 0, len(u.Toks))
		}
		return []any{"declaration", s.NodeName(n), v, nd.Flags&NodeImportant != 0}
	}
	return []any{"error", "invalid"}
}

func childrenJSON(s *Sheet) []any {
	out := []any{}
	for c := range s.Children(Root) {
		out = append(out, nodeJSON(s, c))
	}
	return out
}

func statusJSON(s *Sheet, st Status) any {
	if st != StatusOK {
		return []any{"error", st.String()}
	}
	return nodeJSON(s, int(s.Nodes[Root].FirstChild))
}

// runEntry applies one entry point to input and returns the suite's form.
func runEntry(entry string, in any) (any, error) {
	if entry == "stylesheet-bytes" {
		m := in.(map[string]any)
		var raw []byte
		for _, r := range m["css_bytes"].(string) {
			raw = append(raw, byte(r))
		}
		str := func(k string) string { s, _ := m[k].(string); return s }
		text, enc := DecodeStylesheet(raw, str("protocol_encoding"), str("environment_encoding"), testEncodings{})
		s, err := ParseStylesheet(text, nil)
		if err != nil {
			return nil, err
		}
		return []any{childrenJSON(s), enc}, nil
	}
	src := in.(string)
	switch entry {
	case "component-value-list":
		t, err := Tokenize(src, nil)
		if err != nil {
			return nil, err
		}
		return valueJSON(t, 0, len(t.Toks)), nil
	case "component-value":
		t, err := Tokenize(src, nil)
		if err != nil {
			return nil, err
		}
		i, st := t.ParseComponentValue(0, len(t.Toks))
		if st != StatusOK {
			return []any{"error", st.String()}, nil
		}
		return appendValueJSON(nil, t, i)[0], nil
	case "declaration":
		s, st, err := ParseDeclaration(src, nil)
		if err != nil {
			return nil, err
		}
		return statusJSON(s, st), nil
	case "rule":
		s, st, err := ParseRule(src, nil)
		if err != nil {
			return nil, err
		}
		return statusJSON(s, st), nil
	case "declaration-list":
		s, err := ParseDeclarationList(src, nil)
		if err != nil {
			return nil, err
		}
		return childrenJSON(s), nil
	case "block-contents":
		s, err := ParseBlockContents(src, nil)
		if err != nil {
			return nil, err
		}
		return childrenJSON(s), nil
	case "stylesheet", "rule-list":
		s, err := ParseStylesheet(src, nil)
		if err != nil {
			return nil, err
		}
		return childrenJSON(s), nil
	case "an+b":
		t, err := Tokenize(src, nil)
		if err != nil {
			return nil, err
		}
		a, b, ok := t.ParseANB(0, len(t.Toks))
		if !ok {
			return nil, nil
		}
		return []any{a, b}, nil
	}
	return nil, fmt.Errorf("unknown entry %q", entry)
}

// normalize turns a value into what encoding/json would decode, so numbers and
// nested slices compare by value.
func normalize(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		panic(err)
	}
	return out
}

func TestKitCSSSyntax(t *testing.T) {
	dir := filepath.Join(kitDir(t), "suites", "css-syntax", "css-parsing-tests")
	var src struct {
		Entries   map[string]string `json:"entries"`
		Overrides map[string]struct {
			Value any `json:"value"`
		} `json:"overrides"`
	}
	data, err := os.ReadFile(filepath.Join(dir, "source.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &src); err != nil {
		t.Fatal(err)
	}
	total, failed := 0, 0
	for file, entry := range src.Entries {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		var items []any
		if err := json.Unmarshal(data, &items); err != nil {
			t.Fatal(err)
		}
		for k := 0; k+1 < len(items); k += 2 {
			id := fmt.Sprintf("%s#%d", file, k/2)
			want := items[k+1]
			if o, ok := src.Overrides[id]; ok {
				want = o.Value
			}
			total++
			got, err := runEntry(entry, items[k])
			if err != nil {
				t.Errorf("%s: %v", id, err)
				failed++
				continue
			}
			if !reflect.DeepEqual(normalize(got), normalize(want)) {
				failed++
				g, _ := json.Marshal(got)
				w, _ := json.Marshal(want)
				in, _ := json.Marshal(items[k])
				t.Errorf("%s: input %s\n got  %s\n want %s", id, in, g, w)
			}
		}
	}
	t.Logf("css-syntax: %d cases, %d failed", total, failed)
}
