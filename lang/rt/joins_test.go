package rt

import (
	"slices"
	"testing"
)

// TestJoins holds the joined forms to what the chains they replace give, and keeps every list
// made before unchanged.
func TestJoins(t *testing.T) {
	of := func(xs ...int) List[int] { return List[int]{Items: xs} }
	grown := of(1, 2).Concat(of(3)) // has spare room
	for _, a := range []List[int]{of(), of(1), grown, grown.Take(1), grown.Drop(1)} {
		for _, b := range []List[int]{of(), of(4), of(4, 5, 6, 7, 8, 9)} {
			for _, c := range []List[int]{of(), of(10)} {
				before := slices.Clone(a.Items)
				want := a.Concat(of()).Reverse().Reverse().Concat(b).Concat(c)
				got := a.Joined(b, c)
				again := a.Joined(of(99), c)
				if !slices.Equal(got.Items, want.Items) || !slices.Equal(a.Items, before) {
					t.Fatalf("%v joined %v %v: %v, want %v (left %v)", before, b.Items, c.Items, got.Items, want.Items, a.Items)
				}
				if !slices.Equal(got.Items, want.Items) || len(again.Items) != len(before)+1+len(c.Items) {
					t.Fatalf("a second join changed the first: %v", got.Items)
				}
				reversed := a.Reverse().Concat(b)
				if one := a.ReverseConcat(b); !slices.Equal(one.Items, reversed.Items) || !slices.Equal(a.Items, before) {
					t.Fatalf("%v reversed and %v: %v, want %v", before, b.Items, one.Items, reversed.Items)
				}
			}
		}
	}
}
