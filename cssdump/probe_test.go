package cssdump

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func asJSON(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestViewTokensAndRanges(t *testing.T) {
	// UTF-16 offsets: an astral character is two units.
	got, err := View("tokens", "component-value-list", "", "\U0001F600/*c*/ a", ViewOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var want any
	json.Unmarshal([]byte(`{"nesting_limit_reached":false,"comments":[[2,7]],"tokens":[
		{"kind":"ident","range":[0,2],"value":"\ud83d\ude00"},
		{"kind":"whitespace","range":[7,8]},
		{"kind":"ident","range":[8,9],"value":"a"}]}`), &want)
	if g := asJSON(t, got); !reflect.DeepEqual(g, want) {
		t.Errorf("tokens:\n got %v\nwant %v", g, want)
	}
}

func TestViewNodes(t *testing.T) {
	got, err := View("nodes", "stylesheet", "", "a{/*c*/b:c !important}", ViewOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var want any
	json.Unmarshal([]byte(`[{"kind":"qualified-rule","range":[0,22],"prelude_range":[0,1],"has_block":true,
		"block_closed":true,"block_range":[1,22],"content_range":[2,21],"children":[
		{"kind":"declaration","range":[7,21],"name":"b","name_range":[7,8],"colon_range":[8,9],
		 "value_range":[9,10],"important":true,"important_range":[11,21],"custom":false}]}]`), &want)
	if g := asJSON(t, got); !reflect.DeepEqual(g, want) {
		t.Errorf("nodes:\n got %v\nwant %v", g, want)
	}
}

func TestViewAtRulesAndSerialize(t *testing.T) {
	got, err := View("at-rules", "", "", "@import 'a.css' layer(x) supports(display:grid) screen; @layer a, b; @foo;", ViewOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var want any
	json.Unmarshal([]byte(`[
		{"name":"import","kind":"import","url":"a.css","has_layer":true,"layer_name":"x","supports":"display:grid","media":"screen"},
		{"name":"layer","kind":"layer","statement":true,"names":["a","b"]},
		{"name":"foo","kind":"unknown"}]`), &want)
	if g := asJSON(t, got); !reflect.DeepEqual(g, want) {
		t.Errorf("at-rules:\n got %v\nwant %v", g, want)
	}
	if s, _ := View("serialize", "", "identifier", "1a", ViewOptions{}); s != `\31 a` {
		t.Errorf("serialize identifier: %v", s)
	}
}

func TestViewLimits(t *testing.T) {
	if _, err := View("roundtrip", "", "", "a{}", ViewOptions{MaxInputLength: 2}); !errors.Is(err, ErrLimit) {
		t.Errorf("input length: %v", err)
	}
	if _, err := View("roundtrip", "", "", "a{}", ViewOptions{MaxTokens: 2}); !errors.Is(err, ErrLimit) {
		t.Errorf("tokens: %v", err)
	}
	got, err := View("roundtrip", "", "", "((((a))))", ViewOptions{MaxNestingDepth: 2})
	if err != nil || !got.(map[string]any)["nesting_limit_reached"].(bool) {
		t.Errorf("nesting: %v %v", got, err)
	}
}

func TestMediaAndSupports(t *testing.T) {
	w := 500.0
	ser, m, err := Media("(max-width: 500px)", &MediaEnv{Width: &w})
	if err != nil || ser != "(max-width: 500px)" || m == nil || !*m {
		t.Errorf("media: %q %v %v", ser, m, err)
	}
	if ok, _ := Supports("(display: grid) and (unknown-prop: x)"); ok {
		t.Errorf("an unknown property must not be supported")
	}
	if ok, _ := Supports("selector(a > b)"); !ok {
		t.Errorf("selector() must be supported")
	}
}

func TestValueKinds(t *testing.T) {
	out, err := Value(ValueArgs{Kind: "color", ConvertTo: "oklab"}, "color(srgb 1 0 0)")
	if err != nil {
		t.Fatal(err)
	}
	if out["valid"] != true || out["space"] != "srgb" {
		t.Errorf("color: %v", out)
	}
	out, _ = Value(ValueArgs{Kind: "property", Name: "margin"}, "")
	if out["shorthand"] != true {
		t.Errorf("property: %v", out)
	}
	if _, err := Value(ValueArgs{Kind: "nonsense"}, ""); err == nil {
		t.Errorf("unknown kind must be an error")
	}
}
