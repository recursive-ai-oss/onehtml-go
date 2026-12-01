package validation

import "strings"

// ARIA data: WAI-ARIA 1.2 roles with the DPUB-ARIA and Graphics-ARIA
// modules, and the states and properties with their value types. The tables
// are written out as compact text and read once at start-up.

type attrKind uint8

const (
	kString attrKind = iota
	kBool            // true | false
	kBoolU           // true | false | undefined
	kTri             // true | false | mixed | undefined
	kToken
	kTokens
	kInt
	kNum
	kID
	kIDs
)

type attrDef struct {
	kind   attrKind
	values []string // for tokens
	global bool
}

var attrDefs = map[string]*attrDef{}

func init() {
	def := func(names string, k attrKind, global bool, vals string) {
		for _, n := range strings.Fields(names) {
			d := &attrDef{kind: k, global: global}
			if vals != "" {
				d.values = strings.Split(vals, "|")
			}
			attrDefs["aria-"+n] = d
		}
	}
	// Global states and properties (ARIA 1.2 section 6.4; the deprecated ones
	// stay global in 1.2).
	def("atomic busy", kBool, true, "")
	def("disabled", kBool, true, "")
	def("hidden", kBoolU, true, "")
	def("controls describedby flowto labelledby owns", kIDs, true, "")
	def("details errormessage", kID, true, "")
	def("label roledescription keyshortcuts description braillelabel brailleroledescription", kString, true, "")
	def("current", kToken, true, "page|step|location|date|time|true|false")
	def("haspopup", kToken, true, "false|true|menu|listbox|tree|grid|dialog")
	def("invalid", kToken, true, "grammar|false|spelling|true")
	def("live", kToken, true, "assertive|off|polite")
	def("relevant", kTokens, true, "additions|all|removals|text")
	def("dropeffect", kTokens, true, "copy|execute|link|move|none|popup")
	def("grabbed", kBoolU, true, "")
	// Role-specific.
	def("expanded selected", kBoolU, false, "")
	def("checked pressed", kTri, false, "")
	def("modal multiline multiselectable readonly required", kBool, false, "")
	def("autocomplete", kToken, false, "inline|list|both|none")
	def("orientation", kToken, false, "horizontal|undefined|vertical")
	def("sort", kToken, false, "ascending|descending|none|other")
	def("colcount colindex colspan level posinset rowcount rowindex rowspan setsize", kInt, false, "")
	def("valuemax valuemin valuenow", kNum, false, "")
	def("placeholder valuetext", kString, false, "")
	def("activedescendant", kID, false, "")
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

// abstractRoles are not allowed as values of the role attribute.
var abstractRoles = map[string]bool{"command": true, "composite": true, "input": true, "landmark": true, "range": true,
	"roletype": true, "section": true, "sectionhead": true, "select": true, "structure": true, "widget": true, "window": true}

// namePro lists the roles that prohibit aria-label and aria-labelledby (and
// the braille and description cousins): ARIA 1.2 "Naming prohibited".
var nameProhibited = map[string]bool{"caption": true, "code": true, "deletion": true, "emphasis": true, "generic": true,
	"insertion": true, "none": true, "paragraph": true, "presentation": true, "strong": true, "subscript": true,
	"superscript": true}

type roleDef struct {
	supported map[string]bool
	required  []string
}

var roles = map[string]*roleDef{}

func init() {
	for _, line := range strings.Split(roleText, "\n") {
		head, req, _ := strings.Cut(line, "!")
		f := strings.Fields(head)
		if len(f) == 0 {
			continue
		}
		d := &roleDef{supported: map[string]bool{}}
		for _, a := range f[1:] {
			d.supported["aria-"+a] = true
		}
		for _, a := range strings.Fields(req) {
			d.supported["aria-"+a] = true
			d.required = append(d.required, "aria-"+a)
		}
		roles[f[0]] = d
	}
}

// validRole reports whether the token is a non-abstract WAI-ARIA, DPUB-ARIA or
// Graphics-ARIA role. "image" is accepted as the synonym of "img" that
// browsers and the Graphics module treat alike.
func validRole(tok string) bool {
	tok = lower(tok)
	if tok == "image" {
		return true
	}
	_, ok := roles[tok]
	return ok
}

func isWidgetRole(r string) bool {
	switch r {
	case "button", "checkbox", "combobox", "link", "listbox", "menu", "menubar", "menuitem", "menuitemcheckbox",
		"menuitemradio", "option", "radio", "scrollbar", "searchbox", "slider", "spinbutton", "switch", "tab",
		"textbox", "tree", "treeitem", "gridcell", "grid", "treegrid", "tablist":
		return true
	}
	return false
}

// globalAttr reports whether the name is a global ARIA state or property.
func globalAttr(name string) bool {
	d, ok := attrDefs[name]
	return ok && d.global
}
