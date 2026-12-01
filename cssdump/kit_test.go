package cssdump

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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
			got, err := run(entry, items[k])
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

// run applies one entry point to the suite's input, which is a string, or for
// stylesheet-bytes an object holding the bytes as code points below 256.
func run(entry string, in any) (any, error) {
	if entry == "stylesheet-bytes" {
		m := in.(map[string]any)
		var raw []byte
		for _, r := range m["css_bytes"].(string) {
			raw = append(raw, byte(r))
		}
		str := func(k string) string { s, _ := m[k].(string); return s }
		rules, enc, err := ParseStylesheetBytes(raw, str("protocol_encoding"), str("environment_encoding"))
		if err != nil {
			return nil, err
		}
		return []any{rules, enc}, nil
	}
	return Parse(entry, in.(string))
}
