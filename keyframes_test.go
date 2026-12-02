package onehtml

import (
	"fmt"
	"strings"
	"testing"
)

func kfStyles(t testing.TB, html string, opts ...StyleOption) (*Document, *Styles) {
	t.Helper()
	d := mustParse(t, html)
	return d, d.Style(opts...)
}

func TestKeyframesRuleSelection(t *testing.T) {
	_, s := kfStyles(t, `<style>
@keyframes a{from{opacity:0}}
@keyframes a{to{opacity:1}}
@layer l{@keyframes b{from{opacity:0}}}
@keyframes b{to{opacity:1}}
@-webkit-keyframes c{from{opacity:0}}
@keyframes "d"{0%,50%{opacity:0;width:1px !important}}
@keyframes none{from{opacity:0}}
p{@keyframes e{from{opacity:0}}}
</style>`)
	r, ok := s.Keyframes("a")
	if !ok || len(r.Blocks) != 1 || r.Blocks[0].Offset != 1 {
		t.Fatalf("later rule of a name wins: %+v", r)
	}
	if r, _ := s.Keyframes("b"); r.Blocks[0].Offset != 1 || r.Layer != "" {
		t.Fatalf("an unlayered rule beats a layered one: %+v", r)
	}
	if r, _ := s.Keyframes("c"); !r.Prefixed {
		t.Fatal("webkit prefix not reported")
	}
	r, _ = s.Keyframes("d")
	if len(r.Blocks) != 2 || len(r.Blocks[0].Declarations) != 1 || r.Blocks[1].Offset != 0.5 {
		t.Fatalf("selector lists and !important: %+v", r)
	}
	for _, n := range []string{"none", "e", "missing", "A"} {
		if _, ok := s.Keyframes(n); ok {
			t.Errorf("%q must have no rule", n)
		}
	}
	var nilStyles *Styles
	if _, ok := nilStyles.Keyframes("a"); ok {
		t.Error("nil Styles has no rules")
	}
}

func TestResolveAnimations(t *testing.T) {
	d, s := kfStyles(t, `<style>
p{opacity:.5;--w:10px;animation:k 1s ease-in, missing 1s, j 1s linear}
@keyframes k{to{opacity:1;width:var(--w)}}
@keyframes j{from{margin-inline-start:var(--nope)}}
</style><p id=a>`)
	as := s.ResolveAnimations(d.ElementByID("a"))
	if len(as) != 3 || as[1] != nil {
		t.Fatalf("one entry per name, nil for a missing rule: %v", as)
	}
	k := as[0]
	if k.TimingFunction != "ease-in" || strings.Join(k.AnimatedProperties, ",") != "opacity,width" {
		t.Fatalf("%+v", k)
	}
	if len(k.Keyframes) != 2 || !k.Keyframes[0].Implicit || k.Keyframes[0].Values[0].Value != "0.5" ||
		k.Keyframes[1].Values[1].Value != "10px" {
		t.Fatalf("implicit 0%% and var(): %+v", k.Keyframes)
	}
	j := as[2]
	if j.AnimatedProperties[0] != "margin-left" || !j.Keyframes[0].Values[0].Invalid || j.Keyframes[0].Values[0].Value != "unset" {
		t.Fatalf("logical mapping and failed var(): %+v", j)
	}
	if got, ok := s.ResolveKeyframes(d.ElementByID("a"), "j"); !ok || got.TimingFunction != "linear" {
		t.Fatalf("ResolveKeyframes picks the animation using the name: %+v", got)
	}
	if _, ok := s.ResolveKeyframes(d.ElementByID("a"), "missing"); ok {
		t.Fatal("no rule, no resolution")
	}
	if s.ResolveAnimations(d.Root()) != nil {
		t.Fatal("only elements animate")
	}
}

func TestChangedKeyframes(t *testing.T) {
	d, s := kfStyles(t, `<style>@keyframes k{from{opacity:0}}@keyframes j{from{opacity:0}}p{color:red}</style><p>`)
	var rules []Rule
	for r := range d.Stylesheets()[0].Rules() {
		rules = append(rules, r)
	}
	res := Rewrite(d, []Edit{
		InsertRuleAfter(rules[2], "@keyframes m{to{opacity:1}}"),
		ReplaceRule(rules[0], "@keyframes k{from{opacity:.5}}"),
	})
	if !res.Applied() {
		t.Fatal(res.Reasons)
	}
	nd := mustParse(t, string(res.Document))
	got := nd.Style().ChangedKeyframes(s)
	if strings.Join(got, ",") != "k,m" {
		t.Fatalf("changed = %v", got)
	}
	if got := s.ChangedKeyframes(s); len(got) != 0 {
		t.Fatalf("nothing changed: %v", got)
	}
}

func TestKeyframesAnimationShorthand(t *testing.T) {
	d, s := kfStyles(t, `<style>p{animation:2s 1s infinite alternate both paused cubic-bezier(0,0,1,1) k, steps(3) j}</style><p id=a>`)
	cs := s.ComputedStyle(d.ElementByID("a"))
	for prop, want := range map[string]string{
		"animation-name": "k, j", "animation-duration": "2s, auto", "animation-delay-start": "1s, 0s",
		"animation-iteration-count": "infinite, 1", "animation-direction": "alternate, normal",
		"animation-fill-mode": "both, none", "animation-play-state": "paused, running",
	} {
		if got := cs.Get(prop); got != want {
			t.Errorf("%s = %q, want %q", prop, got, want)
		}
	}
	// Two names in one animation make the declaration invalid.
	d, s = kfStyles(t, `<style>p{animation:a b 1s}</style><p id=a>`)
	if got := s.ComputedStyle(d.ElementByID("a")).Get("animation-name"); got != "none" {
		t.Errorf("invalid shorthand dropped, got %q", got)
	}
}

func TestKeyframesHostileInput(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("<style>")
	for i := 0; i < 5000; i++ {
		fmt.Fprintf(&sb, "@keyframes k%d{from,to,0%%,10%%,20%%,30%%{opacity:0;width:var(--x%d)}}", i%7, i)
	}
	sb.WriteString("</style><p id=a style='animation-name:k1,k2,k3,k1,k2,k3'>")
	d, s := kfStyles(t, sb.String())
	if len(s.ResolveAnimations(d.ElementByID("a"))) != 6 {
		t.Fatal("six names")
	}
}

func BenchmarkResolveAnimations(b *testing.B) {
	d, s := kfStyles(b, `<style>p{opacity:.5;animation:k 1s}@keyframes k{0%{opacity:0;width:1px}50%{opacity:.3}100%{opacity:1;width:var(--w)}}</style><p id=a>`)
	el := d.ElementByID("a")
	if len(s.ResolveAnimations(el)[0].Keyframes) != 3 {
		b.Fatal("wrong answer")
	}
	b.ReportAllocs()
	for b.Loop() {
		s.ResolveAnimations(el)
	}
}
