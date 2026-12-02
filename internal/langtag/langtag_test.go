package langtag

import "testing"

func TestKnownPrimary(t *testing.T) {
	for tag, want := range map[string]bool{
		"en": true, "EN-us": true, " fr ": true, "en-US-GB": true, "qaa": true, "qtz-x": true, "lb": true,
		"eng": false, "i-lux": false, "dutch": false, "#1": false, "em-US": false, "": false, "q": false, "qtz": true, "zzz": false,
	} {
		if got := KnownPrimary(tag); got != want {
			t.Errorf("KnownPrimary(%q) = %v, want %v", tag, got, want)
		}
	}
}

func TestWellFormed(t *testing.T) {
	for tag, want := range map[string]bool{
		"en": true, "en-US": true, "zh-Hant-TW": true, "de-CH-1901": true, "en-a-bbb-x-private": true, "x-private": true,
		"i-klingon": true, "en-": false, "e": false, "en-US-": false, "en--US": false, "toolonglang": false, "en-a": false,
	} {
		if got := WellFormed(tag); got != want {
			t.Errorf("WellFormed(%q) = %v, want %v", tag, got, want)
		}
	}
}
