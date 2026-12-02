package whatwgurl

import (
	"strings"
	"testing"
)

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

// A long non-ASCII label must resolve to something that resolves again (it
// once decoded differently the second time) and never takes quadratic time.
func TestLongLabels(t *testing.T) {
	long := "http://" + string(make([]byte, 0)) + "ü" + strings.Repeat("0", 200) + "/"
	out, ok := Resolve(long, "")
	if !ok {
		t.Fatal("refused")
	}
	if again, ok := Resolve(out, ""); !ok || again != out {
		t.Errorf("%q resolves to %q", out, again)
	}
	if _, ok := Resolve("http://"+strings.Repeat("é", 5000)+"/", ""); ok {
		t.Error("a 5000-character label was accepted")
	}
}

func BenchmarkResolve(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := Resolve("../a/./b/c?q=1#f", "http://example.com/x/y/z"); !ok {
			b.Fatal("refused")
		}
	}
}
