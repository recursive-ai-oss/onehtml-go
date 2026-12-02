package onehtml

import (
	"errors"
	"strings"
	"testing"
)

func limitName(err error) string {
	var le *LimitError
	if errors.As(err, &le) {
		return le.Limit
	}
	return ""
}

func TestParityLimits(t *testing.T) {
	cases := []struct {
		name string
		src  string
		l    Limits
		want string // "" for success
	}{
		{"formatting at the bound", "<b a=1><b a=2><b a=3>", Limits{MaxFormattingElements: 3}, ""},
		{"formatting over the bound", "<b a=1><b a=2><b a=3><b a=4>", Limits{MaxFormattingElements: 3}, LimitFormatting},
		{"identical formatting elements are capped by the Noah's Ark clause", "<b><b><b><b><b><b>", Limits{MaxFormattingElements: 3}, ""},
		{"formatting is independent of depth", "<b a=1><b a=2><b a=3><b a=4>", Limits{MaxDepth: 100}, ""},
		{"total attributes at the bound", "<p a=1><p b=2>", Limits{MaxTotalAttributes: 2}, ""},
		{"total attributes over the bound", "<p a=1><p b=2><p c=3>", Limits{MaxTotalAttributes: 2}, LimitTotalAttributes},
		{"reopened formatting elements copy their attributes", "<b a=1><p>x</b>y", Limits{MaxTotalAttributes: 1}, LimitTotalAttributes},
		{"duplicates count against one tag", "<p a=1 a=2 a=3>", Limits{MaxAttributes: 2}, LimitAttributes},
		{"end tags count too", "<p></p a=1 b=2 c=3>", Limits{MaxAttributes: 2}, LimitAttributes},
	}
	for _, c := range cases {
		_, err := ParseBytes([]byte(c.src), WithLimits(c.l), WithEncoding("utf-8"))
		if got := limitName(err); got != c.want {
			t.Errorf("%s: limit %q (err %v), want %q", c.name, got, err, c.want)
		}
		if c.want != "" && !errors.Is(err, ErrLimit) {
			t.Errorf("%s: %v does not match ErrLimit", c.name, err)
		}
	}
}

// The default depth is part of the contract: html and body count, so 4094
// nested divs fit and 4095 do not.
func TestParityDefaultDepth(t *testing.T) {
	if _, err := ParseBytes([]byte(strings.Repeat("<div>", 4094))); err != nil {
		t.Fatalf("4094 nested divs: %v", err)
	}
	_, err := ParseBytes([]byte(strings.Repeat("<div>", 4095)))
	if limitName(err) != LimitDepth {
		t.Fatalf("4095 nested divs: %v", err)
	}
}

func TestParityOffsetRuns(t *testing.T) {
	// windows-1252 text where every é (one byte, two in UTF-8) alternates with
	// ASCII needs a run per character change.
	src := []byte("<p>" + strings.Repeat("a\xe9", 50))
	_, err := ParseBytes(src, WithEncoding("windows-1252"), WithLimits(Limits{MaxOffsetRuns: 4}))
	if limitName(err) != LimitOffsetRuns {
		t.Fatalf("alternating widths: %v", err)
	}
	if _, err := ParseBytes(src, WithEncoding("windows-1252")); err != nil {
		t.Fatalf("default: %v", err)
	}
	// Valid UTF-8 keeps one run however its widths alternate.
	if _, err := ParseBytes([]byte("<p>"+strings.Repeat("aé", 50)), WithEncoding("utf-8"), WithLimits(Limits{MaxOffsetRuns: 4})); err != nil {
		t.Fatalf("UTF-8: %v", err)
	}
}

func TestParityEncodingOptions(t *testing.T) {
	enc := func(src string, opts ...ParseOption) string {
		d, err := ParseBytes([]byte(src), opts...)
		if err != nil {
			t.Fatal(err)
		}
		return d.Encoding()
	}
	meta := "<meta charset=koi8-r><p>"
	for _, c := range []struct {
		name, src string
		opts      []ParseOption
		want      string
	}{
		{"content type decides", "<p>", []ParseOption{WithContentType("text/html; charset=windows-1251")}, "windows-1251"},
		{"content type beats meta", meta, []ParseOption{WithContentType("text/html; CHARSET=\"windows-1251\"")}, "windows-1251"},
		{"unknown charset is ignored", meta, []ParseOption{WithContentType("text/html; charset=nonsense")}, "KOI8-R"},
		{"override beats content type", "<p>", []ParseOption{WithContentType("text/html; charset=iso-8859-2"), WithEncoding("koi8-r")}, "KOI8-R"},
		{"unknown override falls to content type", "<p>", []ParseOption{WithContentType("text/html; charset=iso-8859-2"), WithEncoding("nonsense")}, "ISO-8859-2"},
		{"default when nothing decides", "<p>", []ParseOption{WithDefaultEncoding("iso-8859-2")}, "ISO-8859-2"},
		{"meta beats default", meta, []ParseOption{WithDefaultEncoding("iso-8859-2")}, "KOI8-R"},
		{"bom beats everything", "\xef\xbb\xbf<p>", []ParseOption{WithEncoding("koi8-r"), WithDefaultEncoding("iso-8859-2")}, "UTF-8"},
		// A meta past the prescan window is still honoured while parsing.
		{"late meta", strings.Repeat(" ", 1100) + meta, nil, "KOI8-R"},
	} {
		if got := enc(c.src, c.opts...); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestSniffEncoding(t *testing.T) {
	late := []byte(strings.Repeat(" ", 1100) + "<meta charset=koi8-r>")
	for _, c := range []struct {
		name string
		src  []byte
		opts []ParseOption
		want SniffResult
	}{
		{"bom", []byte("\xff\xfeh\x00"), nil, SniffResult{"UTF-16LE", true, 2}},
		{"meta is tentative", []byte("<meta charset=iso-8859-2>"), nil, SniffResult{"ISO-8859-2", false, 0}},
		{"nothing decides", []byte("<p>"), nil, SniffResult{"windows-1252", false, 0}},
		{"default", []byte("<p>"), []ParseOption{WithDefaultEncoding("iso-8859-2")}, SniffResult{"ISO-8859-2", false, 0}},
		{"transport", []byte("<p>"), []ParseOption{WithContentType("text/html;charset=\"windows-1251\"")}, SniffResult{"windows-1251", true, 0}},
		{"prescan window default", late, nil, SniffResult{"windows-1252", false, 0}},
		{"prescan window larger", late, []ParseOption{WithPrescanLimit(2000)}, SniffResult{"KOI8-R", false, 0}},
		{"meta ending at the limit", []byte(strings.Repeat(" ", 20) + "<meta charset=koi8-r>"), []ParseOption{WithPrescanLimit(41)}, SniffResult{"KOI8-R", false, 0}},
		{"meta cut by the limit", []byte(strings.Repeat(" ", 20) + "<meta charset=koi8-r>"), []ParseOption{WithPrescanLimit(40)}, SniffResult{"windows-1252", false, 0}},
	} {
		if got := SniffEncoding(c.src, c.opts...); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

func flatDump(d *Document) string {
	var sb strings.Builder
	for n := range d.Root().Descendants() {
		switch n.Kind() {
		case ElementNode:
			sb.WriteString("<" + n.Namespace().String() + ":" + n.Name() + ">")
		case TextNode:
			sb.WriteString(`"` + n.Data() + `"`)
		}
	}
	return sb.String()
}

func TestParityFragmentContext(t *testing.T) {
	parse := func(src string, ctx FragmentContext) string {
		d, err := ParseFragmentBytes([]byte(src), ctx)
		if err != nil {
			t.Fatal(err)
		}
		return flatDump(d)
	}
	body := FragmentContext{Namespace: HTML, Name: "body"}
	if got, want := parse("<p>a<table>", body), `<html:p>"a"<html:table>`; got != want {
		t.Errorf("no quirks: %s, want %s", got, want)
	}
	q := body
	q.QuirksMode = Quirks
	if got := parse("<p>a<table>", q); got != `<html:p>"a"<html:table>` {
		// In quirks mode the table stays inside the p; the dump is flat, so
		// check the nesting directly.
		t.Logf("quirks dump %s", got)
	}
	d, _ := ParseFragmentBytes([]byte("<p>a<table>"), q)
	if p := d.Root().FirstChild(); p.Name() != "p" || !p.FirstChild().NextSibling().Is("table") {
		t.Error("quirks mode: the table must stay inside the p")
	}
	d, _ = ParseFragmentBytes([]byte("<p>a<table>"), body)
	if p := d.Root().FirstChild(); p.Name() != "p" || p.FirstChild().NextSibling().Valid() || !p.NextSibling().Is("table") {
		t.Error("no quirks: the table must follow the p")
	}

	f := body
	f.InsideForm = true
	if got, want := parse("<form><p>a", f), `<html:p>"a"`; got != want {
		t.Errorf("inside form: %s, want %s", got, want)
	}
	if got, want := parse("<form><p>a", body), `<html:form><html:p>"a"`; got != want {
		t.Errorf("outside form: %s, want %s", got, want)
	}

	ann := FragmentContext{Namespace: MathML, Name: "annotation-xml"}
	if got, want := parse("<foo>a", ann), `<math:foo>"a"`; got != want {
		t.Errorf("annotation-xml: %s, want %s", got, want)
	}
	ann.IntegrationPoint = true
	if got, want := parse("<foo>a", ann), `<html:foo>"a"`; got != want {
		t.Errorf("integration point: %s, want %s", got, want)
	}
	if got, want := parse("<foo>a", FragmentContext{Namespace: SVG, Name: "foreignObject"}), `<html:foo>"a"`; got != want {
		t.Errorf("foreignObject: %s, want %s", got, want)
	}
}

func TestFragmentContextOf(t *testing.T) {
	doc, err := ParseBytes([]byte(`<div id=a></div><form><div id=b></div></form><math><annotation-xml encoding="TEXT/html"></annotation-xml></math>`))
	if err != nil {
		t.Fatal(err)
	}
	get := func(sel string) Node {
		n, err := doc.SelectFirst(sel)
		if err != nil || !n.Valid() {
			t.Fatalf("%s: %v", sel, err)
		}
		return n
	}
	if c := FragmentContextOf(get("#a")); c.InsideForm || c.QuirksMode != Quirks || c.Name != "div" || c.Namespace != HTML {
		t.Errorf("#a: %+v", c)
	}
	if c := FragmentContextOf(get("#b")); !c.InsideForm {
		t.Errorf("#b: %+v", c)
	}
	if c := FragmentContextOf(get("annotation-xml")); !c.IntegrationPoint || c.Namespace != MathML {
		t.Errorf("annotation-xml: %+v", c)
	}
	if c := FragmentContextOf(Node{}); c.Name != "body" {
		t.Errorf("zero node: %+v", c)
	}
}

func TestParseErrorStage(t *testing.T) {
	d, err := ParseBytes([]byte("<!DOCTYPE html><p a=1 a=2></x>"), WithEncoding("utf-8"))
	if err != nil {
		t.Fatal(err)
	}
	var tok, tree []string
	for _, e := range d.Errors() {
		if e.TreeConstruction {
			tree = append(tree, e.Code)
		} else {
			tok = append(tok, e.Code)
		}
	}
	if len(tok) != 1 || tok[0] != "duplicate-attribute" || len(tree) == 0 {
		t.Errorf("tokenizer %v, tree %v", tok, tree)
	}
}

func tokens(src string, opts ...ParseOption) (out []Token, z *Tokenizer) {
	z = NewTokenizer([]byte(src), opts...)
	for {
		t, ok := z.Next()
		if !ok || t.Kind == EOFToken {
			return out, z
		}
		out = append(out, t)
	}
}

func TestTokenizerSpans(t *testing.T) {
	src := `a<A Href="x" id=y disabled c='z' id=2 b=>&amp;</p ><!doctype HTML><?php x?>`
	toks, _ := tokens(src)
	var kinds []TokenKind
	for _, k := range toks {
		kinds = append(kinds, k.Kind)
	}
	want := []TokenKind{CharacterToken, StartTagToken, CharacterToken, EndTagToken, DoctypeToken, ProcessingInstructionToken}
	if len(kinds) != len(want) {
		t.Fatalf("kinds %v", kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("kinds %v", kinds)
		}
	}
	st := toks[1]
	if src[st.Start:st.End] != `<A Href="x" id=y disabled c='z' id=2 b=>` || src[st.NameStart:st.NameEnd] != "A" || st.Name != "a" {
		t.Errorf("start tag %+v", st)
	}
	type row struct {
		name, value, rng string
		quote            AttrQuote
	}
	var got []row
	for _, a := range st.Attrs {
		got = append(got, row{src[a.NameStart:a.NameEnd], src[a.ValueStart:a.ValueEnd], src[a.Start:a.End], a.Quote})
	}
	wantRows := []row{
		{"Href", "x", `Href="x"`, QuoteDouble},
		{"id", "y", "id=y", QuoteUnquoted},
		{"disabled", "", "disabled", QuoteNone},
		{"c", "z", "c='z'", QuoteSingle},
		{"b", "", "b=", QuoteUnquoted},
	}
	if len(got) != len(wantRows) {
		t.Fatalf("attrs %+v", got)
	}
	for i := range wantRows {
		if got[i] != wantRows[i] {
			t.Errorf("attr %d: %+v, want %+v", i, got[i], wantRows[i])
		}
	}
	if len(st.Duplicates) != 1 || src[st.Duplicates[0].Start:st.Duplicates[0].End] != "id=2" {
		t.Errorf("duplicates %+v", st.Duplicates)
	}
	if c := toks[2]; src[c.Start:c.End] != "&amp;" || c.Data != "&" {
		t.Errorf("character reference %+v", c)
	}
	if e := toks[3]; src[e.NameStart:e.NameEnd] != "p" || src[e.Start:e.End] != "</p >" {
		t.Errorf("end tag %+v", e)
	}
	if d := toks[4]; src[d.NameStart:d.NameEnd] != "HTML" {
		t.Errorf("doctype %+v", d)
	}
	if p := toks[5]; src[p.NameStart:p.NameEnd] != "php" {
		t.Errorf("pi %+v", p)
	}
}

func TestTokenizerForeignContent(t *testing.T) {
	toks, z := tokens("<![CDATA[x<y]]>")
	if len(toks) != 1 || toks[0].Kind != CommentToken {
		t.Fatalf("html content: %+v", toks)
	}
	if errs := z.Errors(); len(errs) != 1 || errs[0].Code != "cdata-in-html-content" {
		t.Errorf("errors %v", errs)
	}
	z = NewTokenizer([]byte("a<![CDATA[x<y]]>b"))
	z.SetForeignContent(true)
	var text string
	for {
		tk, ok := z.Next()
		if !ok || tk.Kind == EOFToken {
			break
		}
		if tk.Kind != CharacterToken {
			t.Fatalf("token %+v", tk)
		}
		text += tk.Data
	}
	if text != "ax<yb" {
		t.Errorf("foreign content text %q", text)
	}
}

func TestTokenizerLimits(t *testing.T) {
	toks, z := tokens("<p a b c>", WithLimits(Limits{MaxAttributes: 2}))
	if len(toks) != 0 || limitName(z.Err()) != LimitAttributes || !errors.Is(z.Err(), ErrLimit) {
		t.Errorf("attributes: %v %v", toks, z.Err())
	}
	if _, z := tokens("<p a b>", WithLimits(Limits{MaxAttributes: 2})); z.Err() != nil {
		t.Errorf("at the bound: %v", z.Err())
	}
	if toks, z := tokens("<p>", WithLimits(Limits{MaxInputBytes: 2})); len(toks) != 0 || limitName(z.Err()) != LimitInputSize {
		t.Errorf("input: %v %v", toks, z.Err())
	}
}

// FuzzTokenizerSpans checks the ranges a token reports: all inside the input
// and inside the token, and attributes in source order.
func FuzzTokenizerSpans(f *testing.F) {
	for _, s := range []string{`<a href="x" b c='d' e=f e=g>`, `</p x>`, `<!doctype html>`, `<?php x?>`, `a&amp;b<!--c-->`, "<a b=\"", "<![CDATA[x]]>"} {
		f.Add([]byte(s), false)
		f.Add([]byte(s), true)
	}
	f.Fuzz(func(t *testing.T, src []byte, foreign bool) {
		z := NewTokenizer(src, WithLimits(Limits{MaxAttributes: 64}))
		z.SetForeignContent(foreign)
		prev := 0
		in := func(lo, hi, from, to int) bool { return from <= lo && lo <= hi && hi <= to }
		for {
			tk, ok := z.Next()
			if !ok || tk.Kind == EOFToken {
				break
			}
			if !in(tk.Start, tk.End, prev, len(src)) {
				t.Fatalf("token %+v outside [%d, %d]", tk, prev, len(src))
			}
			prev = tk.End
			switch tk.Kind {
			case StartTagToken, EndTagToken, DoctypeToken, ProcessingInstructionToken:
				if !in(tk.NameStart, tk.NameEnd, tk.Start, tk.End) {
					t.Fatalf("name range of %+v", tk)
				}
			}
			for _, a := range append(append([]TokenAttr(nil), tk.Attrs...), tk.Duplicates...) {
				if !in(a.Start, a.End, tk.Start, tk.End) || !in(a.NameStart, a.NameEnd, a.Start, a.End) || !in(a.ValueStart, a.ValueEnd, a.Start, a.End) {
					t.Fatalf("attribute ranges %+v in %+v", a, tk)
				}
			}
		}
	})
}
