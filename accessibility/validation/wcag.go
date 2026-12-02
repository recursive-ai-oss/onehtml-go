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
	// ID is the W3C's identifier of the criterion ("contrast-minimum"), the
	// name its Understanding page and the ACT rules' mappings use.
	ID string
	// Name is the published short name.
	Name  string
	Level Level
	// Introduced is the first WCAG version with the criterion; Removed is the
	// version that dropped it (0 if none). A criterion belongs to version V
	// when Introduced <= V < Removed.
	Introduced, Removed Version
}

// Guideline returns the number of the guideline the criterion belongs to
// ("1.4" for "1.4.3").
func (c Criterion) Guideline() string {
	n := 0
	for i := 0; i < len(c.Number); i++ {
		if c.Number[i] == '.' {
			if n++; n == 2 {
				return c.Number[:i]
			}
		}
	}
	return c.Number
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

// LookupProfile finds a standard profile by name: "wcag-2.0-aa",
// "wcag-2.1-aa", "wcag-2.2-aa" or "all".
func LookupProfile(name string) (Profile, bool) {
	for _, p := range Profiles() {
		if p.Name == name {
			return p, true
		}
	}
	return Profile{}, false
}

// Criteria returns the criteria the profile includes, in number order.
func (p Profile) Criteria() []Criterion {
	var out []Criterion
	for _, c := range criteria {
		if p.Includes(c) {
			out = append(out, c)
		}
	}
	return out
}

// Version returns the WCAG version the profile follows, or 0 for [ProfileAll],
// which spans all of them.
func (p Profile) Version() Version {
	if p.all {
		return 0
	}
	return p.version
}

// Level returns the highest conformance level the profile includes, or 0 for
// [ProfileAll].
func (p Profile) Level() Level {
	if p.all {
		return 0
	}
	return p.level
}

// Profiles returns the standard profiles: WCAG 2.0, 2.1 and 2.2 at level AA,
// then [ProfileAll].
func Profiles() []Profile {
	return []Profile{ProfileWCAG20AA, ProfileWCAG21AA, ProfileWCAG22AA, ProfileAll}
}
