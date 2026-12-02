package whatwgurl

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// domainToASCII is a small subset of UTS 46 processing as the URL Standard
// calls it (non-transitional, no STD3 rules, no hyphen or length checks):
// ASCII is lower-cased, full-width ASCII and the ideographic full stops are
// mapped, ignorable code points are dropped, other letters are lower-cased,
// and non-ASCII labels become Punycode. It does not carry the Unicode
// normalisation or mapping tables, so some exotic inputs are refused or left
// unmapped.
func domainToASCII(s string) (string, bool) {
	var sb strings.Builder
	for _, r := range s {
		switch {
		case r == 0xAD || r == 0x200B || r == 0x2060 || r == 0xFEFF || (r >= 0xFE00 && r <= 0xFE0F) || r == 0x200C || r == 0x200D:
			continue
		case r == 0x3002 || r == 0xFF0E || r == 0xFF61:
			sb.WriteByte('.')
		case r >= 0x1D400 && r <= 0x1D6A3:
			// Mathematical alphanumerics fold to plain letters, 52 to a
			// style: capitals first, then small ones.
			k := (r - 0x1D400) % 52
			if k < 26 {
				sb.WriteRune('a' + k)
			} else {
				sb.WriteRune('a' + k - 26)
			}
		case r >= 0x1D7CE && r <= 0x1D7FF:
			sb.WriteRune('0' + (r-0x1D7CE)%10)
		case r >= 0xFF01 && r <= 0xFF5E:
			sb.WriteRune(lowerASCII(r - 0xFEE0))
		case r < 0x80:
			sb.WriteRune(lowerASCII(r))
		default:
			sb.WriteRune(unicode.ToLower(r))
		}
	}
	labels := strings.Split(sb.String(), ".")
	for i, l := range labels {
		// Punycode work grows with the square of a label, so a label far
		// longer than any host name is a failure rather than a slow parse.
		if len(l) > 4096 {
			return "", false
		}
		ascii := true
		for j := 0; j < len(l); j++ {
			if l[j] >= 0x80 {
				ascii = false
			}
		}
		if ascii {
			if strings.HasPrefix(l, "xn--") {
				if _, ok := punyDecode(l[4:]); !ok {
					return "", false
				}
			}
			continue
		}
		enc, ok := punyEncode(l)
		if !ok {
			return "", false
		}
		labels[i] = "xn--" + enc
	}
	return strings.Join(labels, "."), true
}

const (
	pBase, pTMin, pTMax, pSkew, pDamp, pInitialBias, pInitialN = 36, 1, 26, 38, 700, 72, 128
)

func adapt(delta, n int, first bool) int {
	if first {
		delta /= pDamp
	} else {
		delta /= 2
	}
	delta += delta / n
	k := 0
	for delta > ((pBase-pTMin)*pTMax)/2 {
		delta /= pBase - pTMin
		k += pBase
	}
	return k + (pBase-pTMin+1)*delta/(delta+pSkew)
}

func digit(d int) byte {
	if d < 26 {
		return byte('a' + d)
	}
	return byte('0' + d - 26)
}

func punyEncode(s string) (string, bool) {
	rs := []rune(s)
	var out []byte
	for _, r := range rs {
		if r < 0x80 {
			out = append(out, byte(r))
		}
	}
	b := len(out)
	h := b
	if b > 0 {
		out = append(out, '-')
	}
	n, delta, bias := pInitialN, 0, pInitialBias
	for h < len(rs) {
		m := int(^uint32(0) >> 1)
		for _, r := range rs {
			if int(r) >= n && int(r) < m {
				m = int(r)
			}
		}
		if (m - n) > (int(^uint32(0)>>1)-delta)/(h+1) {
			return "", false
		}
		delta += (m - n) * (h + 1)
		n = m
		for _, r := range rs {
			if int(r) < n {
				delta++
			}
			if int(r) == n {
				q := delta
				for k := pBase; ; k += pBase {
					t := k - bias
					if t < pTMin {
						t = pTMin
					} else if t > pTMax {
						t = pTMax
					}
					if q < t {
						break
					}
					out = append(out, digit(t+(q-t)%(pBase-t)))
					q = (q - t) / (pBase - t)
				}
				out = append(out, digit(q))
				bias = adapt(delta, h+1, h == b)
				delta = 0
				h++
			}
		}
		delta++
		n++
	}
	return string(out), true
}

func punyDecode(s string) (string, bool) {
	var out []rune
	b := strings.LastIndexByte(s, '-')
	if b > 0 {
		for i := 0; i < b; i++ {
			if s[i] >= 0x80 {
				return "", false
			}
			out = append(out, rune(s[i]))
		}
		s = s[b+1:]
	} else if b == 0 {
		s = s[1:]
	}
	n, i, bias := pInitialN, 0, pInitialBias
	for p := 0; p < len(s); {
		old, w := i, 1
		for k := pBase; ; k += pBase {
			if p >= len(s) {
				return "", false
			}
			c := s[p]
			p++
			var d int
			switch {
			case c >= '0' && c <= '9':
				d = int(c-'0') + 26
			case c >= 'a' && c <= 'z':
				d = int(c - 'a')
			case c >= 'A' && c <= 'Z':
				d = int(c - 'A')
			default:
				return "", false
			}
			if d > (1<<30-i)/w {
				return "", false
			}
			i += d * w
			t := k - bias
			if t < pTMin {
				t = pTMin
			} else if t > pTMax {
				t = pTMax
			}
			if d < t {
				break
			}
			w *= pBase - t
		}
		bias = adapt(i-old, len(out)+1, old == 0)
		n += i / (len(out) + 1)
		i %= len(out) + 1
		if n > unicode.MaxRune || !utf8.ValidRune(rune(n)) {
			return "", false
		}
		out = append(out[:i], append([]rune{rune(n)}, out[i:]...)...)
		i++
	}
	return string(out), true
}
