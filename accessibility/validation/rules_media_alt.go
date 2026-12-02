package validation

import "recursiveai.org/go/onehtml"

// Rules about the alternatives a recording needs and about audio that starts
// by itself. What a recording contains cannot be read from markup, so the
// rules find the audio and video elements a question applies to and ask a
// person; they never fail. The one thing markup can settle is that native
// controls exist (the autoplay rules).

func init() {
	autoplay := func(id, act, desc string) {
		register(spec{id: id, act: act, crit: "1.4.2", impact: Serious, tags: "cat.time-and-media", needs: NeedsPerson,
			desc:  desc,
			help:  "Let people pause or stop the sound with native controls, or do not start it by itself.",
			noFix: "whether to remove autoplay, mute or add controls depends on the content"},
			func(p *Page, r *Reporter) { autoplayRule(p, r) })
	}
	autoplay("autoplay-audio-control", "4c31df", "A media element that plays sound automatically has a way to pause or stop it.")
	register(spec{id: "no-autoplay-audio", act: "80f0bf", axe: true, crit: "1.4.2", impact: Moderate, tags: "cat.time-and-media",
		needs: NeedsPerson, desc: "A media element does not play sound automatically for more than three seconds, or can be paused.",
		help: "Do not start sound by itself, or give controls to stop it.", noFix: "whether to remove autoplay, mute or add controls depends on the content"},
		func(p *Page, r *Reporter) { autoplayRule(p, r) })

	askAbout := func(id, act, crit string, imp Impact, desc, help string, match func(p *Page, n onehtml.Node) bool, msg string) {
		register(spec{id: id, act: act, crit: crit, impact: imp, tags: "cat.time-and-media", needs: NeedsPerson,
			desc: desc, help: help, noFix: "a text or media alternative is content"},
			func(p *Page, r *Reporter) {
				for _, n := range p.ElementList() {
					if match(p, n) {
						r.CantTell(n, msg)
					}
				}
			})
	}
	video := func(p *Page, n onehtml.Node) bool { return n.Is("video") && p.Rendered(n) && !p.VisibilityHidden(n) }
	askAbout("video-captions", "f51b46", "1.2.2", Serious,
		"A video with sound has captions for what is said and heard.",
		"Add captions, or another text alternative for the sound.",
		video, "Check that the sound of this video is captioned.")
	askAbout("video-strict-alternative", "1ec09b", "1.2.8", Minor,
		"A video has a text or media alternative that covers its visuals and sound.",
		"Provide a full text alternative or a media alternative next to the video.",
		video, "Check that an alternative covers all the visual content of this video.")
	askAbout("video-visual-alternative", "c5a4ea", "1.2.3 1.2.5", Moderate,
		"A video has an audio description, a description track or a media alternative for its visuals.",
		"Provide an audio description or a text alternative for what the video shows.",
		video, "Check that the visual content of this video has an alternative.")
	askAbout("video-media-alternative", "ab4d13", "1.2.3 1.2.5", Moderate,
		"A video is itself a media alternative for text that is on the page.",
		"Say on the page that the video presents the same information as the text.",
		video, "Check that this video is a media alternative for text on the page.")
	askAbout("video-only-media-alternative", "fd26cf", "1.2.1", Serious,
		"A video without sound is a media alternative for text on the page.",
		"Provide an alternative for the video, such as a description in text.",
		video, "Check that this silent video is a media alternative for text on the page.")
	askAbout("video-only-audio-track", "d7ba54", "1.2.1", Serious,
		"A video without sound has an audio track that presents what it shows.",
		"Provide an audio track that describes the video.",
		video, "Check that an audio track presents the content of this silent video.")
	askAbout("video-description-track", "f196ce", "1.2.5", Moderate,
		"The description track of a video describes its visuals.",
		"Make the track of kind descriptions describe what the video shows.",
		func(p *Page, n onehtml.Node) bool { return video(p, n) && hasTrack(n, "descriptions") },
		"Check that the description track covers the visual content of this video.")
	askAbout("audio-alternative", "e7aa44", "1.2.1", Serious,
		"Audio has a text alternative that presents the same information.",
		"Provide a transcript or other text alternative for the audio.",
		func(p *Page, n onehtml.Node) bool {
			if !n.Is("audio") {
				return false
			}
			if _, ok := n.Get("autoplay"); ok {
				return true
			}
			_, ctl := n.Get("controls")
			return ctl && p.Rendered(n) && !p.VisibilityHidden(n)
		}, "Check that the audio has a text alternative.")
}

// autoplayRule judges audio and video that start playing by themselves and
// are not muted. Native controls let a person pause the sound; any other
// control is script or markup the library cannot recognise as one.
func autoplayRule(p *Page, r *Reporter) {
	for _, n := range p.ElementList() {
		if !(n.Is("audio") || n.Is("video")) {
			continue
		}
		if _, ok := n.Get("autoplay"); !ok {
			continue
		}
		if _, muted := n.Get("muted"); muted {
			continue
		}
		if _, ctl := n.Get("controls"); ctl {
			r.Passed(n, "The element has native controls.")
		} else {
			r.CantTell(n, "The element plays by itself without native controls; check for another way to stop it.")
		}
	}
}

// hasTrack reports whether a media element has a track child of the kind.
func hasTrack(n onehtml.Node, kind string) bool {
	for c := range n.Children() {
		if c.Is("track") {
			if k, _ := c.Get("kind"); eqFold(trim(k), kind) {
				return true
			}
		}
	}
	return false
}
