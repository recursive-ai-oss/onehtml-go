// Command gen writes data_gen.go, the WAI-ARIA role, state and property
// tables, from the W3C documents in spec/. The documents are ReSpec pages:
// every role, state and property is a <section> whose characteristics sit in
// classed table cells (role-parent, role-scope, role-mustcontain, ...), so the
// generator reads those cells and nothing else.
package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"go/format"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// docs lists the source documents with the module each one defines.
var docs = []struct{ file, module string }{
	{"wai-aria-1.3", "ARIA"}, {"dpub-aria-1.1", "DigitalPublishing"}, {"graphics-aria-1.0", "Graphics"},
}

type role struct {
	name, module                                                       string
	whenFocusable                                                      []string
	implicit                                                           [][2]string
	abstract, nameRequired, childrenPresentational                     bool
	super, context, owned, required, supported, deprecated, prohibited []string
	nameFrom                                                           []string
}

type property struct {
	name, typ, module, def      string
	isState, global, deprecated bool
	tokens                      []string
}

var (
	codeRe    = regexp.MustCompile(`<code>([^<]+)</code>`)
	tagRe     = regexp.MustCompile(`<[^>]+>`)
	liRe      = regexp.MustCompile(`(?s)<li>(.*?)</li>`)
	suffixRe  = regexp.MustCompile(`\s*\((?:state|property)\)$`)
	valueName = regexp.MustCompile(`(?s)<th class="value-name"[^>]*>(.*?)</th>`)
	defaultRe = regexp.MustCompile(`\s*\(default\)`)
	// A role's implicit values: "Default for <a>aria-x</a> is <code class="default">v</code>."
	implicitRe = regexp.MustCompile(`(?s)<code>(aria-[a-z]+)</code></a>\s+is\s+<code class="default">([^<]+)</code>`)
	defaultTok = regexp.MustCompile(`(?s)<th class="value-name"[^>]*>\s*<strong class="default">([^<]*)</strong>`)
	focusRe    = regexp.MustCompile(`(?s)<code>(aria-[a-z]+)</code></a>\s*\(if focusable\)`)
)

func text(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(s, " "))), " ")
}

func cell(chunk, cls string) (string, bool) {
	re := regexp.MustCompile(`(?s)<td class="` + cls + `"[^>]*>(.*?)</td>`)
	m := re.FindStringSubmatch(chunk)
	if m == nil {
		return "", false
	}
	return m[1], true
}

func codes(s string) []string {
	var out []string
	for _, m := range codeRe.FindAllStringSubmatch(s, -1) {
		c := suffixRe.ReplaceAllString(strings.TrimSpace(m[1]), "")
		if c != "" {
			out = append(out, c)
		}
	}
	return out
}

type item struct {
	name string
	dep  bool
}

func items(s string) []item {
	var out []item
	for _, m := range liRe.FindAllStringSubmatch(s, -1) {
		if c := codes(m[1]); len(c) > 0 {
			out = append(out, item{c[0], strings.Contains(strings.ToLower(text(m[1])), "deprecated")})
		}
	}
	return out
}

func set(in []string) []string {
	m := map[string]bool{}
	for _, s := range in {
		m[s] = true
	}
	out := make([]string, 0, len(m))
	for s := range m {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func sections(src, kinds string) [][2]string {
	start := regexp.MustCompile(`<section class="(?:` + kinds + `)[ "]`)
	idx := start.FindAllStringIndex(src, -1)
	var out [][2]string
	head := regexp.MustCompile(`<section class="([^"]*)" id="([^"]+)"`)
	for _, ix := range idx {
		p := src[ix[0]:]
		h := head.FindStringSubmatch(p)
		if h == nil {
			continue
		}
		if end := strings.Index(p, "</section>"); end >= 0 {
			p = p[:end]
		}
		out = append(out, [2]string{h[2], p})
	}
	return out
}

func roles(src, module string) map[string]*role {
	out := map[string]*role{}
	nameRe := regexp.MustCompile(`<h4 class="role-name" title="([^"]+)"`)
	for _, s := range sections(src, "role") {
		id, chunk := s[0], s[1]
		name := id
		if m := nameRe.FindStringSubmatch(chunk); m != nil {
			name = m[1]
		}
		get := func(c string) string { v, _ := cell(chunk, c); return v }
		_, abstract := cell(chunk, "role-abstract")
		own, inherited := items(get("role-properties")), items(get("role-inherited"))
		req := codes(get("role-required-properties"))
		var focus []string
		for _, m := range focusRe.FindAllStringSubmatch(get("role-required-properties"), -1) {
			focus = append(focus, m[1])
		}
		var implicit [][2]string
		for _, m := range implicitRe.FindAllStringSubmatch(get("implicit-values"), -1) {
			implicit = append(implicit, [2]string{m[1], strings.TrimSpace(m[2])})
		}
		nf := strings.ToLower(text(get("role-namefrom")))
		r := &role{
			name: name, module: module, abstract: abstract, whenFocusable: set(focus), implicit: implicit,
			super:    set(codes(get("role-parent"))),
			context:  set(codes(get("role-scope"))),
			owned:    set(codes(get("role-mustcontain"))),
			required: set(req), prohibited: set(codes(get("role-disallowed"))),
			nameRequired:           strings.Contains(strings.ToLower(text(get("role-namerequired"))), "true"),
			childrenPresentational: strings.Contains(strings.ToLower(text(get("role-childpresentational"))), "true"),
		}
		sup := append([]string{}, req...)
		for _, it := range append(append([]item{}, own...), inherited...) {
			sup = append(sup, it.name)
			if it.dep {
				r.deprecated = append(r.deprecated, it.name)
			}
		}
		r.supported, r.deprecated = set(sup), set(r.deprecated)
		for _, w := range []string{"author", "contents", "prohibited"} {
			if strings.Contains(nf, w) {
				r.nameFrom = append(r.nameFrom, w)
			}
		}
		out[name] = r
	}
	return out
}

var valueTypes = map[string]string{"true/false": "boolean", "true/false/undefined": "booleanUndefined", "tristate": "tristate",
	"id reference": "idref", "id reference list": "idrefList", "integer": "integer", "number": "number", "string": "string",
	"token": "token", "token list": "tokenList"}

func properties(src, module string) map[string]*property {
	out := map[string]*property{}
	titleRe := regexp.MustCompile(`title="(aria-[a-z]+)"`)
	for _, s := range sections(src, "property|state") {
		id, chunk := s[0], s[1]
		name := id
		if m := titleRe.FindStringSubmatch(chunk); m != nil {
			name = m[1]
		}
		get := func(a, b string) string {
			if v, ok := cell(chunk, a); ok {
				return v
			}
			v, _ := cell(chunk, b)
			return v
		}
		vt := strings.ToLower(text(get("state-value", "property-value")))
		var toks []string
		for _, m := range valueName.FindAllStringSubmatch(chunk, -1) {
			t := strings.Trim(strings.TrimSpace(defaultRe.ReplaceAllString(text(m[1]), "")), " :")
			if t != "" {
				toks = append(toks, t)
			}
		}
		app := strings.ToLower(text(get("state-applicability", "property-applicability")))
		typ, ok := valueTypes[vt]
		if !ok {
			typ = vt
		}
		def := ""
		if m := defaultTok.FindStringSubmatch(chunk); m != nil {
			def = strings.Trim(strings.TrimSpace(defaultRe.ReplaceAllString(text(m[1]), "")), " :")
		}
		out[name] = &property{name: name, module: module, def: def, isState: strings.HasPrefix(chunk, `<section class="state`), typ: typ,
			tokens: set(toks), global: strings.HasPrefix(app, "all elements of the base markup"),
			deprecated: strings.Contains(text(chunk), "treat "+name+" as deprecated")}
	}
	return out
}

func lit(ss []string) string {
	if len(ss) == 0 {
		return "nil"
	}
	return "[]string{" + quoteJoin(ss) + "}"
}

func pairs(ps [][2]string) string {
	if len(ps) == 0 {
		return "nil"
	}
	q := make([]string, len(ps))
	for i, p := range ps {
		q[i] = fmt.Sprintf("{%q, %q}", p[0], p[1])
	}
	return "[][2]string{" + strings.Join(q, ", ") + "}"
}

func quoteJoin(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(q, ", ")
}

// build returns the formatted source of data_gen.go. Later documents win when
// two define the same name.
func build(specDir string) ([]byte, error) {
	allRoles, allProps := map[string]*role{}, map[string]*property{}
	for _, d := range docs {
		f, err := os.Open(filepath.Join(specDir, d.file+".html.gz"))
		if err != nil {
			return nil, err
		}
		zr, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			return nil, err
		}
		b, err := io.ReadAll(zr)
		f.Close()
		if err != nil {
			return nil, err
		}
		src := string(b)
		for k, v := range roles(src, d.module) {
			allRoles[k] = v
		}
		for k, v := range properties(src, d.module) {
			allProps[k] = v
		}
	}
	var rn, pn []string
	for k := range allRoles {
		rn = append(rn, k)
	}
	for k := range allProps {
		pn = append(pn, k)
	}
	sort.Strings(rn)
	sort.Strings(pn)
	var w bytes.Buffer
	w.WriteString("// Code generated by gen/main.go from the W3C documents in gen/spec; DO NOT EDIT.\n\npackage aria\n\n")
	w.WriteString("var roleTable = [...]Role{\n")
	for _, n := range rn {
		r := allRoles[n]
		fmt.Fprintf(&w, "\t{Name: %q, Module: %q, Abstract: %t, Superclasses: %s, RequiredContext: %s, RequiredOwned: %s,\n"+
			"\t\tRequired: %s, Supported: %s, Deprecated: %s, Prohibited: %s,\n"+
			"\t\tnameFrom: %s, NameRequired: %t, ChildrenPresentational: %t,\n"+
			"\t\tRequiredWhenFocusable: %s, ImplicitValues: %s},\n",
			r.name, r.module, r.abstract, lit(r.super), lit(r.context), lit(r.owned), lit(r.required), lit(r.supported),
			lit(r.deprecated), lit(r.prohibited), lit(r.nameFrom), r.nameRequired, r.childrenPresentational, lit(r.whenFocusable), pairs(r.implicit))
	}
	w.WriteString("}\n\nvar propertyTable = [...]Property{\n")
	for _, n := range pn {
		p := allProps[n]
		fmt.Fprintf(&w, "\t{Name: %q, Module: %q, IsState: %t, Type: %q, Tokens: %s, Default: %q, Global: %t, Deprecated: %t},\n",
			p.name, p.module, p.isState, p.typ, lit(p.tokens), p.def, p.global, p.deprecated)
	}
	w.WriteString("}\n")
	return format.Source(w.Bytes())
}

func main() {
	check := len(os.Args) > 1 && os.Args[1] == "-check"
	out, err := build("gen/spec")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if check {
		old, _ := os.ReadFile("data_gen.go")
		if !bytes.Equal(old, out) {
			fmt.Fprintln(os.Stderr, "data_gen.go is stale")
			os.Exit(1)
		}
		return
	}
	if err := os.WriteFile("data_gen.go", out, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
