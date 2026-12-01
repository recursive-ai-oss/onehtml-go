package selector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type selectCase struct {
	ID       string `json:"id"`
	Variants []struct {
		Query    string  `json:"query"`
		Selector *string `json:"selector"`
	} `json:"variants"`
	Expect struct {
		Error         string   `json:"error"`
		Serialization []string `json:"serialization"`
	} `json:"expect"`
}

// TestKitSelectors runs every selector in the kit's select cases through the
// parser: the ones the kit expects to be invalid must fail, the parse-kind ones
// must serialize as expected, and every other selector (the ones the matching
// cases query) must at least parse. The kit lives outside this repository;
// point ONEHTML_KIT at a checkout.
func TestKitSelectors(t *testing.T) {
	dir := os.Getenv("ONEHTML_KIT")
	if dir == "" {
		t.Skip("ONEHTML_KIT is not set")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "suites", "select", "*", "cases-*.json"))
	if len(files) == 0 {
		t.Fatal("no select case files found")
	}
	var parseCases, parseFail, otherCases, otherFail int
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var file struct {
			Prefix string       `json:"prefix"`
			Cases  []selectCase `json:"cases"`
		}
		if err := json.Unmarshal(data, &file); err != nil {
			t.Fatal(err)
		}
		for _, c := range file.Cases {
			for _, v := range c.Variants {
				if v.Selector == nil {
					continue
				}
				sel := *v.Selector
				l, err := Parse(sel, nil)
				id := file.Prefix + "/" + c.ID
				isParse := v.Query == "parse"
				if isParse {
					parseCases++
				} else {
					otherCases++
				}
				fail := func(format string, args ...any) {
					if isParse {
						parseFail++
					} else {
						otherFail++
					}
					t.Errorf("%s: selector %q: "+format, append([]any{id, sel}, args...)...)
				}
				switch {
				case c.Expect.Error != "":
					if err == nil {
						fail("parsed as %q, want a syntax error", l.String())
					}
				case err != nil:
					fail("%v", err)
				case isParse && len(c.Expect.Serialization) > 0:
					if got := l.String(); !slices.Contains(c.Expect.Serialization, got) {
						fail("serialized %q, want one of %q", got, c.Expect.Serialization)
					}
				}
			}
		}
	}
	t.Logf("parse-kind variants %d (%d failed); other variants %d (%d failed)", parseCases, parseFail, otherCases, otherFail)
}
