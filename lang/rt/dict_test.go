package rt

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// Dict against Go's map, with old versions checked to be unchanged by later updates.
func TestDict(t *testing.T) {
	d := NewDict[Int, int](IntOrd)
	model := map[Int]int{}
	type version struct {
		d     Dict[Int, int]
		model map[Int]int
	}
	var kept []version
	check := func(d Dict[Int, int], model map[Int]int) {
		if int(d.Size()) != len(model) {
			t.Fatalf("size %d, want %d", d.Size(), len(model))
		}
		var keys []Int
		for k, v := range model {
			keys = append(keys, k)
			if got := d.Get(k); !got.Some || got.Value != v {
				t.Fatalf("get %d: %v, want %d", k, got, v)
			}
		}
		slices.Sort(keys)
		first, last := d.FirstKey(), d.LastKey()
		if first.Some != (len(keys) > 0) || len(keys) > 0 && (first.Value != keys[0] || last.Value != keys[len(keys)-1]) {
			t.Fatalf("ends: %v %v", first, last)
		}
		if !slices.Equal(d.Keys().Items, keys) {
			t.Fatalf("keys differ: %d of them, want %d", len(d.Keys().Items), len(keys))
		}
	}
	r := rand.New(rand.NewPCG(1, 2))
	for i := range 200_000 {
		k := Int(r.IntN(5000))
		removing := r.IntN(100) < []int{20, 80}[i/20_000%2] // grow, then shrink, repeatedly
		if removing {
			d = d.Remove(k)
			delete(model, k)
		} else {
			d = d.Set(k, i)
			model[k] = i
		}
		if i%9973 == 0 {
			m := map[Int]int{}
			maps.Copy(m, model)
			kept = append(kept, version{d, m})
		}
		if d.Get(-1).Some {
			t.Fatal("found a key never set")
		}
	}
	for _, v := range kept {
		check(v.d, v.model)
	}
	// neighbours and ranges, after many removals have thinned the tree
	sparse := d
	for k := range model {
		if k%7 != 0 {
			sparse = sparse.Remove(k)
		}
	}
	keys := sparse.Keys().Items
	for probe := Int(-3); probe < 5010; probe++ {
		i, ok := slices.BinarySearch(keys, probe)
		ceiling, floor := sparse.CeilingKey(probe), sparse.FloorKey(probe)
		if ceiling.Some != (i < len(keys)) || ceiling.Some && ceiling.Value != keys[i] {
			t.Fatalf("ceiling %d: %v", probe, ceiling)
		}
		below := i - 1
		if ok {
			below = i
		}
		if floor.Some != (below >= 0) || floor.Some && floor.Value != keys[below] {
			t.Fatalf("floor %d: %v", probe, floor)
		}
		high := probe + 40
		j, _ := slices.BinarySearch(keys, high+1)
		if got := sparse.KeysBetween(probe, high).Items; !slices.Equal(got, keys[i:j]) {
			t.Fatalf("between %d and %d: %v, want %v", probe, high, got, keys[i:j])
		}
	}
	check(d, model)
	for k := range model {
		d = d.Remove(k)
	}
	check(d, map[Int]int{})
	check(dictFrom(IntOrd, []Int{}, []int{}), map[Int]int{})
	for _, n := range []int{1, 24, 25, 100, 577, 20000} {
		keys, vals, m := make([]Int, n), make([]int, n), map[Int]int{}
		for i := range n {
			keys[i], vals[i], m[Int(i)] = Int(i), i, i
		}
		built := dictFrom(IntOrd, keys, vals)
		check(built, m)
		m[Int(n)] = n
		check(built.Set(Int(n), n), m)
	}
}
