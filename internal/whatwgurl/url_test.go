package whatwgurl

import "testing"

func TestResolve(t *testing.T) {
	for _, c := range []struct{ href, base, want string }{
		{"b/c", "http://example.com/x/y", "http://example.com/x/b/c"},
		{"../c", "http://example.com/x/y/z", "http://example.com/x/c"},
		{"", "http://example.com/x/y?q#f", "http://example.com/x/y?q"},
		{"#f", "http://example.com/x/y", "http://example.com/x/y#f"},
		{"HTTP://EXAMPLE.COM:80/A b", "", "http://example.com/A%20b"},
		{"//h/p", "https://e.com/", "https://h/p"},
		{"http://[::1]:8080/", "", "http://[::1]:8080/"},
		{"http://0x7f.1/", "", "http://127.0.0.1/"},
		{"http://bücher.de/", "", "http://xn--bcher-kva.de/"},
		{"file:///C|/a/../b", "", "file:///C:/b"},
		{"mailto:a@b.test", "http://x/", "mailto:a@b.test"},
	} {
		got, ok := Resolve(c.href, c.base)
		if !ok || got != c.want {
			t.Errorf("Resolve(%q, %q) = %q, %v; want %q", c.href, c.base, got, ok, c.want)
		}
	}
	for _, bad := range []string{"http://", "http://a b/", "http://[::1/", "http://1.2.3.256/"} {
		if got, ok := Resolve(bad, ""); ok {
			t.Errorf("Resolve(%q) = %q, want failure", bad, got)
		}
	}
}
