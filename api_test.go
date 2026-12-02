package onehtml_test

import (
	"errors"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// The errors of selector compilation are this package's own types, match the
// package's sentinels, and a limit matches ErrLimit as well.
func TestSelectorErrorTypes(t *testing.T) {
	_, err := onehtml.CompileSelector("a[")
	var se *onehtml.SelectorSyntaxError
	if !errors.As(err, &se) || !errors.Is(err, onehtml.ErrSelectorSyntax) || errors.Is(err, onehtml.ErrLimit) {
		t.Fatalf("syntax error = %T %v", err, err)
	}
	if !strings.HasPrefix(err.Error(), "onehtml: selector: ") || se.Pos != 2 {
		t.Errorf("message %q, pos %d", err, se.Pos)
	}
	_, err = onehtml.CompileSelector(strings.Repeat("a,", 5000))
	var le *onehtml.SelectorLimitError
	if !errors.As(err, &le) || !errors.Is(err, onehtml.ErrSelectorLimit) || !errors.Is(err, onehtml.ErrLimit) {
		t.Fatalf("limit error = %T %v", err, err)
	}
	if le.Limit != onehtml.LimitSelectorList || le.Max != 4096 {
		t.Errorf("limit %q max %d", le.Limit, le.Max)
	}
	_, err = onehtml.CompileSelector("a", onehtml.WithSelectorLimits(onehtml.SelectorLimits{MaxInput: 1}))
	if err != nil {
		t.Errorf("one byte fits: %v", err)
	}
	_, err = onehtml.CompileSelector("ab", onehtml.WithSelectorLimits(onehtml.SelectorLimits{MaxInput: 1}))
	if !errors.As(err, &le) || le.Limit != onehtml.LimitInputSize {
		t.Errorf("input size limit = %v", err)
	}
}

func TestParseLimitNames(t *testing.T) {
	_, err := onehtml.ParseBytes([]byte("<p><p><p>"), onehtml.WithLimits(onehtml.Limits{MaxDepth: 2}))
	var le *onehtml.LimitError
	if !errors.As(err, &le) || le.Limit != onehtml.LimitDepth {
		t.Errorf("depth limit = %#v", err)
	}
}

// An edit file's syntax error says where it is, and a limit is both a format
// error and a limit error.
func TestEditFileErrors(t *testing.T) {
	_, err := onehtml.ReadEditFile([]byte(`{"format":}`))
	var fe *onehtml.FormatError
	if !errors.As(err, &fe) || !errors.Is(err, onehtml.ErrEditFormat) || errors.Is(err, onehtml.ErrLimit) {
		t.Fatalf("syntax error = %T %v", err, err)
	}
	if fe.Offset < 0 || fe.Offset > 11 {
		t.Errorf("offset %d", fe.Offset)
	}
	_, err = onehtml.ReadEditFile([]byte(`{"format":"onehtml-edits","version":1,"edits":[{},{}]}`), onehtml.WithEditLimits(onehtml.EditLimits{MaxEdits: 1}))
	if !errors.As(err, &fe) || !errors.Is(err, onehtml.ErrLimit) || !errors.Is(err, onehtml.ErrEditFormat) {
		t.Fatalf("limit error = %T %v", err, err)
	}
	if fe.Offset < 40 {
		t.Errorf("a limit found while scanning has an offset: %d", fe.Offset)
	}
	_, err = onehtml.ReadEditFile([]byte("\xef\xbb\xbf{"))
	if !errors.As(err, &fe) || fe.Offset < 3 {
		t.Errorf("an offset counts the byte order mark: %v", err)
	}
}

// The style context is an option like every other.
func TestStyleContextOption(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>@media (min-width: 2000px) { p { color: red } }</style><p>x</p>`))
	p := doc.Body().FirstChild()
	if got := doc.Style().ComputedStyle(p).Get("color"); got == "rgb(255, 0, 0)" {
		t.Errorf("the default viewport is 1280 wide: %s", got)
	}
	wide := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{ViewportWidth: 2400}))
	if got := wide.ComputedStyle(p).Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("wide = %s", got)
	}
	if got := doc.Style(nil).ComputedStyle(p).Get("display"); got != "block" {
		t.Errorf("a nil option is ignored: display %q", got)
	}
}

// Stylesheet edits are for Rewrite; Apply refuses them without changing anything.
func TestApplyRefusesRuleEdits(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>p{color:red}</style><p>x</p>`))
	sheet := doc.Stylesheets()[0]
	for r := range sheet.Rules() {
		nd, _, err := doc.Apply(onehtml.SetDeclaration(r, "color", "blue", false))
		var ee *onehtml.EditError
		if nd != nil || !errors.As(err, &ee) || !errors.Is(err, onehtml.ErrEdit) {
			t.Errorf("Apply of a rule edit = %v, %v", nd, err)
		}
		break
	}
}
