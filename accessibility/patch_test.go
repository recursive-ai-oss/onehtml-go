package accessibility

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// A page with lists, a labelled form, references between elements, inline
// text, hidden content, a table, a grid and widgets the patch declines.
const patchPage = `<!doctype html><html lang=en><head><title>Page</title><style>
.hide{display:none}.vis{visibility:hidden}.blk{display:block}.inl{display:inline}.up{text-transform:uppercase}
.flex{display:flex}.pos{position:absolute}
</style></head><body>
<header><nav aria-label="Main"><ul id=nav>
<li><a href="/a">Alpha</a></li>
<li><a href="/b" id=lb>Beta</a></li>
<li><a href="/c">Gamma <b>bold</b></a></li>
</ul></nav></header>
<main>
<form id=f aria-label=Form>
<div><label for=n1>Name</label><input id=n1 value=x></div>
<label>Wrapped <input id=n2></label>
<input id=n3 aria-labelledby="l1 l2"><span id=l1>Left</span> <span id=l2>Right</span>
<input id=n4 aria-describedby=d1><p id=d1>Described by <b>bold</b> text</p>
<button id=b1 aria-controls=n1>Go <img alt="pic" src=a.png></button>
<textarea id=ta>hi</textarea>
<input type=checkbox id=c1><label for=c1>Check</label>
</form>
<section aria-labelledby=h1><h2 id=h1>Title</h2>
<p id=p1>Some <em>inline</em> text, and <br>a break <span class=hide>hidden</span> end</p></section>
<article id=a1><h3>One</h3><p>text <a href="#x" id=lk>link</a></p></article>
<article><h3>Two</h3><p>more</p></article>
<ol id=ol><li id=i1>one</li><li>two</li><li>three <span>x</span></li></ol>
<ul id=ul2><li>x</li><li><a href="#">y</a></li></ul>
<table id=t><caption>Cap</caption><thead><tr id=hr><th>H1</th><th scope=col>H2</th></tr></thead><tbody id=tb><tr id=r1><td>a</td><td colspan=2>b</td></tr><tr id=r2><th>rh</th><td rowspan=2>c</td><td>d</td></tr><tr id=r3><td>e</td><td>f</td></tr></tbody><tfoot><tr><td>tot</td><td aria-colindex=4>x</td></tr></tfoot></table>
<table id=t2><tr><td>one</td></tr><tr><td><table id=t3><tr><td>n1</td><td>n2</td></tr></table></td></tr></table>
<div role=grid id=g1 aria-rowcount=40><div role=row aria-rowindex=7 id=gr1><div role=gridcell>g</div><div role=columnheader>h</div></div><div role=rowgroup><div role=row><div role=gridcell aria-colspan=2>w</div></div></div></div>
<select id=s><option>a<option selected>b<optgroup label=og><option>c</optgroup></select>
<select id=s2 multiple size=3><option>x<option>y</select>
<details id=dt><summary>Sum</summary>body <a href="#q">q</a></details><details open id=dt2><summary>Open</summary><p>inside</p></details>
<fieldset id=fs><legend>Legend</legend><input id=fi1 aria-label=fi><button>fb</button></fieldset><fieldset id=fs2 disabled><legend>Off</legend><input id=fi2 aria-label=fj><select><option>z</select></fieldset>
<figure id=fg><img alt=pic src=a.png><figcaption>Cap text</figcaption></figure>
<div id=box>text <span id=sp>inline</span> text <i>it</i>
 more</div>
<div id=live aria-live=polite>Live <span>status</span></div>
<p id=p2>   spaced   <b> a </b>  text  </p>
<div class=flex id=fx><span>one</span><span>two</span></div>
</main></body></html>`

// fullDump describes everything a tree states, reads lazily or answers
// about, so that two trees can be compared whole.
func fullDump(t *AXTree) string {
	var b strings.Builder
	for n := range t.Nodes() {
		pos, size, ok := n.Position()
		val, hv := n.Value()
		fmt.Fprintf(&b, "%d dom=%d %s/%s %q %q ign=%v %v val=%q,%v pos=%d,%d,%v props=%v par=%d kids=%d\n",
			n.Depth(), n.DOM().Index(), n.Role(), n.ChromeRole(), n.Name(), n.Description(), n.Ignored(),
			n.IgnoredReasons(), val, hv, pos, size, ok, n.Properties(), n.Parent().Index(), len(n.rec().kids))
		for c := range n.Children() {
			fmt.Fprintf(&b, " c%d", c.Index())
		}
		b.WriteByte('\n')
		if n.DOM().IsElement() {
			f := n.Focus()
			fmt.Fprintf(&b, " focus=%+v", f)
			for _, r := range n.Relations() {
				fmt.Fprintf(&b, " rel=%s", r.Kind)
				for _, tg := range r.Targets {
					fmt.Fprintf(&b, ",%d", tg.Index())
				}
				fmt.Fprintf(&b, "|%v", r.Broken)
			}
			b.WriteByte('\n')
		}
	}
	for n := range t.doc.Root().Descendants() {
		if n.IsElement() {
			h := t.Hidden(n)
			nn, has := t.NodeFor(n)
			fmt.Fprintf(&b, "el %d name=%q desc=%q hidden=%v/%d node=%v/%d\n", n.Index(), t.Name(n), t.Description(n), h.Reasons, h.Origin.Index(), has, nn.Index())
		}
	}
	for n := range t.FocusOrder() {
		fmt.Fprintf(&b, "focus %d\n", n.Index())
	}
	for _, d := range t.Diagnostics() {
		fmt.Fprintf(&b, "diag %s %d %s\n", d.Kind, d.Node.Index(), d.Attribute)
	}
	return b.String()
}

// changesText describes change records by DOM identity, so that records of
// two pairs of trees can be compared.
func changesText(c *Changes) string {
	var b strings.Builder
	key := func(n Node) string {
		if !n.Valid() {
			return "-"
		}
		if d := n.rec().dom; d >= 0 {
			return fmt.Sprintf("d%d", d)
		}
		return fmt.Sprintf("g%d.%d", n.Parent().rec().dom, n.Index())
	}
	list := func(name string, ns []Node) {
		var s []string
		for _, n := range ns {
			s = append(s, key(n))
		}
		fmt.Fprintf(&b, "%s: %s\n", name, strings.Join(s, " "))
	}
	list("added", c.Added)
	list("removed", c.Removed)
	list("addedRoots", c.AddedRoots)
	list("removedRoots", c.RemovedRoots)
	for _, m := range c.Moved {
		fmt.Fprintf(&b, "moved %s %s->%s\n", key(m.After), key(m.OldParent), key(m.NewParent))
	}
	for _, cl := range c.ChildLists {
		var g, l []string
		for _, n := range cl.Gained {
			g = append(g, key(n))
		}
		for _, n := range cl.Lost {
			l = append(l, key(n))
		}
		fmt.Fprintf(&b, "children %s +%v -%v re=%v\n", key(cl.After), g, l, cl.Reordered)
	}
	for _, ch := range c.Changed {
		fmt.Fprintf(&b, "changed %s %v\n", key(ch.New), ch.Properties)
	}
	return b.String()
}

type patchRand struct {
	r    *rand.Rand
	only func(onehtml.Node) bool // when set, the elements edits may target
}

func (p patchRand) pick(l []string) string { return l[p.r.Intn(len(l))] }

var (
	patchAttrNames = []string{"aria-label", "aria-labelledby", "aria-describedby", "title", "alt", "for", "id", "class", "style", "hidden",
		"role", "tabindex", "lang", "aria-hidden", "aria-owns", "contenteditable", "data-x", "value", "type", "name", "href", "disabled",
		"aria-expanded", "aria-level", "aria-posinset", "aria-live", "placeholder", "aria-controls", "inert", "aria-checked", "open",
		"selected", "checked", "multiple", "size", "label", "form", "colspan", "rowspan", "scope", "headers", "aria-rowindex", "aria-colindex", "aria-colspan", "aria-rowspan", "aria-rowcount", "aria-colcount", "aria-sort"}
	patchIDs     = []string{"n1", "n2", "n3", "n4", "l1", "l2", "d1", "h1", "p1", "lb", "lk", "box", "sp", "f", "a1", "ol", "nw", "zz", "b1", "c1", "nav", "i1", "t", "t2", "tb", "r1", "r2", "r3", "hr", "g1", "gr1", "s", "s2", "dt", "dt2", "fs", "fs2", "fg"}
	patchClasses = []string{"hide", "vis", "blk", "inl", "up", "flex", "pos", "", "hide up", "x"}
	patchSnips   = []string{"<li>new item</li>", `<li id=nw>New <a href="#n">x</a></li>`, "<p>para <b>b</b></p>", "<span>s</span>", "text ", " ",
		`<label for=n1>L2</label>`, "<input id=n9>", "<b>bold</b>", "<br>", "<h4>head</h4>", `<div role=row><div role=cell>c</div></div>`,
		"<tr><td>c</td></tr>", "<tr><th>h</th><td>c</td><td colspan=2>w</td></tr>", "<td>cell</td>", "<th scope=row>rh</th>", "<caption>cap</caption>",
		"<tbody><tr><td>t</td></tr></tbody>", `<table><tr><td>in</td></tr></table>`, `<div role=cell>dc</div>`, `<div role=row aria-rowindex=3><div role=gridcell>x</div></div>`,
		`<a href="/z" id=zz>zed</a>`, "<ul><li>a</li><li>b</li></ul>", `<span id=l1>dup</span>`, "<div hidden>h</div>",
		`<section aria-label=S><p>in</p></section>`,
		"<option>o</option>", "<option selected>os</option>", "<optgroup label=g><option>q</option></optgroup>", "<legend>lg</legend>", "<summary>sm</summary>",
		"<fieldset disabled><input aria-label=z></fieldset>", "<details open><summary>s</summary>t</details>", "<figcaption>fc</figcaption>", "<select><option>1<option>2</select>"}
	patchTexts = []string{"changed", "", " ", "  two  words ", "x", "Hello world", "a\nb"}
)

// randomEdit makes one random edit of doc, as edits for Apply or, for moves, a
// function over the editor.
func (p patchRand) randomEdit(doc *onehtml.Document) (edits []onehtml.Edit, move func(*onehtml.Editor) error) {
	var els, texts []onehtml.Node
	for n := range doc.Root().Descendants() {
		if n.IsElement() && !n.Is("html") && !n.Is("head") && !n.Is("body") && !n.Is("title") && !n.Is("style") {
			if h := doc.Head(); h.Valid() {
				inHead := false
				for a := n.Parent(); a.Valid(); a = a.Parent() {
					if a.Index() == h.Index() {
						inHead = true
					}
				}
				if inHead {
					continue
				}
			}
			if p.only == nil || p.only(n) {
				els = append(els, n)
			}
		}
		if n.Kind() == onehtml.TextNode && (p.only == nil || p.only(n.Parent())) {
			texts = append(texts, n)
		}
	}
	if len(els) == 0 {
		return nil, nil
	}
	el := els[p.r.Intn(len(els))]
	switch k := p.r.Intn(100); {
	case k < 38:
		name := p.pick(patchAttrNames)
		var val string
		switch name {
		case "id", "for", "aria-labelledby", "aria-describedby", "aria-controls", "aria-owns":
			val = p.pick(patchIDs)
			if p.r.Intn(4) == 0 {
				val += " " + p.pick(patchIDs)
			}
		case "class":
			val = p.pick(patchClasses)
		case "style":
			val = p.pick([]string{"display:none", "visibility:hidden", "", "color:red", "display:block", "text-transform:uppercase"})
		case "role":
			val = p.pick([]string{"button", "none", "list", "listitem", "region", "heading", "presentation", "img", "generic", "article"})
		case "type":
			val = p.pick([]string{"text", "checkbox", "radio", "password", "button"})
		case "tabindex":
			val = p.pick([]string{"0", "-1", "3"})
		case "aria-level", "aria-posinset", "colspan", "rowspan", "aria-rowindex", "aria-colindex", "aria-colspan", "aria-rowspan", "aria-rowcount", "aria-colcount":
			val = p.pick([]string{"1", "2", "5", "0", "-1", "x"})
		case "scope":
			val = p.pick([]string{"row", "col", "rowgroup", ""})
		default:
			val = p.pick([]string{"", "x", "true", "false", "Some label", "other words", "polite"})
		}
		return []onehtml.Edit{onehtml.SetAttribute(el, name, val)}, nil
	case k < 46:
		return []onehtml.Edit{onehtml.RemoveAttribute(el, p.pick(patchAttrNames))}, nil
	case k < 62 && len(texts) > 0:
		t := texts[p.r.Intn(len(texts))]
		return []onehtml.Edit{onehtml.ReplaceText(t, p.pick(patchTexts))}, nil
	case k < 76:
		if p.r.Intn(2) == 0 {
			return []onehtml.Edit{onehtml.InsertHTMLBefore(el, p.pick(patchSnips))}, nil
		}
		return []onehtml.Edit{onehtml.InsertHTMLAfter(el, p.pick(patchSnips))}, nil
	case k < 80:
		return []onehtml.Edit{onehtml.AppendHTML(el, p.pick(patchSnips))}, nil
	case k < 90:
		if p.r.Intn(3) == 0 && len(texts) > 0 {
			return []onehtml.Edit{onehtml.RemoveNode(texts[p.r.Intn(len(texts))])}, nil
		}
		return []onehtml.Edit{onehtml.RemoveNode(el)}, nil
	case k < 94:
		// Two edits at once.
		a := els[p.r.Intn(len(els))]
		return []onehtml.Edit{onehtml.SetAttribute(el, "aria-label", p.pick([]string{"A", "B", ""})), onehtml.SetAttribute(a, "title", p.pick([]string{"A", "B", ""}))}, nil
	default:
		dst := els[p.r.Intn(len(els))]
		return nil, func(e *onehtml.Editor) error {
			for a := dst; a.Valid(); a = a.Parent() {
				if a.Index() == el.Index() {
					return fmt.Errorf("cycle")
				}
			}
			return e.AppendChild(dst, el)
		}
	}
}

// TestPatchedEqualsFresh runs random edits over a page and checks that every
// updated tree, patched or built afresh, equals a fresh build in everything
// it states and answers, and that the change records equal those of two
// fresh builds.
func TestPatchedEqualsFresh(t *testing.T) {
	seeds, steps := 300, 12
	if testing.Short() {
		seeds, steps = 40, 8
	}
	runPatchSeeds(t, patchPage, nil, seeds, steps)
}

// TestPatchedTablesEqualFresh aims the same edits at the tables and grids of
// the page, so rows, cells and their placing attributes come and go often.
func TestPatchedTablesEqualFresh(t *testing.T) {
	seeds, steps := 300, 12
	if testing.Short() {
		seeds, steps = 60, 8
	}
	inGrid := func(n onehtml.Node) bool {
		for a := n; a.IsElement(); a = a.Parent() {
			if a.Is("table") || a.Is("tr") || a.Is("td") || a.Is("th") || a.Is("tbody") || a.Is("thead") || a.Is("tfoot") || a.Is("caption") {
				return true
			}
			if r, ok := a.Get("role"); ok && (r == "grid" || r == "row" || r == "gridcell" || r == "rowgroup" || r == "columnheader") {
				return true
			}
		}
		return false
	}
	patched := runPatchSeeds(t, patchPage, inGrid, seeds, steps)
	if patched < seeds*steps/4 {
		t.Errorf("only %d table edits were patched", patched)
	}
}

// TestPatchedWidgetsEqualFresh aims the edits at selects, fieldsets, details
// and figures.
func TestPatchedWidgetsEqualFresh(t *testing.T) {
	seeds, steps := 300, 12
	if testing.Short() {
		seeds, steps = 60, 8
	}
	inWidget := func(n onehtml.Node) bool {
		for a := n; a.IsElement(); a = a.Parent() {
			if a.Is("select") || a.Is("fieldset") || a.Is("details") || a.Is("figure") || a.Is("optgroup") {
				return true
			}
		}
		return false
	}
	patched := runPatchSeeds(t, patchPage, inWidget, seeds, steps)
	if patched < seeds*steps/4 {
		t.Errorf("only %d widget edits were patched", patched)
	}
}

// runPatchSeeds is the body of those tests: it returns how many updates were patched.
func runPatchSeeds(t *testing.T, page string, only func(onehtml.Node) bool, seeds, steps int) int {
	return runPatchSeedsMode(t, page, only, seeds, steps, false)
}

// runPatchSeedsMode is runPatchSeeds with the updated chain built lazily when
// lazy is set: most steps then read only a few nodes, so the next patch
// starts from a tree whose details are partly made, and every few steps
// everything is compared with a whole build.
func runPatchSeedsMode(t *testing.T, page string, only func(onehtml.Node) bool, seeds, steps int, lazy bool) int {
	chain, whole := []Option{WithLazyBuild(-1)}, []Option{WithLazyBuild(-1)}
	if lazy {
		chain = []Option{WithLazyBuild(0)}
	}
	patched, declined := 0, 0
	reasons := map[string]int{}
	for seed := 0; seed < seeds; seed++ {
		p := patchRand{r: rand.New(rand.NewSource(int64(seed))), only: only}
		doc, err := onehtml.ParseBytes([]byte(page))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := Tree(doc, chain...)
		if err != nil {
			t.Fatal(err)
		}
		for step := 0; step < steps; step++ {
			edits, move := p.randomEdit(doc)
			var nd *onehtml.Document
			var cs *onehtml.ChangeSet
			if move != nil {
				ed := doc.Edit()
				if err := move(ed); err != nil {
					ed.Discard()
					continue
				}
				cs = ed.Commit()
				nd = cs.New
			} else if len(edits) > 0 {
				nd, cs, err = doc.Apply(edits...)
				if err != nil {
					continue
				}
			} else {
				continue
			}
			if cs.Empty() {
				continue
			}
			up, ch, err := tree.UpdateWithChanges(cs, nil)
			if err != nil {
				t.Fatalf("seed %d step %d: %v", seed, step, err)
			}
			fresh, err := Tree(nd, whole...)
			if err != nil {
				t.Fatal(err)
			}
			info := up.UpdateInfo()
			if info.Incremental {
				patched++
			} else {
				declined++
				reasons[info.PatchDeclined]++
			}
			if lazy && step < steps-1 && p.r.Intn(3) != 0 {
				partialLook(up, p.r)
				doc, tree = nd, up
				continue
			}
			if got, want := fullDump(up), fullDump(fresh); got != want {
				t.Fatalf("seed %d step %d (%+v) %s: the updated tree differs from a fresh build\n%s", seed, step, info, csText(cs), firstDiff(got, want))
			}
			want := tree.ChangesTo(fresh, cs)
			if got, w := changesText(ch), changesText(want); got != w {
				t.Fatalf("seed %d step %d (%+v) %s: change records differ from those of two fresh trees\n%s", seed, step, info, csText(cs), firstDiff(got, w))
			}
			if got, w := changedText(ch), changedMinusPositions(tree.Diff(fresh, cs)); got != w {
				t.Fatalf("seed %d step %d (%+v) %s: records differ from the full diff without position-only changes\n%s", seed, step, info, csText(cs), firstDiff(got, w))
			}
			doc, tree = nd, up
		}
	}
	t.Logf("patched %d, built afresh %d", patched, declined)
	var keys []string
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.Logf("  %4d  %s", reasons[k], k)
	}
	if patched < declined/4 {
		t.Errorf("the patch ran for only %d of %d updates", patched, patched+declined)
	}
	return patched
}

func csText(cs *onehtml.ChangeSet) string {
	var b strings.Builder
	for _, ch := range cs.Changes {
		n := ch.Node
		fmt.Fprintf(&b, "[%d %s kind=%b", n.Index(), n.Name(), ch.Kind)
		for _, a := range ch.Attrs {
			fmt.Fprintf(&b, " %s:%q->%q", a.Name, a.Old, a.New)
		}
		if n.Kind() == onehtml.TextNode {
			fmt.Fprintf(&b, " text=%q", n.Data())
		}
		b.WriteString("]")
	}
	return b.String()
}

func firstDiff(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(g) && i < len(w); i++ {
		if g[i] != w[i] {
			lo := max(0, i-2)
			return fmt.Sprintf("line %d:\n got  %s\n want %s\n context:\n%s", i, g[i], w[i], strings.Join(w[lo:i], "\n"))
		}
	}
	return fmt.Sprintf("lengths differ: %d vs %d lines", len(g), len(w))
}

// TestPatchDeclines pins the pages and edits the patch leaves to a fresh
// build, and that the answer is still the fresh tree.
func TestPatchDeclines(t *testing.T) {
	deep := strings.Repeat("<div>", 300) + "<p id=t>x</p>" + strings.Repeat("</div>", 300)
	cases := []struct{ name, page, want string }{
		{"owns", `<div id=o aria-owns=t></div><p id=t>x</p>`, "aria-owns"},
		{"deep", deep, ""},
	}
	for _, c := range cases {
		doc, _ := onehtml.ParseBytes([]byte(c.page))
		tree, err := Tree(doc)
		if err != nil {
			t.Fatal(err)
		}
		el, _ := doc.SelectFirst("#t")
		nd, cs, err := doc.Apply(onehtml.SetAttribute(el, "title", "y"))
		if err != nil {
			t.Fatal(err)
		}
		up, err := tree.Update(cs, nil)
		if err != nil {
			t.Fatal(err)
		}
		info := up.UpdateInfo()
		if c.want != "" && (info.Incremental || !strings.Contains(info.PatchDeclined, c.want)) {
			t.Errorf("%s: want a decline mentioning %q, got %+v", c.name, c.want, info)
		}
		fresh, _ := Tree(nd)
		if got, want := fullDump(up), fullDump(fresh); got != want {
			t.Errorf("%s: tree differs from fresh\n%s", c.name, firstDiff(got, want))
		}
	}
}

// TestPatchedOwnsEqualFresh runs the random edits over a page where one
// element owns two others elsewhere in the document.
func TestPatchedOwnsEqualFresh(t *testing.T) {
	seeds, steps := 300, 12
	if testing.Short() {
		seeds, steps = 60, 8
	}
	page := strings.Replace(patchPage, "<div id=live", `<div id=own1 aria-owns="ow1 ow2"><span>owner</span></div><ul id=ow1><li>o1</li></ul><div id=ow2>owned <b>b</b></div><div id=live`, 1)
	if page == patchPage {
		t.Fatal("the owners were not added")
	}
	if patched := runPatchSeeds(t, page, nil, seeds, steps); patched < seeds*steps/8 {
		t.Errorf("only %d edits were patched on a page with aria-owns", patched)
	}
}

// Removing an element that owns another, or the ancestor of one, gives a tree
// equal to a fresh build: the owned elements go back to their DOM parents.
func TestPatchRemovedOwnerEqualsFresh(t *testing.T) {
	page := `<!doctype html><ul><li>a</li><li><a href=/b id=lb>Beta</a></li></ul><div role=grid><div role=row id=gr1><div role=gridcell>g</div></div><div role=rowgroup><div role=row><div role=gridcell aria-owns="lb gr1">w</div></div></div></div>`
	for _, sel := range []string{"[role=rowgroup]", "[aria-owns]", "#lb", "#gr1"} {
		doc, _ := onehtml.ParseBytes([]byte(page))
		tree, err := Tree(doc, WithLazyBuild(-1))
		if err != nil {
			t.Fatal(err)
		}
		el, _ := doc.SelectFirst(sel)
		nd, cs, err := doc.Apply(onehtml.RemoveNode(el))
		if err != nil {
			t.Fatal(err)
		}
		up, err := tree.Update(cs, nil)
		if err != nil {
			t.Fatal(err)
		}
		fresh, _ := Tree(nd, WithLazyBuild(-1))
		if got, want := fullDump(up), fullDump(fresh); got != want {
			t.Errorf("removing %s (%+v): differs from fresh\n%s", sel, up.UpdateInfo(), firstDiff(got, want))
		}
	}
}
