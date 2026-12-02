package validation

// Level is a WCAG conformance level.
type Level uint8

const (
	// LevelA is the minimum level.
	LevelA Level = iota + 1
	// LevelAA is the level most regulations cite.
	LevelAA
	// LevelAAA is the highest level.
	LevelAAA
)

// String returns "A", "AA" or "AAA".
func (l Level) String() string { return [...]string{"", "A", "AA", "AAA"}[l&3] }

// Version is a WCAG version, written as 20, 21 or 22.
type Version uint8

// The WCAG versions.
const (
	WCAG20 Version = 20
	WCAG21 Version = 21
	WCAG22 Version = 22
)

// String returns "2.0", "2.1" or "2.2".
func (v Version) String() string { return string('0'+v/10) + "." + string('0'+v%10) }

// Criterion is one WCAG success criterion.
type Criterion struct {
	// Number is the criterion's number, "1.4.3".
	Number string
	// Name is the published short name.
	Name  string
	Level Level
	// Introduced is the first WCAG version with the criterion; Removed is the
	// version that dropped it (0 if none). A criterion belongs to version V
	// when Introduced <= V < Removed.
	Introduced, Removed Version
}

// LevelTag returns the axe-style tag for the criterion's version and level:
// "wcag2a", "wcag2aa", "wcag2aaa", "wcag21a", "wcag22aa" and so on.
func (c Criterion) LevelTag() string {
	v := "2"
	switch c.Introduced {
	case WCAG21:
		v = "21"
	case WCAG22:
		v = "22"
	}
	return "wcag" + v + lower(c.Level.String())
}

// In reports whether the criterion is part of the version.
func (c Criterion) In(v Version) bool {
	return c.Introduced <= v && (c.Removed == 0 || v < c.Removed)
}

// Criteria is the table of success criteria of WCAG 2.0, 2.1 and 2.2 in number
// order: 87 rows, because 4.1.1 Parsing is in 2.0 and 2.1 and was removed in 2.2.
// The data is the W3C's list of success criteria.
func Criteria() []Criterion { return criteria }

// LookupCriterion finds a success criterion by number.
func LookupCriterion(number string) (Criterion, bool) {
	for _, c := range criteria {
		if c.Number == number {
			return c, true
		}
	}
	return Criterion{}, false
}

var criteria = []Criterion{
	{"1.1.1", "Non-text Content", LevelA, WCAG20, 0},
	{"1.2.1", "Audio-only and Video-only (Prerecorded)", LevelA, WCAG20, 0},
	{"1.2.2", "Captions (Prerecorded)", LevelA, WCAG20, 0},
	{"1.2.3", "Audio Description or Media Alternative (Prerecorded)", LevelA, WCAG20, 0},
	{"1.2.4", "Captions (Live)", LevelAA, WCAG20, 0},
	{"1.2.5", "Audio Description (Prerecorded)", LevelAA, WCAG20, 0},
	{"1.2.6", "Sign Language (Prerecorded)", LevelAAA, WCAG20, 0},
	{"1.2.7", "Extended Audio Description (Prerecorded)", LevelAAA, WCAG20, 0},
	{"1.2.8", "Media Alternative (Prerecorded)", LevelAAA, WCAG20, 0},
	{"1.2.9", "Audio-only (Live)", LevelAAA, WCAG20, 0},
	{"1.3.1", "Info and Relationships", LevelA, WCAG20, 0},
	{"1.3.2", "Meaningful Sequence", LevelA, WCAG20, 0},
	{"1.3.3", "Sensory Characteristics", LevelA, WCAG20, 0},
	{"1.3.4", "Orientation", LevelAA, WCAG21, 0},
	{"1.3.5", "Identify Input Purpose", LevelAA, WCAG21, 0},
	{"1.3.6", "Identify Purpose", LevelAAA, WCAG21, 0},
	{"1.4.1", "Use of Color", LevelA, WCAG20, 0},
	{"1.4.2", "Audio Control", LevelA, WCAG20, 0},
	{"1.4.3", "Contrast (Minimum)", LevelAA, WCAG20, 0},
	{"1.4.4", "Resize text", LevelAA, WCAG20, 0},
	{"1.4.5", "Images of Text", LevelAA, WCAG20, 0},
	{"1.4.6", "Contrast (Enhanced)", LevelAAA, WCAG20, 0},
	{"1.4.7", "Low or No Background Audio", LevelAAA, WCAG20, 0},
	{"1.4.8", "Visual Presentation", LevelAAA, WCAG20, 0},
	{"1.4.9", "Images of Text (No Exception)", LevelAAA, WCAG20, 0},
	{"1.4.10", "Reflow", LevelAA, WCAG21, 0},
	{"1.4.11", "Non-text Contrast", LevelAA, WCAG21, 0},
	{"1.4.12", "Text Spacing", LevelAA, WCAG21, 0},
	{"1.4.13", "Content on Hover or Focus", LevelAA, WCAG21, 0},
	{"2.1.1", "Keyboard", LevelA, WCAG20, 0},
	{"2.1.2", "No Keyboard Trap", LevelA, WCAG20, 0},
	{"2.1.3", "Keyboard (No Exception)", LevelAAA, WCAG20, 0},
	{"2.1.4", "Character Key Shortcuts", LevelA, WCAG21, 0},
	{"2.2.1", "Timing Adjustable", LevelA, WCAG20, 0},
	{"2.2.2", "Pause, Stop, Hide", LevelA, WCAG20, 0},
	{"2.2.3", "No Timing", LevelAAA, WCAG20, 0},
	{"2.2.4", "Interruptions", LevelAAA, WCAG20, 0},
	{"2.2.5", "Re-authenticating", LevelAAA, WCAG20, 0},
	{"2.2.6", "Timeouts", LevelAAA, WCAG21, 0},
	{"2.3.1", "Three Flashes or Below Threshold", LevelA, WCAG20, 0},
	{"2.3.2", "Three Flashes", LevelAAA, WCAG20, 0},
	{"2.3.3", "Animation from Interactions", LevelAAA, WCAG21, 0},
	{"2.4.1", "Bypass Blocks", LevelA, WCAG20, 0},
	{"2.4.2", "Page Titled", LevelA, WCAG20, 0},
	{"2.4.3", "Focus Order", LevelA, WCAG20, 0},
	{"2.4.4", "Link Purpose (In Context)", LevelA, WCAG20, 0},
	{"2.4.5", "Multiple Ways", LevelAA, WCAG20, 0},
	{"2.4.6", "Headings and Labels", LevelAA, WCAG20, 0},
	{"2.4.7", "Focus Visible", LevelAA, WCAG20, 0},
	{"2.4.8", "Location", LevelAAA, WCAG20, 0},
	{"2.4.9", "Link Purpose (Link Only)", LevelAAA, WCAG20, 0},
	{"2.4.10", "Section Headings", LevelAAA, WCAG20, 0},
	{"2.4.11", "Focus Not Obscured (Minimum)", LevelAA, WCAG22, 0},
	{"2.4.12", "Focus Not Obscured (Enhanced)", LevelAAA, WCAG22, 0},
	{"2.4.13", "Focus Appearance", LevelAAA, WCAG22, 0},
	{"2.5.1", "Pointer Gestures", LevelA, WCAG21, 0},
	{"2.5.2", "Pointer Cancellation", LevelA, WCAG21, 0},
	{"2.5.3", "Label in Name", LevelA, WCAG21, 0},
	{"2.5.4", "Motion Actuation", LevelA, WCAG21, 0},
	{"2.5.5", "Target Size (Enhanced)", LevelAAA, WCAG21, 0},
	{"2.5.6", "Concurrent Input Mechanisms", LevelAAA, WCAG21, 0},
	{"2.5.7", "Dragging Movements", LevelAA, WCAG22, 0},
	{"2.5.8", "Target Size (Minimum)", LevelAA, WCAG22, 0},
	{"3.1.1", "Language of Page", LevelA, WCAG20, 0},
	{"3.1.2", "Language of Parts", LevelAA, WCAG20, 0},
	{"3.1.3", "Unusual Words", LevelAAA, WCAG20, 0},
	{"3.1.4", "Abbreviations", LevelAAA, WCAG20, 0},
	{"3.1.5", "Reading Level", LevelAAA, WCAG20, 0},
	{"3.1.6", "Pronunciation", LevelAAA, WCAG20, 0},
	{"3.2.1", "On Focus", LevelA, WCAG20, 0},
	{"3.2.2", "On Input", LevelA, WCAG20, 0},
	{"3.2.3", "Consistent Navigation", LevelAA, WCAG20, 0},
	{"3.2.4", "Consistent Identification", LevelAA, WCAG20, 0},
	{"3.2.5", "Change on Request", LevelAAA, WCAG20, 0},
	{"3.2.6", "Consistent Help", LevelA, WCAG22, 0},
	{"3.3.1", "Error Identification", LevelA, WCAG20, 0},
	{"3.3.2", "Labels or Instructions", LevelA, WCAG20, 0},
	{"3.3.3", "Error Suggestion", LevelAA, WCAG20, 0},
	{"3.3.4", "Error Prevention (Legal, Financial, Data)", LevelAA, WCAG20, 0},
	{"3.3.5", "Help", LevelAAA, WCAG20, 0},
	{"3.3.6", "Error Prevention (All)", LevelAAA, WCAG20, 0},
	{"3.3.7", "Redundant Entry", LevelA, WCAG22, 0},
	{"3.3.8", "Accessible Authentication (Minimum)", LevelAA, WCAG22, 0},
	{"3.3.9", "Accessible Authentication (Enhanced)", LevelAAA, WCAG22, 0},
	{"4.1.1", "Parsing", LevelA, WCAG20, WCAG22},
	{"4.1.2", "Name, Role, Value", LevelA, WCAG20, 0},
	{"4.1.3", "Status Messages", LevelAA, WCAG21, 0},
}

// Profile selects rules by the criteria they check. A profile is a selection
// over labels, not a statement about legal compliance: Section 508 cites
// WCAG 2.0 AA, and ADA Title II and EN 301 549 cite WCAG 2.1 AA, but
// exceptions, deadlines and wording belong to the caller.
type Profile struct {
	// Name is "wcag-2.0-aa", "wcag-2.1-aa", "wcag-2.2-aa" or "all".
	Name    string
	version Version
	level   Level
	all     bool
}

// The standard profiles. A profile for version V and level L holds the
// criteria in V at level L or below, so WCAG 2.1 AA includes the 2.0
// criteria that 2.1 kept and WCAG 2.2 AA leaves out 4.1.1. All holds every
// criterion, the removed one too, and every best practice.
var (
	ProfileWCAG20AA = Profile{"wcag-2.0-aa", WCAG20, LevelAA, false}
	ProfileWCAG21AA = Profile{"wcag-2.1-aa", WCAG21, LevelAA, false}
	ProfileWCAG22AA = Profile{"wcag-2.2-aa", WCAG22, LevelAA, false}
	ProfileAll      = Profile{"all", WCAG22, LevelAAA, true}
)

// Includes reports whether the profile holds the criterion.
func (p Profile) Includes(c Criterion) bool {
	if p.all {
		return true
	}
	return c.In(p.version) && c.Level <= p.level
}

// Selects reports whether the profile runs the rule: when any criterion the
// rule checks is in the profile. A best practice (no criterion) belongs to
// [ProfileAll] only.
func (p Profile) Selects(i *Info) bool {
	if i == nil {
		return false
	}
	if p.all {
		return true
	}
	for _, n := range i.Criteria {
		if c, ok := LookupCriterion(n); ok && p.Includes(c) {
			return true
		}
	}
	return false
}
