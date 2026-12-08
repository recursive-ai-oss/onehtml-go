package style

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

// The conformance suite's cascade cases that name one element with inline declarations (and,
// optionally, a parent with its own) can be checked without a document.
// ONEHTML_CASCADE_SIMPLE names a JSON file of them (the shape of suiteCase), and
// the test skips without it.
//
// Two kinds of case are known not to pass: view-transition-name uses ident(),
// a CSS Values 5 function not implemented here, and width asks for a used value
// that needs layout. Any other failure fails the test.
type suiteCase struct {
	ID     string            `json:"id"`
	Parent string            `json:"parent"`
	Decl   string            `json:"decl"`
	Expect map[string]string `json:"expect"`
}

func TestSuiteCascadeValues(t *testing.T) {
	path := os.Getenv("ONEHTML_CASCADE_SIMPLE")
	if path == "" {
		t.Skip("ONEHTML_CASCADE_SIMPLE not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []suiteCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	pass, fail := 0, 0
	byProp := map[string][2]int{}
	var failures []string
	for _, c := range cases {
		root := Compute(nil, nil, nil)
		container := Compute(nil, root, ParseInline(c.Parent))
		target := Compute(nil, container, ParseInline(c.Decl))
		ok := true
		var msgs []string
		for prop, want := range c.Expect {
			if got := target.Get(prop); got != want {
				ok = false
				msgs = append(msgs, prop+": got "+got+" want "+want)
			}
		}
		first := ""
		for p := range c.Expect {
			if first == "" || p < first {
				first = p
			}
		}
		n := byProp[first]
		if !ok && first != "view-transition-name" && first != "width" {
			t.Errorf("%s | %s | %s", c.ID, c.Decl, strings.Join(msgs, "; "))
		}
		if ok {
			pass++
			n[0]++
		} else {
			fail++
			n[1]++
			failures = append(failures, c.ID+" | "+c.Decl+" | "+strings.Join(msgs, "; "))
		}
		byProp[first] = n
	}
	t.Logf("suite cascade single-element cases: %d pass, %d fail", pass, fail)
	var names []string
	for p := range byProp {
		names = append(names, p)
	}
	sort.Strings(names)
	for _, p := range names {
		t.Logf("  %-24s pass %3d fail %3d", p, byProp[p][0], byProp[p][1])
	}
	if out := os.Getenv("ONEHTML_CASCADE_FAILURES"); out != "" {
		os.WriteFile(out, []byte(strings.Join(failures, "\n")+"\n"), 0o644)
	}
}
