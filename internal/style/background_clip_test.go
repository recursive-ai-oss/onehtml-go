package style

import "testing"

// The background shorthand takes text and border-area as the clip, in any
// order beside the origin box (Backgrounds 4, the background shorthand). A
// clip-only value with no <visual-box> sets the origin to border-box; a lone
// <visual-box> sets both.
func TestBackgroundShorthandClip(t *testing.T) {
	runRows(t, []row{
		{"background: red text", "background-clip", "text", "lone text sets the clip"},
		{"background: red text", "background-origin", "border-box", "lone text sets the origin to border-box"},
		{"background: red text", "background-color", "rgb(255, 0, 0)", "the colour survives"},
		{"background: border-area red", "background-clip", "border-area", "lone border-area sets the clip"},
		{"background: border-area red", "background-origin", "border-box", "lone border-area sets the origin to border-box"},
		{"background: content-box text", "background-origin", "content-box", "origin then text clip"},
		{"background: content-box text", "background-clip", "text", "origin then text clip"},
		{"background: padding-box border-area", "background-clip", "border-area", "origin then border-area clip"},
		{"background: content-box", "background-clip", "content-box", "lone visual-box sets both"},
		{"background: content-box", "background-origin", "content-box", "lone visual-box sets both"},
		{"background: linear-gradient(red, blue) border-box, linear-gradient(green, yellow) text", "background-clip", "border-box, text", "layers as written"},
		{"background: url(a.png), text blue", "background-clip", "border-box, text", "per layer"},
		// Invalid: a layer takes at most two boxes and one clip-only value.
		{"background: text content-box", "background-origin", "content-box", "any order"},
		{"background: text content-box", "background-clip", "text", "any order"},
		{"background: text border-area red", "background-color", "rgba(0, 0, 0, 0)", "two clip-only values"},
		{"background: text text red", "background-color", "rgba(0, 0, 0, 0)", "text twice"},
		{"background: content-box padding-box text red", "background-color", "rgba(0, 0, 0, 0)", "two boxes and text"},
		{"background: red text; background-clip: text", "background-clip", "text", "longhand still accepts text"},
	})
}

// With text-orientation: upright in a vertical mode the used direction is ltr,
// so logical properties map as for ltr (Writing Modes 4, section 5.1).
func TestLogicalUprightDirection(t *testing.T) {
	runRows(t, []row{
		{"writing-mode:vertical-rl;direction:rtl;margin-inline-start:7px", "margin-bottom", "7px", "plain vertical rtl"},
		{"writing-mode:vertical-rl;direction:rtl;text-orientation:upright;margin-inline-start:7px", "margin-top", "7px", "upright: ltr"},
		{"writing-mode:vertical-lr;direction:rtl;text-orientation:upright;border-inline-end-width:2px;border-inline-end-style:solid", "border-bottom-width", "2px", "upright: ltr, lr"},
		{"direction:rtl;text-orientation:upright;margin-inline-start:7px", "margin-right", "7px", "horizontal mode keeps its direction"},
		{"writing-mode:sideways-lr;direction:rtl;text-orientation:upright;margin-inline-start:7px", "margin-top", "7px", "sideways-lr ignores text-orientation"},
		{"writing-mode:sideways-rl;direction:rtl;text-orientation:upright;margin-inline-start:7px", "margin-bottom", "7px", "sideways-rl ignores text-orientation"},
		{"writing-mode:vertical-rl;direction:rtl;text-orientation:sideways;margin-inline-start:7px", "margin-bottom", "7px", "sideways keeps its direction"},
		{"writing-mode:vertical-rl;direction:rtl;text-orientation:upright;text-orientation:mixed;margin-inline-start:7px", "margin-bottom", "7px", "later value wins"},
	})
	// Children inherit the computed direction, not the used one.
	s := styleOf("writing-mode:vertical-rl;direction:rtl;text-orientation:upright", "text-orientation:mixed;margin-inline-start:7px")
	if got := s.Get("margin-bottom"); got != "7px" {
		t.Errorf("child margin-bottom = %q: rtl inherited, orientation mixed", got)
	}
	s = styleOf("writing-mode:vertical-rl;direction:rtl;text-orientation:upright", "margin-inline-start:7px")
	if got := s.Get("margin-top"); got != "7px" {
		t.Errorf("inheriting child margin-top = %q: upright inherited", got)
	}
}

func TestBackgroundClipLonghandKeywords(t *testing.T) {
	runRows(t, []row{
		{"background-clip: border-area", "background-clip", "border-area", "border-area"},
		{"background-clip: text", "background-clip", "text", "text"},
	})
}
