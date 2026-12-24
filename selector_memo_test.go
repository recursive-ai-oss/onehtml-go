package onehtml_test

import (
	"fmt"
	"maps"
	"math/rand"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

func randomTree(r *rand.Rand, b *strings.Builder, depth int, budget *int) {
	for *budget > 0 {
		*budget--
		tag := []string{"div", "p", "i"}[r.Intn(3)]
		if tag == "p" {
			tag = "section"
		}
		fmt.Fprintf(b, "<%s class=c%d>", tag, r.Intn(4))
		if depth < 40 && r.Intn(5) < 3 {
			randomTree(r, b, depth+1, budget)
		}
		fmt.Fprintf(b, "</%s>", tag)
		if depth > 0 && r.Intn(6) == 0 {
			return
		}
	}
}

func randomSelector(r *rand.Rand, nested bool) string {
	compound := func() string {
		s := []string{"div", "i", "section", ".c0", ".c1", ".c2", "div.c3", "*"}[r.Intn(8)]
		if !nested && r.Intn(8) == 0 {
			s += []string{":is(", ":not(", ":has("}[r.Intn(3)] + randomSelector(r, true) + ")"
		}
		return s
	}
	s := compound()
	for range r.Intn(5) {
		s += []string{" ", " ", " > ", " + ", " ~ "}[r.Intn(5)] + compound()
	}
	return s
}

// Matching remembers what it found about the elements above and before one, and
// selectors with equal left parts share it. A query over a document and the
// styles of its elements must still say of each element what matching it alone
// says.
func TestRememberedMatchingEqualsMatchingAlone(t *testing.T) {
	seeds := 40
	if testing.Short() {
		seeds = 8
	}
	for seed := range seeds {
		r := rand.New(rand.NewSource(int64(seed)))
		var body strings.Builder
		budget := 400
		randomTree(r, &body, 0, &budget)
		var sels []string
		var css strings.Builder
		for i := range 60 {
			s := randomSelector(r, false)
			if i%3 == 1 { // share a left part with the one before
				s = sels[i-1] + []string{" ", " > ", " + ", " ~ "}[r.Intn(4)] + "i"
			} else if i%7 == 2 {
				s = sels[i-1]
			}
			sels = append(sels, s)
			fmt.Fprintf(&css, "%s{--r%d:y}", s, i)
		}
		doc, st := styled(t, "<style>"+css.String()+"</style>"+body.String(), onehtml.StyleContext{})
		queries := make([]map[onehtml.Node]bool, len(sels))
		for i, s := range sels {
			sel, err := onehtml.CompileSelector(s)
			if err != nil {
				t.Fatalf("%s: %v", s, err)
			}
			queries[i] = map[onehtml.Node]bool{}
			for n := range sel.All(doc.Root()) {
				queries[i][n] = true
			}
		}
		for n := range doc.Nodes() {
			if n.Kind() != onehtml.ElementNode {
				continue
			}
			cascaded := map[string]int{}
			for _, m := range st.MatchedRules(n) {
				if m.Origin == onehtml.OriginAuthor {
					cascaded[m.Selector]++
				}
			}
			want := map[string]int{}
			for i, s := range sels {
				alone, err := n.Matches(s)
				if err != nil {
					t.Fatal(err)
				}
				if queries[i][n] != alone {
					t.Fatalf("seed %d: %q: query says %v, alone %v", seed, s, queries[i][n], alone)
				}
				if alone {
					want[s]++
				}
			}
			if !maps.Equal(cascaded, want) {
				t.Fatalf("seed %d: cascade matched %v, alone %v", seed, cascaded, want)
			}
		}
	}
}
