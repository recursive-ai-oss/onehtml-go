package accessibility

// NavigationLists are the lists a reader offers for jumping around a page:
// headings, landmarks, links, form fields and tables, each in tree order.
// Ignored nodes are not listed. It is plain data, safe to read from many
// goroutines once built.
type NavigationLists struct {
	Headings   []HeadingEntry
	Landmarks  []LandmarkEntry
	Links      []LinkEntry
	FormFields []FormFieldEntry
	Tables     []TableEntry
}

// HeadingEntry is a heading in [NavigationLists].
type HeadingEntry struct {
	Node Node
	// Level is the heading level, 2 when a role=heading has none.
	Level int
	Name  string
	// Lang is the declared language of the heading; HasLang is false when
	// none is declared.
	Lang    string
	HasLang bool
}

// LandmarkEntry is a landmark in [NavigationLists].
type LandmarkEntry struct {
	Node Node
	Role string
	Name string
	// Depth is the number of listed landmarks that contain this one.
	Depth int
}

// LinkEntry is a link in [NavigationLists].
type LinkEntry struct {
	Node Node
	Name string
	// Href is the href attribute as written; HasHref is false when there is
	// none.
	Href    string
	HasHref bool
	// SamePage is true when the href starts with "#".
	SamePage bool
	// URL is the href resolved by the URL Standard against the base URL
	// ([WithBaseURL], then the first base element); empty when there is no
	// href or it does not resolve.
	URL string
}

// FormFieldEntry is a form field in [NavigationLists]: a text field, search
// field, combo box, list box, check box, radio button, switch, slider or spin
// button. Buttons are not listed.
type FormFieldEntry struct {
	Node     Node
	Role     string
	Label    string
	Required bool
	Invalid  bool
	Disabled bool
	// Value is the value text; empty when there is none.
	Value string
}

// TableEntry is a table, grid or tree grid in [NavigationLists]. A table
// whose role is none (a presentational table) is not listed.
type TableEntry struct {
	Node             Node
	Caption          string
	Rows, Columns    int
	ColumnHeaderName []string
	RowHeaderName    []string
}

// NavigationLists builds the navigation lists of the tree.
func (t *AXTree) NavigationLists() *NavigationLists {
	nl := &NavigationLists{}
	if !t.ok() {
		return nl
	}
	t.fillAll()
	b := &rvBuilder{t: t}
	b.prepare()
	var landmarkStack []int32 // ids of listed landmarks that are ancestors of the current node
	for i := 1; i < len(t.nodes); i++ {
		ax := &t.nodes[i]
		if ax.kind != kElement || ax.ignored {
			continue
		}
		for len(landmarkStack) > 0 && !isAncestor(t, landmarkStack[len(landmarkStack)-1], int32(i)) {
			landmarkStack = landmarkStack[:len(landmarkStack)-1]
		}
		n := Node{t, int32(i)}
		switch ax.role {
		case "heading":
			lvl := 2
			if p, ok := n.Property("level"); ok {
				lvl = int(p.Num)
			}
			lang, has := b.langOf(int32(i))
			nl.Headings = append(nl.Headings, HeadingEntry{Node: n, Level: lvl, Name: ax.name, Lang: lang, HasLang: has})
		case "link":
			e := LinkEntry{Node: n, Name: ax.name}
			if ax.dom >= 0 {
				e.Href, e.HasHref = t.doc.NodeAt(int(ax.dom)).Get("href")
				e.SamePage = e.HasHref && len(e.Href) > 0 && e.Href[0] == '#'
				if e.HasHref {
					e.URL, _ = t.resolveURL(e.Href)
				}
			}
			nl.Links = append(nl.Links, e)
		case "textbox", "searchbox", "combobox", "listbox", "checkbox", "radio", "switch", "slider", "spinbutton":
			e := FormFieldEntry{Node: n, Role: ax.role, Label: ax.name}
			if p, ok := n.Property("required"); ok {
				e.Required = p.Bool
			}
			if p, ok := n.Property("invalid"); ok {
				e.Invalid = p.Str != "false" && p.Str != ""
			}
			if p, ok := n.Property("disabled"); ok {
				e.Disabled = p.Bool
			}
			// The widget value Chrome reports (a slider's number, not its
			// valuetext); the reading view's wording when there is none.
			if v, ok := n.Value(); ok && v != "" {
				e.Value = v
			} else {
				e.Value = b.valueText(int32(i))
			}
			nl.FormFields = append(nl.FormFields, e)
		case "table", "grid", "treegrid":
			if ax.chrome == "LayoutTable" {
				break // a layout table (known only with layout facts) is not a data table
			}
			tb := b.table(int32(i))
			e := TableEntry{Node: n, Caption: ax.name, Rows: tb.rows, Columns: tb.cols}
			for _, h := range tb.colHeads {
				e.ColumnHeaderName = append(e.ColumnHeaderName, t.nodes[h.id].name)
			}
			for _, h := range tb.rowHeads {
				e.RowHeaderName = append(e.RowHeaderName, t.nodes[h.id].name)
			}
			nl.Tables = append(nl.Tables, e)
		}
		// An unnamed form is a form in the tree but not a landmark: Chrome
		// lists a landmark only when its role has the name it needs.
		if landmarkRoles[ax.role] && (ax.role != "form" || ax.name != "") {
			nl.Landmarks = append(nl.Landmarks, LandmarkEntry{Node: n, Role: ax.role, Name: ax.name, Depth: len(landmarkStack)})
			landmarkStack = append(landmarkStack, int32(i))
		}
	}
	return nl
}

// isAncestor reports whether node a is an ancestor of node b in the tree.
func isAncestor(t *AXTree, a, b int32) bool {
	for p := t.nodes[b].parent; p >= 0; p = t.nodes[p].parent {
		if p == a {
			return true
		}
	}
	return false
}
