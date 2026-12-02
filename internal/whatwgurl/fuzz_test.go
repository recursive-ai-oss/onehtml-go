package whatwgurl

import "testing"

// Whatever parses must serialise to something that parses to itself.
func FuzzResolve(f *testing.F) {
	for _, s := range []string{"http://a/b/../c", "//h/p", "file:///C|/x", "mailto:a@b", "http://[::1]:8/", "http://0x7f.1/", "a:b c?d#e"} {
		f.Add(s, "http://example.com/x/y")
	}
	f.Fuzz(func(t *testing.T, href, base string) {
		out, ok := Resolve(href, base)
		if !ok {
			return
		}
		again, ok := Resolve(out, "")
		if !ok || again != out {
			t.Fatalf("Resolve(%q, %q) = %q, which resolves to %q (%v)", href, base, out, again, ok)
		}
	})
}
