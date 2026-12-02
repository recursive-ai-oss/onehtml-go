package css_test

import (
	"errors"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/css"
)

func TestLimits(t *testing.T) {
	big := strings.Repeat("a{}", 100)
	_, err := css.ParseStylesheet(big, css.WithMaxInput(10))
	var le *css.LimitError
	if !errors.Is(err, css.ErrLimit) || !errors.As(err, &le) || le.Limit != css.LimitInputSize {
		t.Fatalf("input limit: %v", err)
	}
	if _, err = css.ParseStylesheet(big, css.WithMaxTokens(10)); !errors.Is(err, css.ErrLimit) {
		t.Fatalf("token limit: %v", err)
	}
	if _, err = css.ParseMediaQueries(big, css.WithMaxInput(3)); !errors.Is(err, css.ErrLimit) {
		t.Fatalf("media limit: %v", err)
	}
}

func TestNestingDegrades(t *testing.T) {
	src := strings.Repeat("(", 100000)
	tree, err := css.ParseValues(src, css.WithMaxNesting(8))
	if err != nil || !tree.NestingLimitReached() || tree.Source() != src {
		t.Fatalf("err=%v reached=%v", err, tree.NestingLimitReached())
	}
	// Walking the values must not recurse on depth either.
	n := 0
	for v := range tree.Values().All() {
		n += v.Children().Len()
		_ = v.String()
	}
}

func TestSingleItemErrors(t *testing.T) {
	for _, c := range []struct {
		src string
		err error
	}{{"  /* x */ ", css.ErrEmpty}, {"a b", css.ErrInvalid}, {"a{} b{}", css.ErrExtraInput}, {"a{}", nil}} {
		_, err := css.ParseRule(c.src)
		if err != c.err {
			t.Errorf("ParseRule(%q) = %v, want %v", c.src, err, c.err)
		}
	}
	if _, err := css.ParseValue(""); err != css.ErrEmpty {
		t.Error(err)
	}
	if _, err := css.ParseValue("a b"); err != css.ErrExtraInput {
		t.Error(err)
	}
}

func TestZeroValues(t *testing.T) {
	var tr *css.Tree
	var n css.Node
	var v css.ComponentValue
	var l css.ComponentValues
	if tr.Source() != "" || tr.NumTokens() != 0 || n.Kind() != css.NodeInvalid || n.Name() != "" ||
		n.Raw() != "" || n.HasBlock() || v.String() != "" || !l.IsEmpty() || l.Len() != 0 || len(l.Split()) != 0 {
		t.Fatal("zero values should be empty")
	}
	for range tr.Tokens() {
		t.Fatal("tokens")
	}
	for range tr.Nodes() {
		t.Fatal("nodes")
	}
	for range n.Children() {
		t.Fatal("children")
	}
	var q css.MediaQuery
	if q.Matches(css.Environment{}) {
		t.Error("zero query matches")
	}
	var ml css.MediaQueryList
	if !ml.Matches(css.Environment{}) || ml.String() != "" {
		t.Error("zero list")
	}
	var sc css.SupportsCondition
	if sc.Valid() || sc.Evaluate() {
		t.Error("zero condition")
	}
}

func TestInvalidQueryIsNotAll(t *testing.T) {
	l, _ := css.ParseMediaQueries("screen and, print")
	if l.String() != "not all, print" {
		t.Fatalf("got %q", l.String())
	}
	l, _ = css.ParseMediaQueries("not screen, ,only print")
	got := l.Queries()
	if len(got) != 3 || !got[0].Negated() || got[0].Type() != "screen" || got[1].Valid() || !got[2].Only() {
		t.Fatalf("queries %+v", got)
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"a{b:c}", "@media (a){x{y:z}}", "/*", "url(", "((((", "\\", "a{b:c!important}", "@import url(x) layer(a) supports(a:b) screen;"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		tree, err := css.ParseStylesheet(s, css.WithMaxNesting(16))
		if err != nil {
			t.Fatal(err)
		}
		if tree.Source() != s {
			t.Fatal("source changed")
		}
		var walk func(css.Node)
		walk = func(n css.Node) {
			_ = n.Name()
			_ = n.PreludeText()
			_ = n.ValueText()
			_ = n.BlockSpan()
			_, _ = n.Import()
			_, _ = n.Layer()
			_, _ = n.Namespace()
			_, _ = n.Container()
			_, _ = n.Charset()
			if r := n.Span(); r.Start < 0 || r.End > len(s) || r.Start > r.End {
				t.Fatalf("range %v", r)
			}
			for c := range n.Children() {
				walk(c)
			}
		}
		for n := range tree.Nodes() {
			walk(n)
		}
		bad := false // a bad string or url cannot be written back as itself
		for tok := range tree.Tokens() {
			bad = bad || tok.Kind == css.TokenBadString || tok.Kind == css.TokenBadURL
		}
		for range tree.Comments() {
		}
		ser := tree.Values().String()
		again, _ := css.ParseValues(ser)
		if !bad && !tree.NestingLimitReached() && again.Values().String() != ser {
			t.Fatalf("serialization not stable: %q -> %q", ser, again.Values().String())
		}
		m, _ := css.ParseMediaQueries(s)
		_ = m.String()
		m.Matches(css.Environment{})
		c, _ := css.ParseSupports(s)
		c.Evaluate()
		_, _ = css.ParseDeclaration(s)
		_, _ = css.ParseRule(s)
		_, _ = css.ParseAnPlusB(s)
	})
}

// Every limit error of the module matches the one sentinel.
func TestLimitSentinelShared(t *testing.T) {
	if css.ErrLimit != onehtml.ErrLimit {
		t.Fatal("css.ErrLimit is not onehtml.ErrLimit")
	}
	_, err := css.ParseColor(strings.Repeat("1", 17<<20))
	var le *css.LimitError
	if !errors.Is(err, onehtml.ErrLimit) || !errors.As(err, &le) || le.Limit != css.LimitInputSize {
		t.Fatalf("color: %v", err)
	}
}

// A negative limit lifts it; the default nesting still holds without one.
func TestNegativeLimitsLift(t *testing.T) {
	src := strings.Repeat("(", 1000)
	tree, err := css.ParseValues(src)
	if err != nil || !tree.NestingLimitReached() {
		t.Fatalf("default: err=%v reached=%v", err, tree.NestingLimitReached())
	}
	tree, err = css.ParseValues(src, css.WithMaxNesting(-1))
	if err != nil || tree.NestingLimitReached() {
		t.Fatalf("lifted: err=%v reached=%v", err, tree.NestingLimitReached())
	}
	big := strings.Repeat("a{}", 100)
	if _, err = css.ParseStylesheet(big, css.WithMaxInput(-1), css.WithMaxTokens(-1)); err != nil {
		t.Fatalf("lifted input/tokens: %v", err)
	}
	if _, err = css.ParseColor("red", nil); err != nil {
		t.Fatalf("nil option: %v", err)
	}
}
