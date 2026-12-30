// Datalog semi-naive evaluation (`Fixpoint`) and equi-join (`JoinOn`) kernels.
//
// `Fixpoint` uses two-pointer sorted merge-difference (avoiding O(|cand| log |known|)
// indirect binary-search probes per round) and reuses ping-pong merge buffers across rounds.
// `JoinOn` uses an O(1) linked-list hash index for `intOrd` and `textOrd` keys (preserving
// exact ascending right-side order without sorting `right` or invoking indirect comparators).
package rt

import "slices"

const maxFacts = 2_000_000

// Fixpoint is semi-naive evaluation: each round sees which facts are new, and the known set
// stays sorted, so finding what is new and merging into known are both linear-time merges.
func Fixpoint[T any](order Ord[T], seed List[T], step func(known, fresh List[T]) List[T]) List[T] {
	compare := order.cmp
	sortDedup := func(items []T, clone bool) []T {
		if len(items) == 0 {
			return nil
		}
		out := items
		if clone {
			out = slices.Clone(items)
		}
		if len(out) > 1 {
			if order.natural == nil || !sortPlain(out) {
				slices.SortStableFunc(out, compare)
			}
			// In-place compaction avoiding closure overhead per comparison.
			w := 1
			for i := 1; i < len(out); i++ {
				if compare(out[w-1], out[i]) != 0 {
					out[w] = out[i]
					w++
				}
			}
			out = out[:w]
		}
		return out
	}
	var known, scratch []T
	fresh := sortDedup(seed.Items, true)
	for len(fresh) > 0 {
		need := len(known) + len(fresh)
		if need > maxFacts {
			Trap("fixpoint: more than 2,000,000 facts")
		}
		// Reuse ping-pong merge buffer when capacity suffices (grow cleanly when needed).
		if cap(scratch) < need {
			scratch = make([]T, 0, max(need, cap(scratch)*2))
		}
		merged := scratch[:0]
		i, j := 0, 0
		for i < len(known) && j < len(fresh) {
			if compare(known[i], fresh[j]) < 0 {
				merged = append(merged, known[i])
				i++
			} else {
				merged = append(merged, fresh[j])
				j++
			}
		}
		merged = append(merged, known[i:]...)
		merged = append(merged, fresh[j:]...)
		scratch = known
		known = merged

		raw := step(List[T]{Items: known}, List[T]{Items: fresh}).Items
		cand := sortDedup(raw, true)
		if len(cand) == 0 {
			break
		}
		// Compute `cand \ known` via linear two-pointer merge-diff when cand is dense,
		// or binary search when cand is tiny relative to known.
		var next []T
		if len(cand)*16 < len(known) {
			for _, fact := range cand {
				if _, old := slices.BinarySearchFunc(known, fact, compare); !old {
					next = append(next, fact)
				}
			}
		} else {
			ki, ci := 0, 0
			for ci < len(cand) && ki < len(known) {
				c := compare(known[ki], cand[ci])
				if c < 0 {
					ki++
				} else if c > 0 {
					next = append(next, cand[ci])
					ci++
				} else {
					ki++
					ci++
				}
			}
			if ci < len(cand) {
				next = append(next, cand[ci:]...)
			}
		}
		fresh = next
	}
	return List[T]{Items: known}
}

// JoinOn finds every (a, b) pair with leftKey(a) == rightKey(b) in left-major, right-original order.
// For Int and string natural orders (`intOrd`, `textOrd`), builds an O(1) linked-list hash index
// directly over `right` in reverse order so lookup visits matches in exact ascending index order
// without sorting `right` or making indirect comparator calls.
func JoinOn[A, B, K, C any](order Ord[K], left List[A], right List[B], leftKey func(A) K, rightKey func(B) K, combine func(A, B) C) List[C] {
	if len(left.Items) == 0 || len(right.Items) == 0 {
		return List[C]{}
	}
	// Fast O(1) hash-join specialization for natural Int and string keys.
	if order.natural != nil {
		var zero K
		switch any(zero).(type) {
		case Int:
			return joinOnInt(left.Items, right.Items, any(leftKey).(func(A) Int), any(rightKey).(func(B) Int), combine)
		case string:
			return joinOnString(left.Items, right.Items, any(leftKey).(func(A) string), any(rightKey).(func(B) string), combine)
		}
	}
	compare := order.cmp
	ks := make([]K, len(right.Items))
	for i, b := range right.Items {
		ks[i] = rightKey(b)
	}
	at := sortedPositions(ks, order)
	sorted := make([]K, len(ks))
	for i, j := range at {
		sorted[i] = ks[j]
	}
	out := make([]C, 0, min(len(left.Items), 64))
	for _, a := range left.Items {
		key := leftKey(a)
		var i int
		if order.find != nil {
			i, _ = order.find(sorted, key)
		} else {
			i, _ = slices.BinarySearchFunc(sorted, key, compare)
		}
		for ; i < len(sorted) && compare(sorted[i], key) == 0; i++ {
			if len(out) >= maxFacts {
				Trap("joinOn: more than 2,000,000 pairs")
			}
			out = append(out, combine(a, right.Items[at[i]]))
		}
	}
	return List[C]{Items: out}
}

func joinOnInt[A, B, C any](left []A, right []B, leftKey func(A) Int, rightKey func(B) Int, combine func(A, B) C) List[C] {
	heads := make(map[Int]int32, len(right))
	next := make([]int32, len(right))
	// Scan backwards so each bucket's linked list iterates right indices in ascending order.
	for i := len(right) - 1; i >= 0; i-- {
		k := rightKey(right[i])
		next[i] = heads[k]
		heads[k] = int32(i + 1)
	}
	out := make([]C, 0, min(len(left)*2, 4096))
	for _, a := range left {
		idx := heads[leftKey(a)]
		for idx != 0 {
			if len(out) >= maxFacts {
				Trap("joinOn: more than 2,000,000 pairs")
			}
			out = append(out, combine(a, right[idx-1]))
			idx = next[idx-1]
		}
	}
	return List[C]{Items: out}
}

func joinOnString[A, B, C any](left []A, right []B, leftKey func(A) string, rightKey func(B) string, combine func(A, B) C) List[C] {
	heads := make(map[string]int32, len(right))
	next := make([]int32, len(right))
	for i := len(right) - 1; i >= 0; i-- {
		k := rightKey(right[i])
		next[i] = heads[k]
		heads[k] = int32(i + 1)
	}
	out := make([]C, 0, min(len(left)*2, 4096))
	for _, a := range left {
		idx := heads[leftKey(a)]
		for idx != 0 {
			if len(out) >= maxFacts {
				Trap("joinOn: more than 2,000,000 pairs")
			}
			out = append(out, combine(a, right[idx-1]))
			idx = next[idx-1]
		}
	}
	return List[C]{Items: out}
}
