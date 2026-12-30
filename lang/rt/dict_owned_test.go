package rt

import (
	"maps"
	"math/rand/v2"
	"testing"
)

// Updates in place must give what persistent updates give, and must never change a version
// that a persistent update shared nodes with.
func TestOwnedDictKeepsOlderVersions(t *testing.T) {
	order := Ord[Int]{natural: func(a, b Int) int { return int(a - b) }}
	rng := rand.New(rand.NewPCG(1, 2))
	type version struct {
		dict  Dict[Int, Int]
		model map[Int]Int
	}
	same := func(v version, at string) {
		if int(v.dict.Size()) != len(v.model) {
			t.Fatalf("%s: size %d, want %d", at, v.dict.Size(), len(v.model))
		}
		last, seen := Int(-1), 0
		v.dict.root.each(func(k Int, x Int) bool {
			if k <= last || v.model[k] != x {
				t.Fatalf("%s: key %d is %d, want %d (previous %d)", at, k, x, v.model[k], last)
			}
			last, seen = k, seen+1
			return true
		})
		if seen != len(v.model) {
			t.Fatalf("%s: %d entries, want %d", at, seen, len(v.model))
		}
	}
	copyOf := func(m map[Int]Int) map[Int]Int {
		out := map[Int]Int{}
		maps.Copy(out, m)
		return out
	}
	for round := range 40 {
		current := version{NewDict[Int, Int](order), map[Int]Int{}}
		var kept []version
		keys := int64(20 + rng.IntN(5000))
		for range 6000 {
			k, x := Int(rng.Int64N(keys)), Int(rng.Int64N(1000))
			switch rng.IntN(20) {
			case 0: // a persistent update branching off: the old one stays in use
				kept = append(kept, version{current.dict, copyOf(current.model)})
				current.dict = current.dict.Set(k, x)
				current.model[k] = x
			case 1:
				kept = append(kept, version{current.dict, copyOf(current.model)})
				current.dict = current.dict.Remove(k)
				delete(current.model, k)
			case 2: // a branch that is itself updated in place
				branch := version{current.dict.Set(k, x), copyOf(current.model)}
				branch.model[k] = x
				for range 50 {
					j := Int(rng.Int64N(keys))
					branch.dict = branch.dict.SetOwned(j, x)
					branch.model[j] = x
				}
				kept = append(kept, branch)
			case 3:
				kept = append(kept, version{current.dict.Clone(), copyOf(current.model)})
				current.dict = current.dict.Clone()
			case 4, 5, 6, 7:
				current.dict = current.dict.RemoveOwned(k)
				delete(current.model, k)
			default:
				current.dict = current.dict.SetOwned(k, x)
				current.model[k] = x
			}
			if len(kept) > 30 {
				kept = kept[len(kept)-30:]
			}
		}
		same(current, "current")
		for _, v := range kept {
			same(v, "kept")
		}
		_ = round
	}
}
