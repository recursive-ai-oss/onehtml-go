package style

import (
	"math"
	"strconv"
	"strings"
)

// maxFloat32 is the largest finite single-precision value; a length that
// overflows computes to it, as Values 4 §10.9 allows implementations to clamp
// to their largest representable value.
const maxFloat32 = math.MaxFloat32

// fmtNum serializes a <number> as CSSOM "serialize a CSS component value"
// does: the shortest decimal that round-trips at six fractional digits,
// without an exponent. Negative zero prints as 0.
func fmtNum(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "infinity"
	case math.IsInf(v, -1):
		return "-infinity"
	}
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	if math.Abs(v) >= 1e15 {
		return strconv.FormatFloat(v, 'g', 6, 64)
	}
	r := math.Round(v*1e6) / 1e6
	if r == 0 {
		return "0"
	}
	return strconv.FormatFloat(r, 'f', -1, 64)
}

// fmtNumFull is fmtNum without the six-digit rounding: the shortest decimal
// that reads back as the same float64. Values too small to matter to any
// length (below 1e-9, which is float noise) print as 0.
func fmtNumFull(v float64) string {
	switch {
	case math.IsNaN(v), math.IsInf(v, 0), math.Abs(v) >= 1e15:
		return fmtNum(v)
	case math.Abs(v) < 1e-9:
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// roundCSSOM rewrites the numbers of a computed value to the precision the
// CSSOM serializes: lengths in px with six significant digits, every other
// number with six decimals. Strings, url() arguments, identifiers and hex
// colours are left alone. Text without a fractional number comes back as is.
func roundCSSOM(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	var b strings.Builder
	last := 0
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '"' || c == '\'':
			j := i + 1
			for j < len(s) && s[j] != c {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			i = j + 1
		case c == 'u' && strings.HasPrefix(s[i:], "url(") && (i == 0 || !identByte(s[i-1])):
			j := strings.IndexByte(s[i:], ')')
			if j < 0 {
				i = len(s)
			} else {
				i += j + 1
			}
		case (c == '-' || c == '+') && i+1 < len(s) && (s[i+1] >= '0' && s[i+1] <= '9' || s[i+1] == '.'):
			i++ // a sign belongs to the number after it
		case c == '#' || identByte(c) && !(c >= '0' && c <= '9'):
			i++
			for i < len(s) && identByte(s[i]) {
				i++
			}
		case c >= '0' && c <= '9' || c == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9':
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.') {
				j++
			}
			if j+1 < len(s) && (s[j] == 'e' || s[j] == 'E') {
				k := j + 1
				if s[k] == '+' || s[k] == '-' {
					k++
				}
				if k < len(s) && s[k] >= '0' && s[k] <= '9' {
					for k < len(s) && s[k] >= '0' && s[k] <= '9' {
						k++
					}
					j = k
				}
			}
			num := s[i:j]
			u := j
			for u < len(s) && (s[u] >= 'a' && s[u] <= 'z' || s[u] >= 'A' && s[u] <= 'Z') {
				u++
			}
			f, err := strconv.ParseFloat(num, 64)
			if err == nil && strings.ContainsAny(num, ".eE") {
				b.WriteString(s[last:i])
				if s[j:u] == "px" {
					b.WriteString(pxRounded(f))
					j = u
				} else {
					b.WriteString(fmtNum(f))
				}
				last = j
			}
			i = j
		default:
			i++
		}
	}
	if last == 0 {
		return s
	}
	return b.String() + s[last:]
}

func identByte(c byte) bool {
	return c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}
