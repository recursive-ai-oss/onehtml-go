package onehtml

import "testing"

var generatedKinds = []string{"before", "after", "marker", "placeholder", "first-line", "first-letter", "backdrop", "file-selector-button", "selection", "slider-thumb", "column", "checkmark", "picker-icon", "nonsense"}

const pseudoKindsPage = `<style>li::before{content:"x"} input::placeholder{color:red} li::first-line{color:blue}</style>
<ul><li>a<li>b</ul><input placeholder=p>`

// A kind no rule names answers without matching or locking, and every answer
// equals the one the full matching gives.
func TestPseudoKindShortcutKeepsResults(t *testing.T) {
	d, s := parseStyled(t, pseudoKindsPage)
	_, ref := parseStyled(t, pseudoKindsPage)
	ref.eng.pseudoNames = nil
	var els []Node
	for x := range d.Root().Descendants() {
		if x.Kind() == ElementNode {
			els = append(els, x)
		}
	}
	for _, e := range els {
		for _, k := range generatedKinds {
			a, b := s.PseudoStyle(e, k), refStyle(ref, d, e, k)
			if (a == nil) != (b == nil) {
				t.Fatalf("%s ::%s: nil mismatch", e.Name(), k)
			}
			if a != nil && (a.Get("color") != b.Get("color") || a.Get("content") != b.Get("content")) {
				t.Fatalf("%s ::%s: styles differ", e.Name(), k)
			}
		}
	}
	if _, ok := s.eng.pseudoNames["before"]; !ok {
		t.Error("::before rule not recorded")
	}
	for _, k := range []string{"first-letter", "picker-icon", "nonsense"} {
		if !s.eng.noRuleStyles(k) {
			t.Errorf("::%s should be decided from the rule set", k)
		}
	}
	if s.eng.noRuleStyles("before") {
		t.Error("::before has a rule")
	}
	allocs := testing.AllocsPerRun(20, func() {
		for _, e := range els {
			s.PseudoStyle(e, "first-letter")
		}
	})
	if allocs != 0 {
		t.Errorf("%v allocations per sweep, want 0", allocs)
	}
}

// BenchmarkPseudoStyleGeneratedKinds compares lookups decided from the rule set
// with the full matching they replace (the names set cleared).
func BenchmarkPseudoStyleGeneratedKinds(b *testing.B) {
	for _, mode := range []string{"decided", "matching"} {
		b.Run(mode, func(b *testing.B) {
			s, els := benchPseudoDoc(b, false)
			if mode == "matching" {
				s.eng.pseudoNames = nil
			}
			kinds := []string{"first-letter", "picker-icon", "details-content", "grammar-error"}
			b.ReportAllocs()
			for b.Loop() {
				for _, e := range els {
					for _, k := range kinds {
						s.PseudoStyle(e, k)
					}
				}
			}
		})
	}
}
