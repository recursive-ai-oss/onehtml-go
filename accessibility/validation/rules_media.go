package validation

import "recursiveai.org/go/onehtml"

// Media rules. Whether a recording has sound, what it shows and whether its
// alternative is right cannot be read from markup, so these rules find the
// audio and video elements a question applies to and ask a person
// (cantTell); they never fail. Each follows the applicability of its ACT rule
// as far as markup decides it: an element that is not drawn (display: none,
// the hidden attribute, visibility: hidden) is not applicable.

func init() {
	const help = "Check the recording against the question and give the alternative the success criterion names."
	reg := func(id, act string, axe bool, crit string, desc string, check func(*Page, *Reporter)) {
		register(spec{id: id, act: act, axe: axe, crit: crit, impact: Critical, needs: NeedsPerson, tags: "cat.time-and-media",
			desc: desc, help: help, noFix: "the alternative for a recording is content"}, check)
	}
	reg("video-caption", "eac66b", true, "1.2.2", "Every video with sound has captions or another alternative for its audio.",
		mediaQuestion("video", "Whether the sound of the video has captions or a text alternative needs a person; "))
	reg("audio-caption", "2eb176 afb423", true, "1.2.1", "Every audio element has a transcript or other text alternative.",
		mediaQuestion("audio", "Whether the audio has a text alternative needs a person; "))
	reg("video-only-alternative", "c3232f", false, "1.2.1", "A video without sound has an alternative for its visuals.",
		mediaQuestion("video", "Whether the visuals of a silent video have a text, description track or audio alternative needs a person; "))
	reg("video-only-transcript", "ee13b5", false, "1.2.1", "A video without sound has a transcript of its visuals.",
		mediaQuestion("video", "Whether a silent video has a transcript needs a person; "))
	reg("video-only-description-track", "ac7dc6", false, "1.2.1", "A video without sound has a description track.",
		mediaQuestion("video", "Whether a silent video has a description track with its visuals needs a person; "))
	reg("video-audio-description", "1ea59c", false, "1.2.5", "A video has audio description for its visuals.",
		mediaQuestion("video", "Whether the visuals of the video are described in its audio needs a person; "))
	reg("video-transcript", "1a02b0", false, "1.2.3 1.2.8", "A video has a transcript of its audio and visuals.",
		mediaQuestion("video", "Whether the video has a transcript of what it says and shows needs a person; "))
	reg("autoplay-audio-duration", "aaa1bf", false, "1.4.2", "Audio that plays automatically does not last more than three seconds.",
		mediaAutoplayDuration)
}

// mediaDrawn reports whether the element takes part in the page: it generates
// a box and is not visibility: hidden.
func mediaDrawn(p *Page, n onehtml.Node) bool {
	return n.Namespace() == onehtml.HTML && p.Rendered(n) && !p.VisibilityHidden(n)
}

// mediaQuestion makes the rule for one element name: every drawn element is a
// question for a person.
func mediaQuestion(name, lead string) func(*Page, *Reporter) {
	return func(p *Page, r *Reporter) {
		for _, n := range p.ElementList() {
			if !n.Is(name) || !mediaDrawn(p, n) {
				continue
			}
			// Audio with no controls and no autoplay has nothing to hear or
			// to start: without script it never plays.
			if name == "audio" && !n.Has("controls") && !n.Has("autoplay") {
				continue
			}
			msg := lead + "the check cannot hear or see the recording."
			if name == "video" {
				msg = lead + mediaTrackNote(n)
			}
			r.CantTell(n, msg)
		}
	}
}

// mediaTrackNote says which text tracks the video declares; the library does
// not fetch them, so what they contain is for a person.
func mediaTrackNote(n onehtml.Node) string {
	var caps, descs bool
	for c := range n.Children() {
		if !c.Is("track") {
			continue
		}
		switch k, _ := c.Get("kind"); lower(trim(k)) {
		case "captions", "subtitles":
			caps = true
		case "descriptions":
			descs = true
		}
	}
	switch {
	case caps && descs:
		return "it declares captions and description tracks, whose content is not read."
	case caps:
		return "it declares a captions track, whose content is not read."
	case descs:
		return "it declares a description track, whose content is not read."
	}
	return "it declares no text track."
}

// mediaAutoplayDuration is ACT aaa1bf: audio or video that starts by itself
// and is not muted. How long its sound lasts is in the media, not the markup.
func mediaAutoplayDuration(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if n.Namespace() != onehtml.HTML || !(n.Is("audio") || n.Is("video")) || !n.Has("autoplay") || n.Has("muted") {
			continue
		}
		r.CantTell(n, "The element plays automatically with sound; whether the sound lasts more than three seconds needs a person.")
	}
}
