package style

import (
	"math/rand"
	"slices"
	"strconv"
	"testing"
)

// Every version of a map keeps answering like the plain map it stands for,
// also when names collide in the hash.
func TestCustomMapAgainstMap(t *testing.T) {
	for _, mask := range []uint64{^uint64(0), 0, 0x3ff} {
		func() {
			customHashMask = mask
			defer func() { customHashMask = ^uint64(0) }()
			rng := rand.New(rand.NewSource(1))
			type version struct {
				m     customMap
				model map[string]string
			}
			versions := []version{{model: map[string]string{}}}
			for range 400 {
				from := versions[rng.Intn(len(versions))]
				e := editCustoms(from.m)
				model := map[string]string{}
				for k, v := range from.model {
					model[k] = v
				}
				for range rng.Intn(20) {
					k, v := "--"+strconv.Itoa(rng.Intn(200)), strconv.Itoa(rng.Intn(3))
					if rng.Intn(3) == 0 {
						e.del(k)
						delete(model, k)
					} else {
						e.set(k, v)
						model[k] = v
					}
				}
				versions = append(versions, version{e.customMap, model})
			}
			for i, v := range versions {
				want := []string{}
				for k := range v.model {
					want = append(want, k)
				}
				slices.Sort(want)
				if got := v.m.names(); !slices.Equal(got, want) || v.m.n != len(want) {
					t.Fatalf("mask %x version %d: names %v (n %d), want %v", mask, i, got, v.m.n, want)
				}
				for k := range 200 {
					name := "--" + strconv.Itoa(k)
					got, ok := v.m.get(name)
					if w, wok := v.model[name]; got != w || ok != wok {
						t.Fatalf("mask %x version %d: %s = %q %v, want %q %v", mask, i, name, got, ok, w, wok)
					}
				}
			}
		}()
	}
}
