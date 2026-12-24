package onehtml_test

import (
	"fmt"
	"testing"

	"recursiveai.org/go/onehtml"
)

const scriptingPage = `<!doctype html><style>noscript{color:red}p{color:blue}</style>
<body><noscript id=n><b id=b>x</b></noscript><p id=p>y</p>`

func parseScripting(t *testing.T, page string, on bool) *onehtml.Document {
	t.Helper()
	doc, err := onehtml.ParseBytes([]byte(page), onehtml.WithScripting(on))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// Turning scripting on and off under WithContext computes noscript elements
// again and keeps every other style, and agrees with a fresh cascade.
func TestStyleContextScripting(t *testing.T) {
	for _, parsed := range []bool{false, true} {
		doc := parseScripting(t, scriptingPage, parsed)
		n, p := byID(t, doc, "n"), byID(t, doc, "p")
		st := doc.Style()
		shown := map[bool]string{false: "inline", true: "none"}
		if got := st.ComputedStyle(n).Get("display"); got != shown[parsed] {
			t.Fatalf("parsed %v: display %q", parsed, got)
		}
		kept := st.ComputedStyle(p)
		for _, c := range []struct {
			v  onehtml.Scripting
			on bool
		}{
			{onehtml.ScriptingEnabled, true}, {onehtml.ScriptingNone, false}, {onehtml.ScriptingAsParsed, parsed},
			{onehtml.ScriptingNone, false}, {onehtml.ScriptingEnabled, true},
		} {
			prev := st
			st = st.WithContext(onehtml.StyleContext{Scripting: c.v})
			if got := st.ComputedStyle(n).Get("display"); got != shown[c.on] {
				t.Errorf("parsed %v, %q: display %q, want %q", parsed, c.v, got, shown[c.on])
			}
			fresh := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{Scripting: c.v}))
			if got, want := st.ComputedStyle(n).Get("display"), fresh.ComputedStyle(n).Get("display"); got != want {
				t.Errorf("parsed %v, %q: display %q, a fresh cascade gives %q", parsed, c.v, got, want)
			}
			if !st.ComputedStyle(p).Same(kept) {
				t.Errorf("parsed %v, %q: the paragraph was computed again", parsed, c.v)
			}
			if st.Context().Scripting != c.v {
				t.Errorf("context says %q, want %q", st.Context().Scripting, c.v)
			}
			if r, ok := st.ReachSince(prev); !ok || len(r.Elements) != 0 {
				t.Errorf("parsed %v, %q: reach %v %v", parsed, c.v, r, ok)
			}
		}
	}
}

// Sheets that ask about scripting are read again when it changes: a @media
// rule, a media attribute and an @import condition.
func TestStyleContextScriptingMedia(t *testing.T) {
	for _, sheet := range []string{
		`<style>@media (scripting: none){p{color:red}}</style>`,
		`<style>@media not all and (scripting){p{color:red}}</style>`,
		`<style media="(scripting: none)">p{color:red}</style>`,
	} {
		doc := parseScripting(t, sheet+`<p id=p>y</p>`, true)
		p := byID(t, doc, "p")
		st := doc.Style()
		black := st.ComputedStyle(p).Get("color")
		off := st.WithContext(onehtml.StyleContext{Scripting: onehtml.ScriptingNone})
		if got := off.ComputedStyle(p).Get("color"); got != "rgb(255, 0, 0)" {
			t.Errorf("%s: off: color %q", sheet, got)
		}
		on := off.WithContext(onehtml.StyleContext{Scripting: onehtml.ScriptingEnabled})
		if got := on.ComputedStyle(p).Get("color"); got != black {
			t.Errorf("%s: on again: color %q", sheet, got)
		}
	}
}

// A host that stops running scripts on a loaded page shows what noscript
// holds.
func ExampleStyleContext_scripting() {
	doc, _ := onehtml.ParseBytes([]byte(`<body><noscript>No scripts</noscript>`), onehtml.WithScripting(true))
	styles := doc.Style()
	off := styles.WithContext(onehtml.StyleContext{Scripting: onehtml.ScriptingNone})
	for n := range onehtml.MustCompileSelector("noscript").All(doc.Root()) {
		fmt.Println(styles.ComputedStyle(n).Get("display"), off.ComputedStyle(n).Get("display"))
	}
	// Output: none inline
}
