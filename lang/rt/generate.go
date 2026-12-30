// Values made up from a schema, for trying a property: a schema knows the whole shape of its
// type, checks included, so it can write values as well as read them.
package rt

import (
	"math/rand/v2"
	"strings"
)

// gen is one try: where the numbers come from, how large a value may be and how deep it is.
type gen struct {
	r           *rand.Rand
	size, depth int
}

const (
	tries        = 400 // values a property is tried on
	deepestValue = 5   // how many times a type may hold itself in one value
	refusals     = 200 // values a check may turn down before the schema gives up
	letters      = "abcabcxyz XYZ 019_-é✓"
	edgeOneIn    = 5 // how often a number is one of the usual troublemakers
)

// Counterexample is a value the property is false for, or nothing if it held every time. The
// numbers come from a fixed start, so a program finds the same one each time it runs; sizes
// grow from the smallest, so what is found tends to be small.
func Counterexample[T any](s Schema[T], holds func(T) bool) Option[T] {
	g := &gen{r: rand.New(rand.NewPCG(0x7e57, 0x5eed))}
	for i := range tries {
		g.size, g.depth = i/16, 0
		if v, ok := s.make(g); ok && !holds(v) {
			return Some(v)
		}
	}
	return None[T]()
}

// whole is an integer no larger than the size allows, often one that breaks things.
func (g *gen) whole() Int {
	if g.r.IntN(edgeOneIn) == 0 {
		return Int(g.r.IntN(3) - 1)
	}
	most := g.size*g.size + 1
	return Int(g.r.IntN(2*most+1) - most)
}

// within is an integer from lo to hi, the ends more often than the rest.
func (g *gen) within(lo, hi Int) Int {
	switch g.r.IntN(edgeOneIn) {
	case 0:
		return lo
	case 1:
		return hi
	}
	span := uint64(hi - lo)
	if reach := uint64(g.size*g.size + 1); span > reach {
		span = reach
	}
	return lo + Int(g.r.Uint64N(span+1))
}

// word is a short text of letters, digits, spaces and a few that take more than a byte.
func (g *gen) word() string {
	all := []rune(letters)
	var b strings.Builder
	for range g.r.IntN(g.size/2 + 2) {
		b.WriteRune(all[g.r.IntN(len(all))])
	}
	return b.String()
}
