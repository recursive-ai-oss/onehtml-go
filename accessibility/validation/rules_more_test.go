package validation_test

import (
	"context"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml/accessibility/validation"
)

// Examples of the W3C ACT rules (the rule id leads each name) for the rules
// that read tables, ARIA structure, links, frames and media.
var moreRuleCases = []ruleCase{
	// d0f69e: table header cell has assigned cells.
	{"d0f69e passed 1", "th-has-data-cells", `<table><tr><th>Time</th></tr><tr><td>05:41</td></tr></table>`, P},
	{"d0f69e passed 2", "th-has-data-cells", `<div role="table"><div role="rowgroup"><div role="row"><span role="columnheader">Month</span></div></div><div role="rowgroup"><div role="row"><span role="cell">July</span></div></div></div>`, P},
	{"d0f69e passed 3 colspan", "th-has-data-cells", `<table><thead><tr><th>Projects</th><th>Exams</th></tr></thead><tbody><tr><td colspan="2">15%</td></tr></tbody></table>`, P},
	{"d0f69e passed 5 headers", "th-has-data-cells", `<table><tr><th id="col1">Cities</th><th id="col2">Count</th></tr><tr><td>Paris</td></tr><tr><td headers="col2">1</td></tr></table>`, P},
	{"d0f69e passed 6 row headers", "th-has-data-cells", `<table><tr><th>Day</th><th>Morning</th></tr><tr><th>Mon-Fri</th><td>8-12</td></tr><tr><th>Sat-Sun</th><td>10-14</td></tr></table>`, P},
	{"d0f69e failed 1", "th-has-data-cells", `<table><thead><tr><th>Rate</th><th>Value</th></tr></thead><tbody><tr><td>15%</td></tr></tbody></table>`, F},
	{"d0f69e failed 2 headers", "th-has-data-cells", `<table><tr><th id="col1">Country</th><th id="col2">Starting with a Z</th></tr><tr><td>Zambia</td><td headers="col1">Zimbabwe</td></tr></table>`, F},
	{"d0f69e failed 3 grid", "th-has-data-cells", `<div role="grid"><div role="row"><div role="columnheader">Room</div><div role="columnheader">Occupant</div></div><div role="row"><div role="gridcell">1A</div></div></div>`, F},
	{"d0f69e inapplicable no header", "th-has-data-cells", `<table><tr><td>12:00</td></tr></table>`, I},
	{"d0f69e inapplicable role cell", "th-has-data-cells", `<table><tr><th role="cell">A</th></tr><tr><td>B</td></tr></table>`, I},
	{"d0f69e inapplicable hidden", "th-has-data-cells", `<table><tr><th style="display: none;">Org</th></tr><tr><td>W3C</td></tr></table>`, I},
	{"d0f69e inapplicable aria-hidden", "th-has-data-cells", `<table><tr><th aria-hidden="true">Org</th></tr><tr><td>W3C</td></tr></table>`, I},
	{"d0f69e inapplicable presentation", "th-has-data-cells", `<table role="presentation"><tr><th>Time</th></tr><tr><td>12:00</td></tr></table>`, I},
	{"d0f69e rowspan reaches the row", "th-has-data-cells", `<table><tr><th rowspan="2" scope="row">A</th><td>1</td></tr><tr><td>2</td></tr></table>`, P},
	{"d0f69e rowspan 0 to the end", "th-has-data-cells", `<table><tr><td rowspan="0">x</td><th>H</th></tr><tr><td>1</td></tr></table>`, F},

	// bc4a75: required owned elements.
	{"bc4a75 passed list", "aria-required-children", `<div role="list"><span role="listitem">1</span><span role="listitem">2</span></div>`, P},
	{"bc4a75 passed grid", "aria-required-children", `<table role="grid"><tr role="row"><td role="cell">1</td></tr></table>`, P},
	{"bc4a75 passed menu", "aria-required-children", `<div role="menu"><li role="none"></li><li role="menuitem">1</li><div role="menuitemradio" aria-checked="false">2</div></div>`, P},
	{"bc4a75 passed owns", "aria-required-children", `<div role="list" aria-owns="id1"></div><div id="id1" role="listitem">1</div>`, P},
	{"bc4a75 passed group", "aria-required-children", `<div role="menu"><div role="group"><span role="menuitem">1</span><div role="group"><span role="menuitem">2</span></div></div></div>`, P},
	{"bc4a75 failed empty item", "aria-required-children", `<div role="list"><span>Item 1</span></div>`, F},
	{"bc4a75 failed wrong role", "aria-required-children", `<ol role="tablist"><li role="listitem">1</li></ol>`, F},
	{"bc4a75 failed extra child", "aria-required-children", `<div role="list"><li>1</li><span role="link">2</span></div>`, F},
	{"bc4a75 failed owned tab", "aria-required-children", `<div role="list" aria-owns="id2"></div><div id="id2" role="tab">Tab 1</div>`, F},
	{"bc4a75 failed group tabs", "aria-required-children", `<div role="list"><div role="group"><span role="tab">1</span></div></div>`, F},
	{"bc4a75 failed nested treeitem", "aria-required-children", `<div role="menu"><div role="group"><span role="menuitem">1</span><div role="group"><span role="treeitem">2</span></div></div></div>`, F},
	{"bc4a75 inapplicable hidden", "aria-required-children", `<div role="list" aria-hidden="true"></div>`, I},
	{"bc4a75 inapplicable native", "aria-required-children", `<ul><li>1</li></ul>`, I},
	{"bc4a75 inapplicable busy", "aria-required-children", `<ul role="menu" aria-busy="true">Loading</ul>`, I},
	{"bc4a75 inapplicable combobox", "aria-required-children", `<label for="c">C</label><input role="combobox" aria-expanded="false" id="c">`, I},

	// ff89c9: required context role.
	{"ff89c9 passed list", "aria-required-parent", `<div role="list"><div role="listitem">1</div></div>`, P},
	{"ff89c9 passed native ul", "aria-required-parent", `<ul><div role="listitem">1</div></ul>`, P},
	{"ff89c9 passed presentation", "aria-required-parent", `<div role="list"><div role="presentation"><div role="listitem">1</div></div></div>`, P},
	{"ff89c9 passed owns", "aria-required-parent", `<div role="list" aria-owns="i"></div><div id="i" role="listitem">1</div>`, P},
	{"ff89c9 passed owned through navigation", "aria-required-parent", `<div role="list" aria-owns="i"><div role="navigation"><div id="i" role="listitem">1</div></div></div>`, P},
	{"ff89c9 failed alone", "aria-required-parent", `<div role="listitem">1</div>`, F},
	{"ff89c9 failed tabpanel", "aria-required-parent", `<div role="list"><div role="tabpanel"><div role="listitem">1</div></div></div>`, F},
	{"ff89c9 failed live region", "aria-required-parent", `<div role="list"><div aria-live="polite"><div role="listitem">1</div></div></div>`, F},
	{"ff89c9 inapplicable hidden", "aria-required-parent", `<div role="listitem" style="display:none;">1</div>`, I},
	{"ff89c9 inapplicable native", "aria-required-parent", `<ul><li>1</li></ul>`, I},
	{"ff89c9 inapplicable same role", "aria-required-parent", `<ul><li role="listitem">1</li></ul>`, I},
	{"ff89c9 inapplicable invalid role", "aria-required-parent", `<div role="header" aria-level="1">Hello</div>`, I},

	// b20e66, 5effbb, aizyf1: links.
	{"b20e66 passed same target", "identical-links-same-purpose", `<a href="/a.html">Contact us</a><a href="/a.html">Contact us</a>`, P},
	{"b20e66 same target, fragment apart", "identical-links-same-purpose", `<a href="/a.html#x">Contact us</a><a href="/a.html">Contact us</a>`, P},
	{"b20e66 different targets", "identical-links-same-purpose", `<a href="/a.html">Contact us</a><a href="/b.html">Contact us</a>`, C},
	{"b20e66 script links", "identical-links-same-purpose", `<span role="link" tabindex="0" onclick="x()">Link</span><span role="link" tabindex="0" onclick="y()">Link</span>`, C},
	{"b20e66 base element", "identical-links-same-purpose", `<base href="https://example.org/x/"><a href="a.html">Go</a><a href="https://example.org/x/a.html">Go</a>`, P},
	{"b20e66 inapplicable no href", "identical-links-same-purpose", `<a>Link text</a><area aria-label="Link text">`, I},
	{"b20e66 inapplicable other names", "identical-links-same-purpose", `<a href="/a.html">Reach out</a><a href="/a.html">Contact us</a>`, I},
	{"5effbb failed example", "link-in-context-descriptive", `<a href="#desc">More</a><p id="desc">This product.</p>`, C},
	{"5effbb inapplicable button", "link-in-context-descriptive", `<a href="https://www.w3.org/WAI" role="button">Web Accessibility Initiative</a>`, I},
	{"5effbb inapplicable no href", "link-in-context-descriptive", `<a>placeholder</a>`, I},
	{"5effbb inapplicable hidden", "link-in-context-descriptive", `<a href="/x" style="display: none">Checkout</a>`, I},
	{"aizyf1 role link", "link-descriptive", `<span role="link" tabindex="0">See description of the product.</span>`, C},
	{"aizyf1 inapplicable no href", "link-descriptive", `<a>placeholder</a>`, I},

	// qt1vmo: image names.
	{"qt1vmo img", "image-name-descriptive", `<img src="x.png" alt="W3C">`, C},
	{"qt1vmo svg", "image-name-descriptive", `<svg viewBox="0 0 5 5" aria-label="W3C"><path d="M0 0"/></svg>`, C},
	{"qt1vmo canvas", "image-name-descriptive", `<canvas width="72" height="48" aria-label="W3C"></canvas>`, C},
	{"qt1vmo inapplicable empty alt", "image-name-descriptive", `<img src="x.png" alt=""> PDF document`, I},
	{"qt1vmo inapplicable presentation", "image-name-descriptive", `<img src="x.jpg" role="presentation">`, I},
	{"qt1vmo inapplicable hidden", "image-name-descriptive", `<img src="x.png" alt="W3C" style="display:none">`, I},
	{"qt1vmo inapplicable aria-hidden", "image-name-descriptive", `<img aria-hidden="true" src="x.jpg" alt="fireworks">`, I},
	{"qt1vmo inapplicable in link", "image-name-descriptive", `<a href="https://w3.org" aria-label="W3C"><svg height="200" xmlns="http://www.w3.org/2000/svg" aria-label="star"><polygon points="100,10 40,180"/></svg></a>`, I},

	// cf77f2: bypass blocks.
	{"cf77f2 failed", "bypass", `<!DOCTYPE html><html><head><title>t</title></head><body><a href="/c2.html">Read</a><aside id="about">About</aside><div id="main"><strong>Title</strong></div></body></html>`, F},
	{"cf77f2 skip link", "bypass", `<!DOCTYPE html><html><head><title>t</title></head><body><a href="#main">Skip</a><div id="main">x</div></body></html>`, P},
	{"cf77f2 skip link without target", "bypass", `<!DOCTYPE html><html><head><title>t</title></head><body><a href="#nowhere">Skip</a><div id="main">x</div></body></html>`, F},
	{"cf77f2 heading", "bypass", `<!DOCTYPE html><html><head><title>t</title></head><body><nav><a href="/x">x</a></nav><div id="main"><h1>Title</h1></div></body></html>`, P},
	{"cf77f2 main", "bypass", `<!DOCTYPE html><html><head><title>t</title></head><body><nav><a href="/x">x</a></nav><main><p>x</p></main></body></html>`, P},

	// akn7bn: frames with focusable content in the srcdoc.
	{"akn7bn passed no content", "frame-focusable-content", `<iframe tabindex="-1" srcdoc="<h1>Hello world</h1>"></iframe>`, P},
	{"akn7bn passed negative tabindex inside", "frame-focusable-content", `<iframe tabindex="-1" srcdoc="<a href='/' tabindex='-1'>Home</a>"></iframe>`, P},
	{"akn7bn passed hidden frame", "frame-focusable-content", `<iframe tabindex="-1" hidden srcdoc="<a href='/'>Home</a>"></iframe>`, P},
	{"akn7bn failed", "frame-focusable-content", `<iframe tabindex="-1" srcdoc="<a href='/'>Home</a>"></iframe>`, F},
	{"akn7bn inapplicable tabindex 0", "frame-focusable-content", `<iframe tabindex="0" srcdoc="<a href='/'>Home</a>"></iframe>`, I},
	{"akn7bn src is unknown", "frame-focusable-content", `<iframe tabindex="-1" src="/frame.html"></iframe>`, C},

	// link-in-text-block (WCAG 1.4.1; F73).
	{"link-in-text-block plain link", "link-in-text-block", `<style>body{color:#333}a{color:#4a6fa5;text-decoration:none}</style><p>Some words <a href="#x">linked words</a> more words.</p>`, F},
	{"link-in-text-block underline", "link-in-text-block", `<style>body{color:#333}a{color:#4a6fa5;text-decoration:underline}</style><p>Some words <a href="#x">linked words</a> more words.</p>`, P},
	{"link-in-text-block bold", "link-in-text-block", `<style>body{color:#333}a{color:#4a6fa5;text-decoration:none;font-weight:bold}</style><p>Some words <a href="#x">linked words</a> more words.</p>`, P},
	{"link-in-text-block contrast", "link-in-text-block", `<style>body{color:#000}a{color:#dd0000;text-decoration:none}</style><p>Some words <a href="#x">linked words</a> more words.</p>`, P},
	{"link-in-text-block alone in block", "link-in-text-block", `<style>a{text-decoration:none}</style><div><a href="#x">only link</a></div>`, I},
	{"link-in-text-block more link text", "link-in-text-block", `<style>a{text-decoration:none}</style><div>xx <a href="#x">a longer link</a></div>`, I},
	{"link-in-text-block no href", "link-in-text-block", `<style>a{text-decoration:none}</style><p>Some words <a>no href</a> more words.</p>`, I},

	// Media: audio and video that start by themselves, and alternatives.
	{"80f0bf passed controls", "no-autoplay-audio", `<audio src="a.mp3" autoplay controls></audio>`, P},
	{"80f0bf failed example", "no-autoplay-audio", `<audio src="a.mp3" autoplay></audio>`, C},
	{"80f0bf inapplicable muted", "no-autoplay-audio", `<video autoplay muted><source src="v.mp4"></video>`, I},
	{"80f0bf inapplicable no autoplay", "no-autoplay-audio", `<audio src="a.mp3" controls></audio>`, I},
	{"4c31df passed controls", "autoplay-audio-control", `<video autoplay controls><source src="v.mp4"></video>`, P},
	{"4c31df failed example", "autoplay-audio-control", `<video autoplay><source src="v.mp4"></video>`, C},
	{"4c31df inapplicable muted", "autoplay-audio-control", `<video autoplay muted></video>`, I},
	{"e7aa44 audio with controls", "audio-alternative", `<audio src="a.mp3" controls></audio><p>The audio says...</p>`, C},
	{"e7aa44 inapplicable no controls", "audio-alternative", `<audio src="a.mp3"></audio>`, I},
	{"e7aa44 inapplicable no audio", "audio-alternative", `<p>A speech.</p>`, I},
	{"f51b46 video", "video-captions", `<video src="v.mp4" controls></video>`, C},
	{"f51b46 inapplicable hidden", "video-captions", `<video src="v.mp4" controls style="display: none;"></video>`, I},
	{"1ec09b video", "video-strict-alternative", `<video controls><source src="v.mp4"></video>`, C},
	{"1ec09b inapplicable hidden", "video-strict-alternative", `<video controls style="display: none;"></video>`, I},
	{"c5a4ea video", "video-visual-alternative", `<video controls><source src="v.mp4"></video>`, C},
	{"ab4d13 video", "video-media-alternative", `<p>See the video.</p><video src="v.mp4" controls></video>`, C},
	{"ab4d13 inapplicable hidden", "video-media-alternative", `<video src="v.mp4" controls style="display: none;"></video>`, I},
	{"fd26cf video", "video-only-media-alternative", `<video src="v.mp4" controls></video>`, C},
	{"d7ba54 video", "video-only-audio-track", `<video controls><source src="s.mp4"></video><audio controls><source src="d.mp3"></audio>`, C},
	{"f196ce with description track", "video-description-track", `<video controls><source src="v.mp4"><track kind="descriptions" src="d.vtt"></video>`, C},
	{"f196ce inapplicable no track", "video-description-track", `<video controls><source src="v.mp4"></video>`, I},
	{"f196ce inapplicable hidden", "video-description-track", `<video controls style="display: none;"><track kind="descriptions" src="d.vtt"></video>`, I},
}

func TestMoreRules(t *testing.T) {
	for _, c := range moreRuleCases {
		t.Run(c.name, func(t *testing.T) {
			if got := outcome(t, c.rule, c.html); got != c.want {
				t.Errorf("%s: got %v, want %v", c.rule, got, c.want)
			}
		})
	}
}

// The targets of th-has-data-cells are the header cells, one result each.
func TestThHasDataCellsTargets(t *testing.T) {
	c, err := validation.New(validation.WithRuleIDs("th-has-data-cells"))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := c.Check(context.Background(), parse(t, `<table><tr><th id=a>A</th><th id=b>B</th></tr><tr><td>1</td></tr></table>`))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]validation.Outcome{}
	for _, r := range rep.Results {
		if r.Aspect == "axe" {
			continue
		}
		id, _ := r.Target.Get("id")
		got[id] = r.Outcome
	}
	if len(got) != 2 || got["a"] != P || got["b"] != F {
		t.Errorf("results by id: %v", got)
	}
}

// Hostile tables: spans that would need billions of slots, and a deep nest of
// ARIA lists, finish quickly and without panicking.
func TestStructureLimits(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("<table>")
	for i := 0; i < 400; i++ {
		sb.WriteString(`<tr><th colspan=1000 rowspan=65534>h</th><td colspan=1000 rowspan=0>d</td></tr>`)
	}
	sb.WriteString("</table>")
	_ = outcome(t, "th-has-data-cells", sb.String())

	sb.Reset()
	for i := 0; i < 500; i++ {
		sb.WriteString(`<div role="list"><div role="group">`)
	}
	_ = outcome(t, "aria-required-children", sb.String())
	_ = outcome(t, "aria-required-parent", sb.String())
}
