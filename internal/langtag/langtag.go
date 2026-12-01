// Package langtag answers the two questions the accessibility rules ask about
// language tags: does the primary subtag name a language in the IANA Language
// Subtag Registry, and is the tag well formed (RFC 5646 section 2.1).
package langtag

import "strings"

// KnownPrimary reports whether the tag's primary language subtag (the text up
// to the first hyphen, ASCII white space around the tag ignored, compared
// ASCII case-insensitively) is a registered language or in the private-use
// range qaa..qtz. It does not look at the rest of the tag: "en-US-GB" is
// known, "eng" is not (the registry lists a three-letter code only where no
// two-letter code exists), and neither is the grandfathered "i-lux".
func KnownPrimary(tag string) bool {
	tag = strings.Trim(tag, " \t\n\f\r")
	sub, _, _ := strings.Cut(tag, "-")
	if len(sub) < 2 || len(sub) > 8 {
		return false
	}
	b := make([]byte, len(sub))
	for i := 0; i < len(sub); i++ {
		c := sub[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c < 'a' || c > 'z' {
			return false
		}
		b[i] = c
	}
	s := string(b)
	if len(s) == 3 && s >= "qaa" && s <= "qtz" {
		return true
	}
	return strings.Contains(languages, " "+s+" ")
}

// WellFormed reports whether the tag has the structure RFC 5646 section 2.1
// gives: language, extended language subtags, script, region, variants,
// extensions and private use, or is one of the irregular grandfathered tags.
// It does not check the subtags against the registry.
func WellFormed(tag string) bool {
	t := lowerASCII(tag)
	switch t {
	case "en-gb-oed", "i-ami", "i-bnn", "i-default", "i-enochian", "i-hak", "i-klingon", "i-lux", "i-mingo",
		"i-navajo", "i-pwn", "i-tao", "i-tay", "i-tsu", "sgn-be-fr", "sgn-be-nl", "sgn-ch-de":
		return true
	}
	parts := strings.Split(t, "-")
	for _, p := range parts {
		if len(p) < 1 || len(p) > 8 || !alnum(p) {
			return false
		}
	}
	i := 0
	if parts[0] == "x" {
		return privateUse(parts)
	}
	if !alpha(parts[0]) || len(parts[0]) < 2 || len(parts[0]) > 8 || len(parts[0]) == 4 {
		return false
	}
	i = 1
	if len(parts[0]) <= 3 {
		for n := 0; n < 3 && i < len(parts) && len(parts[i]) == 3 && alpha(parts[i]); n++ {
			i++
		}
	}
	if i < len(parts) && len(parts[i]) == 4 && alpha(parts[i]) {
		i++
	}
	if i < len(parts) && (len(parts[i]) == 2 && alpha(parts[i]) || len(parts[i]) == 3 && digits(parts[i])) {
		i++
	}
	for i < len(parts) && (len(parts[i]) >= 5 && len(parts[i]) <= 8 || len(parts[i]) == 4 && parts[i][0] >= '0' && parts[i][0] <= '9') {
		i++
	}
	for i < len(parts) && len(parts[i]) == 1 && parts[i] != "x" {
		i++
		n := 0
		for i < len(parts) && len(parts[i]) >= 2 {
			i++
			n++
		}
		if n == 0 {
			return false
		}
	}
	if i < len(parts) && parts[i] == "x" {
		return privateUse(parts[i:])
	}
	return i == len(parts)
}

func privateUse(parts []string) bool { return len(parts) >= 2 }

func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

func alpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}

func digits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func alnum(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
