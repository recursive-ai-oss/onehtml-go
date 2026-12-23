package onehtml

import (
	"reflect"
	"testing"
)

// TestStyleContextComparable keeps StyleContext usable with == and as a map
// key, which callers of version 1 rely on. It does not compile otherwise.
func TestStyleContextComparable(t *testing.T) {
	lists := &ContextLists{SystemColors: map[string]string{"Canvas": "#000000"}}
	a := StyleContext{ViewportWidth: 800, Lists: lists}
	b := a
	if a != b {
		t.Error("a copy of a context is unequal to it")
	}
	seen := map[StyleContext]int{a: 1, {}: 2}
	if seen[b] != 1 || seen[StyleContext{}] != 2 {
		t.Error("a context is not found under an equal key")
	}
	// The pointer is compared, not what it points to.
	b.Lists = &ContextLists{SystemColors: lists.SystemColors}
	if a == b {
		t.Error("contexts with lists at two addresses are equal")
	}
}

// TestContextListsAreCopied fills every field of ContextLists and checks that
// a copy holds the same and shares no memory with it.
func TestContextListsAreCopied(t *testing.T) {
	d, err := ParseBytes([]byte("<p>a"))
	if err != nil {
		t.Fatal(err)
	}
	var l ContextLists
	v := reflect.ValueOf(&l).Elem()
	for i := 0; i < v.NumField(); i++ {
		switch f := v.Field(i); f.Interface().(type) {
		case []Node:
			f.Set(reflect.ValueOf([]Node{d.Root()}))
		case map[string]string:
			f.Set(reflect.ValueOf(map[string]string{"a": "b"}))
		case []string:
			f.Set(reflect.ValueOf([]string{"a"}))
		case []ScrollButton:
			f.Set(reflect.ValueOf([]ScrollButton{{Element: d.Root(), Direction: "up"}}))
		default:
			t.Fatalf("field %s has a type this test does not fill", v.Type().Field(i).Name)
		}
	}
	c := l.clone()
	if !reflect.DeepEqual(*c, l) {
		t.Fatalf("clone = %+v, want %+v", *c, l)
	}
	w := reflect.ValueOf(c).Elem()
	for i := 0; i < v.NumField(); i++ {
		if v.Field(i).Pointer() == w.Field(i).Pointer() {
			t.Errorf("field %s is shared with the copy", v.Type().Field(i).Name)
		}
		// Each field alone is enough for a copy to be kept.
		var one ContextLists
		reflect.ValueOf(&one).Elem().Field(i).Set(v.Field(i))
		if one.clone() == nil {
			t.Errorf("field %s alone is dropped", v.Type().Field(i).Name)
		}
	}
	if (&ContextLists{Modal: []Node{}}).clone() != nil {
		t.Error("empty lists are not nil")
	}
}

// TestContextListsChangedInPlace changes one ContextLists between calls: the
// styles made earlier keep what they were given, and the next call sees the
// change.
func TestContextListsChangedInPlace(t *testing.T) {
	d, err := ParseBytes([]byte("<style>a{color:rgb(1, 1, 1)}a:visited{color:rgb(2, 2, 2)}p{color:env(x, red)}:modal{color:rgb(3, 3, 3)}</style><a href=u>a</a><dialog open>d</dialog><p>p"))
	if err != nil {
		t.Fatal(err)
	}
	first := func(sel string) Node {
		ns, err := d.Select(sel)
		if err != nil {
			t.Fatal(err)
		}
		return ns[0]
	}
	dialog := first("dialog")
	lists := &ContextLists{}
	ctx := StyleContext{Lists: lists}
	st := d.Style(WithStyleContext(ctx))
	if got := st.WithContext(StyleContext{}); got != st {
		t.Error("nil and empty lists are told apart")
	}
	lists.Modal = []Node{dialog}
	opened := st.WithContext(ctx)
	if got := opened.ComputedStyle(dialog).Get("color"); got != "rgb(3, 3, 3)" {
		t.Errorf("modal dialog colour = %s", got)
	}
	if st.Context().Lists != nil {
		t.Error("the earlier styles saw the change")
	}
	// The same slot of the same slice, written over.
	lists.Modal[0] = first("p")
	if got := opened.Context().Lists.Modal[0]; got != dialog {
		t.Error("the styles share the caller's slice")
	}
	if got := opened.WithContext(ctx).ComputedStyle(dialog).Get("color"); got == "rgb(3, 3, 3)" {
		t.Error("a change inside a slice was not seen")
	}
	// What Context returns is the caller's to change.
	c := opened.Context()
	c.Lists.Modal = nil
	if n := len(opened.Context().Lists.Modal); n != 1 {
		t.Errorf("changing the context returned changed the styles: %d modal", n)
	}
	if got := opened.WithContext(c).ComputedStyle(dialog).Get("color"); got == "rgb(3, 3, 3)" {
		t.Error("a change to the returned context was not seen")
	}
}
