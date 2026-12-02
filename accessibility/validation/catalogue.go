package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

//go:generate go run gen/main.go

// ACTStatus is where a W3C ACT rule stands in the W3C's list.
type ACTStatus uint8

const (
	// ACTApproved rules have passed the W3C's review.
	ACTApproved ACTStatus = iota
	// ACTProposed rules are published for review.
	ACTProposed
	// ACTDeprecated rules are kept for reference; the W3C advises against them.
	ACTDeprecated
)

// String returns "approved", "proposed" or "deprecated".
func (s ACTStatus) String() string {
	switch s {
	case ACTProposed:
		return "proposed"
	case ACTDeprecated:
		return "deprecated"
	}
	return "approved"
}

// ACTRule is one rule of the W3C's list of ACT rules, with what the list
// records about it. It is reference data: it says nothing about whether this
// library implements the rule (see [Info.Sources]).
type ACTRule struct {
	// ID is the six-character rule identifier ("5f99a7") and Name the title.
	ID, Name string
	Status   ACTStatus
	// Composite rules combine the results of other rules, named in InputRules.
	Composite bool
	// Criteria are the WCAG success criteria the rule maps to, by number, in
	// number order; Techniques are the WCAG techniques it maps to ("G18");
	// OtherRequirements are mappings to anything else ("wai-aria-1.2:...").
	Criteria, Techniques, OtherRequirements []string
	// InputAspects are the aspects of a test subject the rule reads: "DOM
	// Tree", "CSS Styling", "Accessibility Tree", "Language", "Audio output",
	// "Visual output" or "Source code".
	InputAspects []string
	// InputRules are the ids of the rules a composite rule combines.
	InputRules []string
}

// ACTRules returns the W3C's list of ACT rules, in id order. The data is
// generated from the W3C's published mapping of ACT rules to WCAG. Do not
// modify the result.
func ACTRules() []ACTRule { return actRules }

// LookupACTRule finds an ACT rule by id.
func LookupACTRule(id string) (ACTRule, bool) {
	for _, r := range actRules {
		if r.ID == id {
			return r, true
		}
	}
	return ACTRule{}, false
}

// AxeRule is one row of the axe-core rule table the library follows
// ([AxeVersion]): the facts the rule table publishes, not the rule's code.
type AxeRule struct {
	// ID is axe's rule id and Group the family it is listed under
	// ("wcag20", "wcag21", "wcag22", "best-practice", "experimental").
	ID, Group string
	// Impact is the severity axe gives a failure.
	Impact Impact
	// Tags are axe's labels for the rule, as it publishes them.
	Tags []string
	// IssueTypes say what the rule reports: "failure", "needs review".
	IssueTypes []string
	// ACTRules are the ids of the ACT rules the rule implements.
	ACTRules []string
}

// BestPractice reports whether the rule checks no success criterion.
func (r AxeRule) BestPractice() bool {
	for _, t := range r.Tags {
		if t == "best-practice" {
			return true
		}
	}
	return false
}

// Criteria returns the success criteria numbers the rule's "wcagNNN" tags
// name, in number order.
func (r AxeRule) Criteria() []string {
	var out []string
	for _, t := range r.Tags {
		if len(t) >= 7 && strings.HasPrefix(t, "wcag") && allDigits(t[4:]) {
			d := t[4:]
			out = append(out, d[:1]+"."+d[1:2]+"."+d[2:])
		}
	}
	sortNumbers(out)
	return out
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return s != ""
}

func sortNumbers(s []string) {
	less := func(a, b string) bool {
		for a != "" && b != "" {
			var x, y string
			x, a, _ = strings.Cut(a, ".")
			y, b, _ = strings.Cut(b, ".")
			if len(x) != len(y) {
				return len(x) < len(y)
			}
			if x != y {
				return x < y
			}
		}
		return a == "" && b != ""
	}
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && less(s[j], s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// AxeRules returns the axe-core rule table, in axe's order. Do not modify
// the result.
func AxeRules() []AxeRule { return axeRules }

// LookupAxeRule finds an axe rule by id.
func LookupAxeRule(id string) (AxeRule, bool) {
	for _, r := range axeRules {
		if r.ID == id {
			return r, true
		}
	}
	return AxeRule{}, false
}

// ACTTestCase is one entry of the ACT test case index ("testcases.json").
type ACTTestCase struct {
	// ID is the test case's identifier, Title its title and RuleID the ACT
	// rule it belongs to.
	ID, Title, RuleID string
	// Expected is "passed", "failed" or "inapplicable".
	Expected string
	// RelativePath and URL locate the test case's page.
	RelativePath, URL string
}

// ErrACTIndex is wrapped by the errors [ParseACTTestCases] returns.
var ErrACTIndex = errors.New("validation: malformed ACT test case index")

// ParseACTTestCases reads the index the ACT rules project publishes as
// testcases.json, in the order the file lists the cases. The index is data
// the caller supplies; the library never fetches it. Malformed JSON, or JSON
// that is not an index, returns an error matching [ErrACTIndex].
func ParseACTTestCases(data []byte) ([]ACTTestCase, error) {
	var idx struct {
		Testcases *[]struct {
			ID           string `json:"testcaseId"`
			Title        string `json:"testcaseTitle"`
			RuleID       string `json:"ruleId"`
			Expected     string `json:"expected"`
			RelativePath string `json:"relativePath"`
			URL          string `json:"url"`
		} `json:"testcases"`
	}
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrACTIndex, err)
	}
	if idx.Testcases == nil {
		return nil, fmt.Errorf("%w: no testcases member", ErrACTIndex)
	}
	out := make([]ACTTestCase, len(*idx.Testcases))
	for i, t := range *idx.Testcases {
		out[i] = ACTTestCase{t.ID, t.Title, t.RuleID, t.Expected, t.RelativePath, t.URL}
	}
	return out, nil
}

// Automation says how far rules can check a success criterion.
type Automation uint8

const (
	// AutomationNone means no rule of this library checks the criterion: it
	// needs a person (live captions, sensory characteristics).
	AutomationNone Automation = iota
	// AutomationPartial means some rule checks a failure condition of the
	// criterion; a pass does not show that the whole criterion is met.
	AutomationPartial
)

// String returns "none" or "partial".
func (a Automation) String() string {
	if a == AutomationPartial {
		return "partial"
	}
	return "none"
}

// Automation reports whether any built-in rule checks the criterion. No rule
// ever decides a criterion in full: WCAG's criteria are about the whole page
// and its use, and a rule sees markup, styles and, with facts, layout.
func (c Criterion) Automation() Automation {
	for _, r := range registry {
		for _, n := range r.Info().Criteria {
			if n == c.Number {
				return AutomationPartial
			}
		}
	}
	return AutomationNone
}
