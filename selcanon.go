package onehtml

import (
	"strconv"

	"recursiveai.org/go/onehtml/internal/selector"
)

// Matching remembers, for each element, whether it or something above or before
// it matches the left part of a selector. The rules of a document mostly share
// those parts ("div div div p" and "div div div a"), so the compiler gives
// equal ones one compound to stand for them, and what one rule has found out
// serves them all.

type prefixKey struct {
	left     *cCompound // the compound standing for what is left of this one, or nil
	comb     selector.Combinator
	compound string
}

// intern sets the canon of every compound of c.
func (cp *compiler) intern(c *cComplex) {
	if cp.done == nil {
		return
	}
	if cp.canon == nil {
		cp.canon = map[prefixKey]*cCompound{}
		cp.lists = map[*cList]int{}
	}
	var left *cCompound
	for i := range c.comps {
		cc := &c.comps[i]
		cp.buf = cp.signature(cp.buf[:0], cc)
		k := prefixKey{left, cc.comb, string(cp.buf)}
		if got := cp.canon[k]; got != nil {
			cc.canon = got
		} else {
			cp.canon[k] = cc
		}
		left = cc.canon
	}
}

// signature writes everything matching reads of the simple selectors of cc.
// An argument list is named by its number: lists that rules share through "&"
// are one list, and writing them out would not end.
func (cp *compiler) signature(b []byte, cc *cCompound) []byte {
	field := func(s string) {
		b = strconv.AppendInt(b, int64(len(s)), 10)
		b = append(append(b, ':'), s...)
	}
	number := func(n int) { b = append(strconv.AppendInt(b, int64(n), 10), ',') }
	for i := range cc.simples {
		s := &cc.simples[i]
		number(int(s.Kind))
		number(int(s.NSKind))
		number(int(s.AttrOp))
		number(int(s.Case))
		number(int(s.Class))
		number(s.A)
		number(s.B)
		field(s.NS)
		field(s.Name)
		field(s.Value)
		number(len(s.Args))
		for _, a := range s.Args {
			field(a.Value)
			number(a.Int)
			if a.Quoted {
				number(1)
			}
		}
		if s.sub != nil {
			n, ok := cp.lists[s.sub]
			if !ok {
				n = len(cp.lists) + 1
				cp.lists[s.sub] = n
			}
			number(n)
		}
		if s.afterElement {
			b = append(b, 'e')
		}
		b = append(b, ';')
	}
	return b
}
