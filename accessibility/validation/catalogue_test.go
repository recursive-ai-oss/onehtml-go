package validation_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml/accessibility/validation"
)

// Every rule that names an axe rule carries axe's published impact,
// criteria and tags, and every id in the axe table the library implements
// names ACT rules on the W3C list.
func TestAxeLabelsFollowTheTable(t *testing.T) {
	for _, info := range validation.BuiltinRules() {
		for _, s := range info.Sources {
			if s.Kind != validation.SourceAxe {
				continue
			}
			a, ok := validation.LookupAxeRule(s.ID)
			if !ok {
				t.Errorf("%s: no axe rule %s in the table", info.ID, s.ID)
				continue
			}
			if info.Impact != a.Impact {
				t.Errorf("%s: impact %v, axe %v", info.ID, info.Impact, a.Impact)
			}
			if strings.Join(info.Criteria, " ") != strings.Join(a.Criteria(), " ") {
				t.Errorf("%s: criteria %v, axe %v", info.ID, info.Criteria, a.Criteria())
			}
			for _, tag := range a.Tags {
				if !info.HasTag(tag) {
					t.Errorf("%s: lacks axe tag %s", info.ID, tag)
				}
			}
		}
		for _, s := range info.Sources {
			if s.Kind == validation.SourceACT {
				if _, ok := validation.LookupACTRule(s.ID); !ok {
					t.Errorf("%s: ACT rule %s is not on the W3C list", info.ID, s.ID)
				}
			}
		}
	}
}

func TestCriteriaAndProfiles(t *testing.T) {
	if n := len(validation.Criteria()); n != 87 {
		t.Errorf("%d criteria, want 87", n)
	}
	c, ok := validation.LookupCriterion("1.4.3")
	if !ok || c.ID != "contrast-minimum" || c.Guideline() != "1.4" || c.Name != "Contrast (Minimum)" {
		t.Errorf("1.4.3: %+v", c)
	}
	for name, want := range map[string]int{"wcag-2.0-aa": 38, "wcag-2.1-aa": 50, "wcag-2.2-aa": 55, "all": 87} {
		p, ok := validation.LookupProfile(name)
		if !ok || p.Name != name {
			t.Fatalf("profile %s: %v", name, ok)
		}
		if got := len(p.Criteria()); got != want {
			t.Errorf("%s has %d criteria, want %d", name, got, want)
		}
	}
	if _, ok := validation.LookupProfile("wcag-3.0-aa"); ok {
		t.Error("unknown profile found")
	}
	if c, _ := validation.LookupCriterion("1.2.4"); c.Automation() != validation.AutomationNone {
		t.Error("1.2.4 (live captions) has no rule")
	}
	if c, _ := validation.LookupCriterion("1.1.1"); c.Automation() != validation.AutomationPartial {
		t.Error("1.1.1 has rules")
	}
}

func TestACTAndAxeTables(t *testing.T) {
	r, ok := validation.LookupACTRule("5f99a7")
	if !ok || r.Name == "" || len(r.Criteria) == 0 || r.Status != validation.ACTApproved {
		t.Errorf("5f99a7: %+v", r)
	}
	if n := len(validation.ACTRules()); n < 90 {
		t.Errorf("%d ACT rules", n)
	}
	a, ok := validation.LookupAxeRule("meta-viewport")
	if !ok || a.Impact != validation.Moderate || strings.Join(a.Criteria(), ",") != "1.4.4" || a.BestPractice() {
		t.Errorf("meta-viewport: %+v", a)
	}
	if len(validation.AxeRules()) != 105 || validation.AxeVersion != "4.14.0" {
		t.Errorf("axe table: %d rules, version %s", len(validation.AxeRules()), validation.AxeVersion)
	}
}

func TestParseACTTestCases(t *testing.T) {
	got, err := validation.ParseACTTestCases([]byte(`{"testcases":[{"testcaseId":"t1","testcaseTitle":"Passed 1","ruleId":"5f99a7","expected":"passed","relativePath":"a.html","url":"https://x/a.html"}]}`))
	if err != nil || len(got) != 1 || got[0].RuleID != "5f99a7" || got[0].Expected != "passed" {
		t.Errorf("got %+v, %v", got, err)
	}
	for _, bad := range []string{``, `[`, `{}`, `{"testcases":3}`} {
		if _, err := validation.ParseACTTestCases([]byte(bad)); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

func FuzzParseACTTestCases(f *testing.F) {
	f.Add([]byte(`{"testcases":[{"testcaseId":"t1"}]}`))
	f.Add([]byte(`{"testcases":null}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = validation.ParseACTTestCases(data)
	})
}
