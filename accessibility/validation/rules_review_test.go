package validation_test

import (
	"context"
	"testing"

	"recursiveai.org/go/onehtml/accessibility/validation"
)

// Examples of the W3C ACT rules the media, judgement and visual rules follow
// (rule ids in the names). A rule that asks a person answers cantTell where
// ACT records passed or failed; the cases state what the library answers.
var judgementCases = []ruleCase{
	// 4b1c6c: frames with identical names show equivalent resources.
	{"4b1c6c same resource", "frame-title-unique", `<iframe title="List" src="/a.html"></iframe><iframe title="List" src="/a.html"></iframe>`, P},
	{"4b1c6c name from aria-label", "frame-title-unique", `<iframe title="List" src="/a.html"></iframe><iframe aria-label="List" src="/a.html"></iframe>`, P},
	{"4b1c6c different resources", "frame-title-unique", `<iframe title="List" src="/a.html"></iframe><iframe title="List" src="/b.html"></iframe>`, C},
	{"4b1c6c relative to base", "frame-title-unique", `<base href="/x/"><iframe title="List" src="a.html"></iframe><iframe title="List" src="/x/a.html"></iframe>`, P},
	{"4b1c6c one frame", "frame-title-unique", `<iframe title="List" src="/a.html"></iframe>`, I},
	{"4b1c6c different names", "frame-title-unique", `<iframe title="One" src="/a.html"></iframe><iframe title="Two" src="/b.html"></iframe>`, I},
	{"4b1c6c aria-hidden frame", "frame-title-unique", `<iframe aria-hidden="true" title="List" src="/a.html"></iframe><iframe title="List" src="/b.html"></iframe>`, I},
	{"4b1c6c no names", "frame-title-unique", `<iframe alt="Some" src="/a.html"></iframe><iframe alt="Some" src="/a.html"></iframe>`, I},
	{"4b1c6c object", "frame-title-unique", `<object title="List" data="/a"></object><object title="List" data="/b"></object>`, I},
	{"4b1c6c display none", "frame-title-unique", `<iframe style="display:none" title="D" src="/a"></iframe><iframe style="display:none" aria-label="D" src="/b"></iframe>`, I},

	// fd3a94: links with the same name and context lead to equivalent resources.
	{"fd3a94 same target", "identical-links-same-context", `<p>See (<a href="/about">About us</a>) and (<a href="/about">About us</a>)</p>`, P},
	{"fd3a94 different targets", "identical-links-same-context", `<p><a href="/a">Contact us</a> <a href="/b">Contact us</a></p>`, C},
	{"fd3a94 svg link", "identical-links-same-context", `<p><a href="https://x.example/">ACT rules</a> <svg viewBox="0 0 9 9"><a href="https://x.example/" aria-label="ACT rules"><circle r="3"/></a></svg></p>`, P},
	{"fd3a94 no href is never the same", "identical-links-same-context", `<p><span role="link" tabindex="0">My university</span> <span role="link" tabindex="0">My university</span></p>`, C},
	{"fd3a94 different contexts", "identical-links-same-context", `<ul><li>One: <a href="/a">Contact us</a></li><li>Two: <a href="/a">Contact us</a></li></ul>`, I},
	{"fd3a94 different names", "identical-links-same-context", `<p><a href="/a">Reach out</a> <a href="/a">Contact us</a></p>`, I},
	{"fd3a94 a without href is not a link", "identical-links-same-context", `<a>Link text</a> <area aria-label="Link text">`, I},

	// b49b2e: headings describe their sections.
	{"b49b2e h1", "heading-descriptive", `<h1>Opening Hours</h1><p>Open 10 to 16</p>`, C},
	{"b49b2e role heading", "heading-descriptive", `<span role="heading" aria-level="1">Opening Hours</span>`, C},
	{"b49b2e image name", "heading-descriptive", `<h1><img src="a.png" alt="Opening hours"></h1>`, C},
	{"b49b2e aria-hidden is still drawn", "heading-descriptive", `<h1 aria-hidden="true">Opening Hours</h1>`, C},
	{"b49b2e no heading", "heading-descriptive", `<p>We are open</p>`, I},
	{"b49b2e display none", "heading-descriptive", `<h1 style="display:none">Hours</h1>`, I},
	{"b49b2e empty", "heading-descriptive", `<h1></h1>`, I},
	{"b49b2e empty role heading", "heading-descriptive", `<p role="heading" aria-level="1"></p>`, I},

	// e88epe: a picture the tree leaves out is decoration.
	{"e88epe empty alt", "image-decorative", `<img src="a.jpg" alt="">`, C},
	{"e88epe aria-hidden", "image-decorative", `<img src="a.jpg" aria-hidden="true" alt="W3C logo">`, C},
	{"e88epe role none", "image-decorative", `<img src="a.jpg" role="none" alt="ignore me">`, C},
	{"e88epe unnamed svg", "image-decorative", `<svg height="20"><polygon points="1,1 5,9 9,3"/></svg>`, C},
	{"e88epe unnamed canvas", "image-decorative", `<canvas width="20" height="20"></canvas>`, C},
	{"e88epe alt text", "image-decorative", `<img src="a.png" alt="W3C">`, I},
	{"e88epe display none", "image-decorative", `<img src="a.png" style="display:none" alt="">`, I},
	{"e88epe svg in named link", "image-decorative", `<a href="/x" aria-label="SVG star"><svg height="20"><polygon points="1,1 5,9 9,3"/></svg></a>`, I},
	{"e88epe named svg", "image-decorative", `<svg role="img" aria-label="Logo"><path d="M0 0"/></svg>`, I},
	{"e88epe named canvas", "image-decorative", `<canvas role="img" aria-label="Chart"></canvas>`, I},
	{"e88epe background is not an img", "image-decorative", `<div style="width:9px;height:9px;background:url(a.jpg)"></div>`, I},

	// 0va7u6: pictures hold no text.
	{"0va7u6 img", "image-of-text", `<img src="a.jpg" alt="fireworks">`, C},
	{"0va7u6 image input", "image-of-text", `<input type="image" src="a.svg" alt="New file">`, C},
	{"0va7u6 svg image", "image-of-text", `<svg width="20" height="20"><image href="a.jpg" width="9" height="9"></image></svg>`, C},
	{"0va7u6 object", "image-of-text", `<object data="a.jpg" title="Times Square"></object>`, C},
	{"0va7u6 background", "image-of-text", `<div style="background-image:url(a.png);width:9px;height:9px"></div>`, C},
	{"0va7u6 empty alt", "image-of-text", `<img src="a.jpg" alt=""><p>Welcome</p>`, C},
	{"0va7u6 hidden object", "image-of-text", `<object data="a.jpg" style="display:none"></object>`, I},
	{"0va7u6 svg text", "image-of-text", `<svg><text x="1" y="2">My cat</text></svg>`, I},
	{"0va7u6 object without data", "image-of-text", `<object date="a.jpg"></object>`, I},

	// cc0f0a: field labels are descriptive.
	{"cc0f0a wrapping label", "label-descriptive", `<label>First name:<input id="f" type="text"></label>`, C},
	{"cc0f0a for label", "label-descriptive", `<label for="f">First name:</label><input id="f" type="text">`, C},
	{"cc0f0a labelledby", "label-descriptive", `<p id="l">First name:</p><input aria-labelledby="l" type="text">`, C},
	{"cc0f0a aria-hidden label", "label-descriptive", `<p id="l" aria-hidden="true">First name:</p><input aria-labelledby="l" type="text">`, C},
	{"cc0f0a hidden label", "label-descriptive", `<span id="s" style="display:none">Search</span><input type="text" aria-labelledby="s">`, I},
	{"cc0f0a label for non-field", "label-descriptive", `<label for="f">First name:</label><p id="f"></p>`, I},
	{"cc0f0a presentational field", "label-descriptive", `<label>Name <input disabled role="none"></label>`, I},

	// 2ee8b8: the visible label is part of the accessible name.
	{"2ee8b8 same text", "label-content-name-mismatch", `<a href="/" aria-label="ACT rules">ACT rules</a>`, P},
	{"2ee8b8 spaces", "label-content-name-mismatch", `<a href="/" aria-label=" ACT rules ">ACT rules</a>`, P},
	{"2ee8b8 case", "label-content-name-mismatch", `<a href="/" aria-label="act rules">ACT rules</a>`, P},
	{"2ee8b8 contained", "label-content-name-mismatch", `<button aria-label="Next Page in the list">Next Page</button>`, P},
	{"2ee8b8 single character", "label-content-name-mismatch", `<button aria-label="close">X</button>`, P},
	{"2ee8b8 different", "label-content-name-mismatch", `<a href="/" aria-label="WCAG">ACT rules</a>`, F},
	{"2ee8b8 not contained", "label-content-name-mismatch", `<button aria-label="the full">The full label</button>`, F},
	{"2ee8b8 words for symbols", "label-content-name-mismatch", `<a href="/" aria-label="Proof of two multiplied by two is four">Proof of 2&times;2=4</a>`, F},
	{"2ee8b8 icon font needs layout", "label-content-name-mismatch", `<style>button{font-family:'Material Icons'}</style><button aria-label="Find">search</button>`, C},
	{"2ee8b8 role without name from content", "label-content-name-mismatch", `<nav aria-label="main nav">W3C navigation</nav>`, I},
	{"2ee8b8 input", "label-content-name-mismatch", `<div>E-mail</div><input type="email" aria-label="E-mail" value="Contact">`, I},
	{"2ee8b8 tooltip", "label-content-name-mismatch", `<div role="tooltip" aria-label="OK">Next</div>`, I},
	{"2ee8b8 image only", "label-content-name-mismatch", `<a href="/" aria-label="W3C homepage"><img src="a.png" alt="w3c logo"></a>`, I},

	// b33eff: the page is not locked to one orientation.
	{"b33eff full turn", "css-orientation-lock", `<style>@media (orientation: portrait) { html { transform: rotateZ(1turn); } }</style><main>x</main>`, P},
	{"b33eff matrix identity", "css-orientation-lock", `<style>@media (orientation: portrait) { html { transform: matrix(1, -1.22465e-15, 1.22465e-15, 1, 0, 0); } }</style>x`, P},
	{"b33eff quarter turn", "css-orientation-lock", `<style>@media (orientation: portrait) { html { transform: rotate(1.5708rad); } }</style>x`, F},
	{"b33eff matrix3d", "css-orientation-lock", `<style>@media (orientation: landscape) { body { transform: matrix3d(0, -1, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1); } }</style>x`, F},
	{"b33eff base plus quarter", "css-orientation-lock", `<style>body { transform: rotate(2.5deg); } @media (orientation: landscape) { body { transform: rotate(92.5deg); } }</style>x`, F},
	{"b33eff no styles", "css-orientation-lock", `<p>no styles</p>`, I},
	{"b33eff no orientation", "css-orientation-lock", `<style>html { font-size: 22px; }</style>x`, I},
	{"b33eff hidden", "css-orientation-lock", `<style>@media (orientation: landscape) { body { transform: rotate(90deg); } }</style><body style="display:none">x`, I},
	{"b33eff same in both", "css-orientation-lock", `<style>body { transform: rotate(90deg); } @media (orientation: portrait) { p { color: red } }</style>x`, I},
	{"b33eff translate", "css-orientation-lock", `<style>@media (orientation: portrait) { body { transform: translateX(100px); } }</style>x`, I},
	{"b33eff rotate property", "css-orientation-lock", `<style>@media (orientation: portrait) { body { rotate: 90deg; } }</style>x`, F},

	// oj04fd: elements in the focus order show a focus indicator.
	{"oj04fd default ring", "focus-visible-indicator", `<a href="/">ACT rules</a><button>Dummy</button>`, P},
	{"oj04fd tabindex span", "focus-visible-indicator", `<span tabindex="0">Act rules</span><button>Dummy</button>`, P},
	{"oj04fd outline removed", "focus-visible-indicator", `<style>.n:focus { outline: none }</style><a class="n" href="/">A</a><button class="n">B</button>`, F},
	{"oj04fd focus-visible rule", "focus-visible-indicator", `<style>.n { outline: none } .n:focus-visible { outline: 2px solid blue }</style><a class="n" href="/">A</a><button class="n">B</button>`, P},
	{"oj04fd indicator on a neighbour", "focus-visible-indicator", `<style>a { outline: none } a:focus + span { border: 2px solid blue }</style><a href="/">A</a><span>x</span><button>B</button>`, P},
	{"oj04fd script may draw one", "focus-visible-indicator", `<style>a,button { outline: none }</style><a href="/" onfocus="x()">A</a><button onblur="y()">B</button>`, C},
	{"oj04fd one element", "focus-visible-indicator", `<a href="/">ACT rules</a>`, I},
	{"oj04fd none", "focus-visible-indicator", `<span>ACT rules</span>`, I},
	{"oj04fd negative tabindex", "focus-visible-indicator", `<a tabindex="-1" href="/">A</a><a tabindex="-1" href="/b">B</a>`, I},
	{"oj04fd only one in order", "focus-visible-indicator", `<a href="/">A</a><a tabindex="-1" href="/b">B</a>`, I},

	// 0ssw9k: scrollable content can be reached with the keyboard.
	{"0ssw9k tabindex", "scrollable-region-focusable", `<section style="height:100px;overflow:scroll" tabindex="0"><h1>Abstract</h1><p>Text</p></section>`, P},
	{"0ssw9k link inside", "scrollable-region-focusable", `<section style="height:100px;overflow:scroll"><h1><a href="/x">Abstract</a></h1><p>Text</p></section>`, P},
	{"0ssw9k unreachable needs layout", "scrollable-region-focusable", `<section style="height:100px;overflow-y:scroll"><h1>Abstract</h1><p>Text</p></section>`, C},
	{"0ssw9k no overflow", "scrollable-region-focusable", `<section style="height:95px"><h1>Abstract</h1><p>Text</p></section>`, I},
	{"0ssw9k hidden", "scrollable-region-focusable", `<section style="height:95px;overflow:hidden"><p>Text</p></section>`, I},
	{"0ssw9k no content", "scrollable-region-focusable", `<section style="height:20px;overflow-x:scroll"><div style="width:1000px;height:1px"></div></section>`, I},
	{"0ssw9k iframe", "scrollable-region-focusable", `<iframe src="/x" width="500" height="200"></iframe>`, I},

	// Media rules: only a person can say what a recording holds.
	{"eac66b video", "video-caption", `<video controls><source src="a.mp4" type="video/mp4"></video>`, C},
	{"eac66b hidden", "video-caption", `<video src="a.mp4" controls style="display:none"></video>`, I},
	{"eac66b no video", "video-caption", `<audio src="a.mp3" controls></audio>`, I},
	{"2eb176 audio", "audio-caption", `<audio src="a.mp3" controls></audio><p>The audio says: moon.</p>`, C},
	{"2eb176 autoplay", "audio-caption", `<audio src="a.mp3" autoplay></audio>`, C},
	{"2eb176 hidden", "audio-caption", `<audio src="a.mp3" controls style="display:none"></audio>`, I},
	{"2eb176 nothing to play", "audio-caption", `<audio src="a.mp3"></audio>`, I},
	{"c3232f video", "video-only-alternative", `<video controls><source src="s.mp4"><track kind="descriptions" src="d.vtt"></video>`, C},
	{"c3232f hidden", "video-only-alternative", `<video controls style="display:none"><source src="s.mp4"></video>`, I},
	{"ee13b5 video", "video-only-transcript", `<video controls><source src="s.mp4"></video><a href="t.html">Transcript</a>`, C},
	{"ee13b5 hidden", "video-only-transcript", `<video controls style="display:none"></video>`, I},
	{"ac7dc6 video", "video-only-description-track", `<video controls><source src="s.mp4"><track kind="descriptions" src="d.vtt"></video>`, C},
	{"ac7dc6 hidden", "video-only-description-track", `<video controls style="display:none"></video>`, I},
	{"1ea59c video", "video-audio-description", `<video controls><source src="v.mp4"></video>`, C},
	{"1ea59c hidden", "video-audio-description", `<video controls style="display:none"></video>`, I},
	{"1a02b0 video", "video-transcript", `<video controls><source src="v.mp4"></video><a href="t.html">Transcript</a>`, C},
	{"1a02b0 hidden", "video-transcript", `<video controls style="display:none"></video>`, I},
	{"aaa1bf autoplay audio", "autoplay-audio-duration", `<audio src="a.mp3" autoplay controls></audio>`, C},
	{"aaa1bf autoplay video", "autoplay-audio-duration", `<video autoplay><source src="v.mp4"></video>`, C},
	{"aaa1bf muted", "autoplay-audio-duration", `<video autoplay muted><source src="v.mp4"></video>`, I},
	{"aaa1bf controls only", "autoplay-audio-duration", `<audio src="a.mp3" controls></audio>`, I},
}

func TestJudgementRules(t *testing.T) {
	for _, c := range judgementCases {
		t.Run(c.name, func(t *testing.T) {
			if got := outcome(t, c.rule, c.html); got != c.want {
				t.Errorf("%s on %s: got %s, want %s", c.rule, c.html, got, c.want)
			}
		})
	}
}

// ACT 0ssw9k: a region that is not reachable names the facts that would
// settle whether it scrolls.
func TestScrollableNeedsRender(t *testing.T) {
	c, err := validation.New(validation.WithRuleIDs("scrollable-region-focusable"))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := c.Check(context.Background(), parse(t, `<section style="height:9px;overflow:auto">Some text</section>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rep.Results {
		if r.Outcome == validation.CantTell && r.NeedsRender && len(r.FactsMissing) == 2 {
			return
		}
	}
	t.Fatalf("no needs-render result: %+v", rep.Results)
}

// ACT 4b1c6c: a resource shared by identically named frames passes, and the
// result names the frame.
func TestFrameResultsTargetFrames(t *testing.T) {
	c, err := validation.New(validation.WithRuleIDs("frame-title-unique"))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := c.Check(context.Background(), parse(t, `<iframe title="A" src="/x"></iframe><iframe title="a" src="/y"></iframe>`))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, r := range rep.Results {
		if r.Outcome == validation.CantTell && r.Target.Name() == "iframe" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("got %d frame results, want 2 (names compare without regard to case): %+v", n, rep.Results)
	}
}
