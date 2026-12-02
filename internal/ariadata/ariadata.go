// Package ariadata holds the WAI-ARIA 1.2 role and attribute tables (with the
// DPUB-ARIA and Graphics-ARIA modules): which roles exist, which attributes a
// role supports or requires, and the value type of each attribute.
package ariadata

import "strings"

// ARIA data: WAI-ARIA 1.2 roles with the DPUB-ARIA and Graphics-ARIA
// modules, and the states and properties with their value types. The tables
// are written out as compact text and read once at start-up.

// Kind is the value type of an ARIA attribute.
type Kind uint8

// Attribute value kinds.
const (
	KString Kind = iota
	KBool        // true | false
	KBoolU       // true | false | undefined
	KTri         // true | false | mixed | undefined
	KToken
	KTokens
	KInt
	KNum
	KID
	KIDs
)

// Attr describes one aria-* attribute.
type Attr struct {
	Kind   Kind
	Values []string // for tokens
	Global bool
}

// Attrs maps an attribute name ("aria-checked") to its definition.
var Attrs = map[string]*Attr{}

func init() {
	def := func(names string, k Kind, global bool, vals string) {
		for _, n := range strings.Fields(names) {
			d := &Attr{Kind: k, Global: global}
			if vals != "" {
				d.Values = strings.Split(vals, "|")
			}
			Attrs["aria-"+n] = d
		}
	}
	// Global states and properties (ARIA 1.2 section 6.4; the deprecated ones
	// stay global in 1.2).
	def("atomic busy", KBool, true, "")
	def("disabled", KBool, true, "")
	def("hidden", KBoolU, true, "")
	def("controls describedby flowto labelledby owns", KIDs, true, "")
	def("details errormessage", KID, true, "")
	def("label roledescription keyshortcuts description braillelabel brailleroledescription", KString, true, "")
	def("current", KToken, true, "page|step|location|date|time|true|false")
	def("haspopup", KToken, true, "false|true|menu|listbox|tree|grid|dialog")
	def("invalid", KToken, true, "grammar|false|spelling|true")
	def("live", KToken, true, "assertive|off|polite")
	def("relevant", KTokens, true, "additions|all|removals|text")
	def("dropeffect", KTokens, true, "copy|execute|link|move|none|popup")
	def("grabbed", KBoolU, true, "")
	// Role-specific.
	def("expanded selected", KBoolU, false, "")
	def("checked pressed", KTri, false, "")
	def("modal multiline multiselectable readonly required", KBool, false, "")
	def("autocomplete", KToken, false, "inline|list|both|none")
	def("orientation", KToken, false, "horizontal|undefined|vertical")
	def("sort", KToken, false, "ascending|descending|none|other")
	def("colcount colindex colspan level posinset rowcount rowindex rowspan setsize", KInt, false, "")
	def("valuemax valuemin valuenow", KNum, false, "")
	def("placeholder valuetext", KString, false, "")
	def("activedescendant", KID, false, "")
}

// Roles: name -> "supported attributes ! required attributes". An entry in
// roleSuper adds the superclass's attributes. Abstract roles are listed
// separately: they are not valid values of the role attribute.
var roleText = `alert
alertdialog
application activedescendant expanded
article posinset setsize
banner
blockquote
button expanded pressed
caption
cell colindex colspan rowindex rowspan
checkbox readonly required ! checked
code
columnheader colindex colspan expanded readonly required rowindex rowspan selected sort
combobox activedescendant autocomplete haspopup readonly required orientation ! controls expanded
complementary
contentinfo
definition
deletion
dialog
directory
document
emphasis
feed
figure
form
generic
grid activedescendant colcount multiselectable readonly rowcount
gridcell colindex colspan expanded readonly required rowindex rowspan selected
group activedescendant
heading level ! level
img
insertion
link expanded
list
listbox activedescendant expanded multiselectable orientation readonly required
listitem level posinset setsize
log
main
marquee
math
menu activedescendant orientation
menubar activedescendant orientation
menuitem expanded posinset setsize
menuitemcheckbox expanded posinset setsize ! checked
menuitemradio expanded posinset setsize ! checked
meter valuemax valuemin valuetext ! valuenow
navigation
none
note
option checked posinset selected setsize
paragraph
presentation
progressbar valuemax valuemin valuenow valuetext
radio posinset setsize ! checked
radiogroup activedescendant orientation readonly required
region
row activedescendant colindex expanded level posinset rowindex selected setsize
rowgroup
rowheader colindex colspan expanded readonly required rowindex rowspan selected sort
scrollbar orientation valuemax valuemin valuetext ! controls valuenow
search
searchbox activedescendant autocomplete multiline placeholder readonly required
separator orientation valuemax valuemin valuenow valuetext
slider orientation readonly valuemax valuemin valuetext ! valuenow
spinbutton activedescendant readonly required valuemax valuemin valuenow valuetext
status
strong
subscript
superscript
switch readonly required ! checked
tab expanded posinset selected setsize
table colcount rowcount
tablist activedescendant level multiselectable orientation
tabpanel
term
textbox activedescendant autocomplete multiline placeholder readonly required
time
timer
toolbar activedescendant orientation
tooltip
tree activedescendant multiselectable orientation required
treegrid activedescendant colcount multiselectable orientation readonly required rowcount
treeitem checked expanded level posinset selected setsize
graphics-document
graphics-object
graphics-symbol
doc-abstract
doc-acknowledgments
doc-afterword
doc-appendix
doc-backlink expanded
doc-biblioentry level posinset setsize
doc-bibliography
doc-biblioref expanded
doc-chapter
doc-colophon
doc-conclusion
doc-cover
doc-credit
doc-credits
doc-dedication
doc-endnote level posinset setsize
doc-endnotes
doc-epigraph
doc-epilogue
doc-errata
doc-example
doc-footnote
doc-foreword
doc-glossary
doc-glossref expanded
doc-index
doc-introduction
doc-noteref expanded
doc-notice
doc-pagebreak orientation valuemax valuemin valuenow valuetext
doc-pagelist
doc-part
doc-preface
doc-prologue
doc-pullquote
doc-qna
doc-subtitle
doc-tip
doc-toc`

// NameProhibited lists the roles that prohibit aria-label and aria-labelledby (and
// the braille and description cousins): ARIA 1.2 "Naming prohibited".
var NameProhibited = map[string]bool{"caption": true, "code": true, "deletion": true, "emphasis": true, "generic": true,
	"insertion": true, "none": true, "paragraph": true, "presentation": true, "strong": true, "subscript": true,
	"superscript": true}

// Role describes one role.
type Role struct {
	Supported map[string]bool
	Required  []string
}

// Roles maps a non-abstract role to its definition.
var Roles = map[string]*Role{}

func init() {
	for _, line := range strings.Split(roleText, "\n") {
		head, req, _ := strings.Cut(line, "!")
		f := strings.Fields(head)
		if len(f) == 0 {
			continue
		}
		d := &Role{Supported: map[string]bool{}}
		for _, a := range f[1:] {
			d.Supported["aria-"+a] = true
		}
		for _, a := range strings.Fields(req) {
			d.Supported["aria-"+a] = true
			d.Required = append(d.Required, "aria-"+a)
		}
		Roles[f[0]] = d
	}
}

// ValidRole reports whether the token (any ASCII case) is a non-abstract
// WAI-ARIA, DPUB-ARIA or Graphics-ARIA role. "image" is accepted as the
// synonym of "img" that browsers and the Graphics module treat alike.
func ValidRole(tok string) bool {
	tok = lower(tok)
	if tok == "image" {
		return true
	}
	_, ok := Roles[tok]
	return ok
}

// IsAbstract reports whether the token (any ASCII case) names an abstract
// role, which authors must not use.
func IsAbstract(tok string) bool {
	switch lower(tok) {
	case "command", "composite", "input", "landmark", "range", "roletype", "section", "sectionhead", "select", "structure", "widget", "window":
		return true
	}
	return false
}

// IsGlobal reports whether the name is a global ARIA state or property.
func IsGlobal(name string) bool {
	d, ok := Attrs[name]
	return ok && d.Global
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}
