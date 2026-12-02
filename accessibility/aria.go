package accessibility

import (
	"strings"

	"recursiveai.org/go/onehtml/internal/aria"
)

// The role names come from the generated WAI-ARIA taxonomy (internal/aria).
// What stays here is the Chrome profile: how Chrome treats a few roles
// differently from the specification's tables.

// nameFrom says where a role's accessible name may come from (WAI-ARIA 1.2,
// "Name From").
type nameFrom uint8

const (
	nameAuthor nameFrom = iota
	nameContents
	nameProhibited
)

// knownRoles are the roles a role attribute may name, abstract roles
// excluded; abstractRoles are never valid in a role attribute.
var knownRoles, abstractRoles = rolesFromTaxonomy()

// draftOnly are roles of the 1.3 draft and the Digital Publishing module's
// newest additions that the Chromium profile does not expose: an author's
// role naming one is dropped and the element keeps its native role.
var draftOnly = setOf(`doc-pagefooter doc-pageheader image sectionfooter sectionheader`)

func rolesFromTaxonomy() (known, abstract map[string]bool) {
	known, abstract = map[string]bool{}, map[string]bool{}
	for _, r := range aria.Roles() {
		if draftOnly[r.Name] {
			continue
		}
		if r.Abstract {
			abstract[r.Name] = true
		} else {
			known[r.Name] = true
		}
	}
	return known, abstract
}

func setOf(s string) map[string]bool {
	m := map[string]bool{}
	for _, f := range strings.Fields(s) {
		m[f] = true
	}
	return m
}

var contentRoles = setOf(`button cell checkbox columnheader gridcell heading link menuitem menuitemcheckbox menuitemradio option radio row rowheader switch tab tooltip treeitem term doc-backlink doc-biblioref doc-glossref doc-noteref comment suggestion`)
var prohibitedRoles = setOf(`caption code deletion emphasis generic insertion mark none paragraph presentation strong subscript superscript time blockquote`)

func roleNameFrom(role string) nameFrom {
	switch {
	case contentRoles[role]:
		return nameContents
	case prohibitedRoles[role]:
		return nameProhibited
	}
	return nameAuthor
}

// Roles that carry each state or property. Global attributes are handled by
// the caller; these are the widget and structure roles ARIA lists.
var (
	checkedRoles  = setOf(`checkbox menuitemcheckbox menuitemradio option radio switch treeitem`)
	requiredRoles = setOf(`checkbox combobox gridcell listbox radiogroup spinbutton textbox tree columnheader rowheader searchbox switch treegrid`)
	setItemRoles  = setOf(`listitem menuitem menuitemcheckbox menuitemradio option radio tab treeitem article`)
)

// Roles whose WAI-ARIA text makes every descendant presentational.
var childrenPresentational = setOf(`button checkbox img menuitemcheckbox menuitemradio meter option progressbar radio scrollbar separator slider switch tab math graphics-symbol`)

// isLandmark roles for the landmark rules.
var landmarkRoles = setOf(`banner complementary contentinfo form main navigation region search`)

// Chrome reports a few roles under other names.
func computedRoleName(r string) string {
	switch r {
	case "presentation":
		return "none"
	case "img":
		return "image"
	case "directory":
		return "list"
	}
	return r
}

// asciiLower folds ASCII upper case only, as the HTML and ARIA specifications
// define case-insensitive comparison.
func asciiLower(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; 'A' <= c && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' }

// trimSpace trims ASCII white space (the HTML definition) from both ends.
func trimSpace(s string) string {
	i, j := 0, len(s)
	for i < j && isSpace(s[i]) {
		i++
	}
	for j > i && isSpace(s[j-1]) {
		j--
	}
	return s[i:j]
}

// collapse replaces each run of ASCII white space by one space and trims.
func collapse(s string) string {
	clean := true
	prev := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isSpace(c) {
			if c != ' ' || prev {
				clean = false
				break
			}
			prev = true
		} else {
			prev = false
		}
	}
	if clean && !prev {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	sp := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isSpace(c) {
			sp = true
			continue
		}
		if sp && b.Len() > 0 {
			b.WriteByte(' ')
		}
		sp = false
		b.WriteByte(c)
	}
	return b.String()
}

func fields(s string) []string {
	var out []string
	i := 0
	for i < len(s) {
		for i < len(s) && isSpace(s[i]) {
			i++
		}
		j := i
		for j < len(s) && !isSpace(s[j]) {
			j++
		}
		if j > i {
			out = append(out, s[i:j])
		}
		i = j
	}
	return out
}

// parseInt reads an HTML valid integer ("rules for parsing integers"): an
// optional sign and digits, nothing after. ok is false for anything else.
func parseInt(s string) (int, bool) {
	s = trimSpace(s)
	if s == "" {
		return 0, false
	}
	neg := false
	i := 0
	if s[0] == '-' || s[0] == '+' {
		neg = s[0] == '-'
		i++
	}
	if i == len(s) {
		return 0, false
	}
	n := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		if n < 1<<30 {
			n = n*10 + int(c-'0')
		}
	}
	if neg {
		n = -n
	}
	return n, true
}
