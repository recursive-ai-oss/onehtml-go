// Package whatwgurl resolves URLs the way the WHATWG URL Standard says
// (https://url.spec.whatwg.org/): the basic URL parser, host parsing and
// serialisation. It exists because net/url follows RFC 3986, which browsers
// do not. It only parses and serialises; nothing is fetched.
package whatwgurl

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// URL is a parsed URL record.
type URL struct {
	scheme   string
	username string
	password string
	host     string
	hasHost  bool
	port     int // -1 for none
	path     []string
	opaque   string
	isOpaque bool
	query    string
	hasQuery bool
	fragment string
	hasFrag  bool
}

// Resolve parses href against base (empty for none) and returns the
// serialised result. ok is false when the standard makes it a failure.
func Resolve(href, base string) (string, bool) {
	var b *URL
	if base != "" {
		var ok bool
		if b, ok = Parse(base, nil); !ok {
			return "", false
		}
	}
	u, ok := Parse(href, b)
	if !ok {
		return "", false
	}
	return u.String(), true
}

// Scheme returns the URL's scheme without the colon.
func (u *URL) Scheme() string { return u.scheme }

var specialPorts = map[string]int{"ftp": 21, "file": -1, "http": 80, "https": 443, "ws": 80, "wss": 443}

func (u *URL) special() bool { _, ok := specialPorts[u.scheme]; return ok }

type state int

const (
	sSchemeStart state = iota
	sScheme
	sNoScheme
	sSpecialRelativeOrAuthority
	sPathOrAuthority
	sRelative
	sRelativeSlash
	sSpecialAuthoritySlashes
	sSpecialAuthorityIgnoreSlashes
	sAuthority
	sHost
	sPort
	sFile
	sFileSlash
	sFileHost
	sPathStart
	sPath
	sOpaquePath
	sQuery
	sFragment
)

const eof = rune(-1)

// Percent-encode sets (URL Standard 1.3).
func inC0(c rune) bool { return c <= 0x1F || c > 0x7E }
func inFragment(c rune) bool {
	return inC0(c) || c == ' ' || c == '"' || c == '<' || c == '>' || c == '`'
}
func inQuery(c rune) bool        { return inC0(c) || c == ' ' || c == '"' || c == '#' || c == '<' || c == '>' }
func inSpecialQuery(c rune) bool { return inQuery(c) || c == '\'' }
func inPath(c rune) bool {
	return inQuery(c) || c == '?' || c == '^' || c == '`' || c == '{' || c == '}'
}
func inUserinfo(c rune) bool {
	return inPath(c) || c == '/' || c == ':' || c == ';' || c == '=' || c == '@' || (c >= '[' && c <= '^') || c == '|'
}

const hexUpper = "0123456789ABCDEF"

// encode appends c to sb, percent-encoding its UTF-8 bytes when set says so.
func encode(sb *strings.Builder, c rune, set func(rune) bool) {
	if !set(c) {
		sb.WriteRune(c)
		return
	}
	var buf [4]byte
	n := utf8.EncodeRune(buf[:], c)
	for _, b := range buf[:n] {
		sb.WriteByte('%')
		sb.WriteByte(hexUpper[b>>4])
		sb.WriteByte(hexUpper[b&15])
	}
}

func isAlpha(c rune) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isDigit(c rune) bool { return c >= '0' && c <= '9' }
func lowerASCII(c rune) rune {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}

func isWinDrive(s string) bool {
	return len(s) == 2 && isAlpha(rune(s[0])) && (s[1] == ':' || s[1] == '|')
}
func isNormWinDrive(s string) bool { return isWinDrive(s) && s[1] == ':' }

// startsWithWinDrive reports whether rs starts with a Windows drive letter
// followed by the end or one of / \ ? #.
func startsWithWinDrive(rs []rune) bool {
	if len(rs) < 2 || !isAlpha(rs[0]) || (rs[1] != ':' && rs[1] != '|') {
		return false
	}
	if len(rs) == 2 {
		return true
	}
	switch rs[2] {
	case '/', '\\', '?', '#':
		return true
	}
	return false
}

func (u *URL) shorten() {
	if u.scheme == "file" && len(u.path) == 1 && isNormWinDrive(u.path[0]) {
		return
	}
	if len(u.path) > 0 {
		u.path = u.path[:len(u.path)-1]
	}
}

func isSingleDot(s string) bool { return s == "." || foldASCII(s) == "%2e" }
func isDoubleDot(s string) bool {
	switch foldASCII(s) {
	case "..", ".%2e", "%2e.", "%2e%2e":
		return true
	}
	return false
}

// Parse runs the basic URL parser (URL Standard 4.4) on input with an
// optional base.
func Parse(input string, base *URL) (*URL, bool) {
	input = strings.TrimFunc(input, func(r rune) bool { return r <= 0x20 })
	rs := make([]rune, 0, len(input))
	for _, r := range input {
		if r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		rs = append(rs, r)
	}
	u := &URL{port: -1}
	st := sSchemeStart
	var buf strings.Builder
	var atSign, inBrackets, pwSeen bool
	remaining := func(p int, s string) bool {
		return p+1+len(s) <= len(rs) && string(rs[p+1:p+1+len(s)]) == s
	}
	for p := 0; ; p++ {
		c := eof
		if p < len(rs) {
			c = rs[p]
		}
		switch st {
		case sSchemeStart:
			if isAlpha(c) {
				buf.WriteRune(lowerASCII(c))
				st = sScheme
			} else {
				st = sNoScheme
				p--
			}
		case sScheme:
			switch {
			case isAlpha(c) || isDigit(c) || c == '+' || c == '-' || c == '.':
				buf.WriteRune(lowerASCII(c))
			case c == ':':
				u.scheme = buf.String()
				buf.Reset()
				switch {
				case u.scheme == "file":
					st = sFile
				case u.special() && base != nil && base.scheme == u.scheme:
					st = sSpecialRelativeOrAuthority
				case u.special():
					st = sSpecialAuthoritySlashes
				case remaining(p, "/"):
					st = sPathOrAuthority
					p++
				default:
					u.isOpaque = true
					st = sOpaquePath
				}
			default:
				buf.Reset()
				st = sNoScheme
				p = -1
			}
		case sNoScheme:
			switch {
			case base == nil || (base.isOpaque && c != '#'):
				return nil, false
			case base.isOpaque && c == '#':
				u.scheme, u.path, u.opaque, u.isOpaque = base.scheme, base.path, base.opaque, true
				u.query, u.hasQuery = base.query, base.hasQuery
				u.hasFrag = true
				st = sFragment
			case base.scheme != "file":
				st = sRelative
				p--
			default:
				st = sFile
				p--
			}
		case sSpecialRelativeOrAuthority:
			if c == '/' && remaining(p, "/") {
				st = sSpecialAuthorityIgnoreSlashes
				p++
			} else {
				st = sRelative
				p--
			}
		case sPathOrAuthority:
			if c == '/' {
				st = sAuthority
			} else {
				st = sPath
				p--
			}
		case sRelative:
			u.scheme = base.scheme
			switch {
			case c == '/':
				st = sRelativeSlash
			case u.special() && c == '\\':
				st = sRelativeSlash
			default:
				u.copyAuthority(base)
				u.path = append([]string(nil), base.path...)
				u.query, u.hasQuery = base.query, base.hasQuery
				switch {
				case c == '?':
					u.query, u.hasQuery = "", true
					st = sQuery
				case c == '#':
					u.hasFrag = true
					st = sFragment
				case c != eof:
					u.query, u.hasQuery = "", false
					u.shorten()
					st = sPath
					p--
				}
			}
		case sRelativeSlash:
			switch {
			case u.special() && (c == '/' || c == '\\'):
				st = sSpecialAuthorityIgnoreSlashes
			case c == '/':
				st = sAuthority
			default:
				u.copyAuthority(base)
				st = sPath
				p--
			}
		case sSpecialAuthoritySlashes:
			st = sSpecialAuthorityIgnoreSlashes
			if c == '/' && remaining(p, "/") {
				p++
			} else {
				p--
			}
		case sSpecialAuthorityIgnoreSlashes:
			if c != '/' && c != '\\' {
				st = sAuthority
				p--
			}
		case sAuthority:
			switch {
			case c == '@':
				s := buf.String()
				if atSign {
					s = "%40" + s
				}
				atSign = true
				var un, pw strings.Builder
				un.WriteString(u.username)
				pw.WriteString(u.password)
				for _, r := range s {
					if r == ':' && !pwSeen {
						pwSeen = true
						continue
					}
					if pwSeen {
						encode(&pw, r, inUserinfo)
					} else {
						encode(&un, r, inUserinfo)
					}
				}
				u.username, u.password = un.String(), pw.String()
				buf.Reset()
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\'):
				if atSign && buf.Len() == 0 {
					return nil, false
				}
				p -= utf8.RuneCountInString(buf.String()) + 1
				buf.Reset()
				st = sHost
			default:
				buf.WriteRune(c)
			}
		case sHost:
			switch {
			case c == ':' && !inBrackets:
				if buf.Len() == 0 {
					return nil, false
				}
				h, ok := parseHost(buf.String(), !u.special())
				if !ok {
					return nil, false
				}
				u.host, u.hasHost = h, true
				buf.Reset()
				st = sPort
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\'):
				p--
				if u.special() && buf.Len() == 0 {
					return nil, false
				}
				h, ok := parseHost(buf.String(), !u.special())
				if !ok {
					return nil, false
				}
				u.host, u.hasHost = h, true
				buf.Reset()
				st = sPathStart
			default:
				if c == '[' {
					inBrackets = true
				}
				if c == ']' {
					inBrackets = false
				}
				buf.WriteRune(c)
			}
		case sPort:
			switch {
			case isDigit(c):
				buf.WriteRune(c)
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\'):
				if buf.Len() > 0 {
					n := 0
					for _, d := range buf.String() {
						n = n*10 + int(d-'0')
						if n > 65535 {
							return nil, false
						}
					}
					if dp, ok := specialPorts[u.scheme]; ok && dp == n {
						n = -1
					}
					u.port = n
					buf.Reset()
				}
				st = sPathStart
				p--
			default:
				return nil, false
			}
		case sFile:
			u.scheme = "file"
			u.host, u.hasHost = "", true
			switch {
			case c == '/' || c == '\\':
				st = sFileSlash
			case base != nil && base.scheme == "file":
				u.host, u.hasHost = base.host, base.hasHost
				u.path = append([]string(nil), base.path...)
				u.query, u.hasQuery = base.query, base.hasQuery
				switch {
				case c == '?':
					u.query, u.hasQuery = "", true
					st = sQuery
				case c == '#':
					u.hasFrag = true
					st = sFragment
				case c != eof:
					u.query, u.hasQuery = "", false
					if !startsWithWinDrive(rs[p:]) {
						u.shorten()
					} else {
						u.path = nil
					}
					st = sPath
					p--
				}
			default:
				st = sPath
				p--
			}
		case sFileSlash:
			if c == '/' || c == '\\' {
				st = sFileHost
			} else {
				if base != nil && base.scheme == "file" {
					u.host, u.hasHost = base.host, base.hasHost
					if !startsWithWinDrive(rs[p:]) && len(base.path) > 0 && isNormWinDrive(base.path[0]) {
						u.path = append(u.path, base.path[0])
					}
				}
				st = sPath
				p--
			}
		case sFileHost:
			if c == eof || c == '/' || c == '\\' || c == '?' || c == '#' {
				p--
				switch {
				case isWinDrive(buf.String()):
					st = sPath
				case buf.Len() == 0:
					u.host, u.hasHost = "", true
					st = sPathStart
				default:
					h, ok := parseHost(buf.String(), !u.special())
					if !ok {
						return nil, false
					}
					if h == "localhost" {
						h = ""
					}
					u.host, u.hasHost = h, true
					buf.Reset()
					st = sPathStart
				}
			} else {
				buf.WriteRune(c)
			}
		case sPathStart:
			switch {
			case u.special():
				st = sPath
				if c != '/' && c != '\\' {
					p--
				}
			case c == '?':
				u.query, u.hasQuery = "", true
				st = sQuery
			case c == '#':
				u.hasFrag = true
				st = sFragment
			case c != eof:
				st = sPath
				if c != '/' {
					p--
				}
			}
		case sPath:
			slash := c == '/' || (u.special() && c == '\\')
			if c == eof || slash || c == '?' || c == '#' {
				seg := buf.String()
				switch {
				case isDoubleDot(seg):
					u.shorten()
					if !slash {
						u.path = append(u.path, "")
					}
				case isSingleDot(seg) && !slash:
					u.path = append(u.path, "")
				case !isSingleDot(seg):
					if u.scheme == "file" && len(u.path) == 0 && isWinDrive(seg) {
						seg = seg[:1] + ":"
					}
					u.path = append(u.path, seg)
				}
				buf.Reset()
				if c == '?' {
					u.query, u.hasQuery = "", true
					st = sQuery
				}
				if c == '#' {
					u.hasFrag = true
					st = sFragment
				}
			} else {
				var sb strings.Builder
				encode(&sb, c, inPath)
				buf.WriteString(sb.String())
			}
		case sOpaquePath:
			switch {
			case c == '?':
				u.query, u.hasQuery = "", true
				st = sQuery
			case c == '#':
				u.hasFrag = true
				st = sFragment
			case c == ' ' && (remaining(p, "?") || remaining(p, "#")):
				// A space before the query or fragment would be trimmed
				// when the URL is later set from a string, so keep it.
				u.opaque += "%20"
			case c != eof:
				var sb strings.Builder
				encode(&sb, c, inC0)
				u.opaque += sb.String()
			}
		case sQuery:
			if c == eof || c == '#' {
				set := inQuery
				if u.special() {
					set = inSpecialQuery
				}
				var sb strings.Builder
				for _, r := range buf.String() {
					encode(&sb, r, set)
				}
				u.query += sb.String()
				buf.Reset()
				if c == '#' {
					u.hasFrag = true
					st = sFragment
				}
			} else {
				buf.WriteRune(c)
			}
		case sFragment:
			if c != eof {
				var sb strings.Builder
				encode(&sb, c, inFragment)
				u.fragment += sb.String()
			}
		}
		if p >= len(rs) {
			break
		}
	}
	return u, true
}

func (u *URL) copyAuthority(b *URL) {
	u.username, u.password = b.username, b.password
	u.host, u.hasHost, u.port = b.host, b.hasHost, b.port
}

// String serialises the URL (URL Standard 4.5).
func (u *URL) String() string {
	var sb strings.Builder
	sb.WriteString(u.scheme)
	sb.WriteByte(':')
	if u.hasHost {
		sb.WriteString("//")
		if u.username != "" || u.password != "" {
			sb.WriteString(u.username)
			if u.password != "" {
				sb.WriteByte(':')
				sb.WriteString(u.password)
			}
			sb.WriteByte('@')
		}
		sb.WriteString(u.host)
		if u.port >= 0 {
			sb.WriteByte(':')
			sb.WriteString(strconv.Itoa(u.port))
		}
	} else if !u.isOpaque && len(u.path) > 1 && u.path[0] == "" {
		sb.WriteString("/.")
	}
	if u.isOpaque {
		sb.WriteString(u.opaque)
	} else {
		for _, s := range u.path {
			sb.WriteByte('/')
			sb.WriteString(s)
		}
	}
	if u.hasQuery {
		sb.WriteByte('?')
		sb.WriteString(u.query)
	}
	if u.hasFrag {
		sb.WriteByte('#')
		sb.WriteString(u.fragment)
	}
	return sb.String()
}

// foldASCII lower-cases ASCII letters only, as the URL Standard compares
// percent-encoded dots.
func foldASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}
