package rt

import (
	"cmp"
	"slices"
)

// Pair is two values.
type Pair[A, B any] struct {
	First  A `json:"first"`
	Second B `json:"second"`
}

// Last is the final item, if any.
func (l List[T]) Last() Option[T] {
	if len(l.Items) == 0 {
		return None[T]()
	}
	return Some(l.Items[len(l.Items)-1])
}

// Count counts the items that pass.
func (l List[T]) Count(holds func(T) bool) Int {
	var n Int
	for _, x := range l.Items {
		if holds(x) {
			n++
		}
	}
	return n
}

// TakeWhile keeps the leading items that pass.
func (l List[T]) TakeWhile(holds func(T) bool) List[T] {
	for i, x := range l.Items {
		if !holds(x) {
			return List[T]{Items: l.Items[:i:i]}
		}
	}
	return l
}

// Unique drops repeats, keeping first appearances in order.
func (l List[T]) Unique(order Ord[T]) List[T] {
	sorted := slices.Clone(l.Items)
	if order.natural == nil || !sortPlain(sorted) {
		slices.SortStableFunc(sorted, order.cmp)
	}
	return List[T]{Items: slices.CompactFunc(sorted, order.Equals)}
}

// Chunk cannot be a method: Go would have to build List[List[List[T]]] and so on for ever.
func Chunk[T any](l List[T], size Int) List[List[T]] {
	out := make([]List[T], 0, len(l.Items)/max(1, int(size))+1)
	for c := range slices.Chunk(l.Items, int(size)) {
		out = append(out, List[T]{Items: c})
	}
	return List[List[T]]{Items: out}
}

// GroupBy sorts once by key, keeping the order within a key, and builds the tree from that.
func GroupBy[T, K any](l List[T], key func(T) K, order Ord[K]) Dict[K, List[T]] {
	ks := make([]K, len(l.Items))
	for i, x := range l.Items {
		ks[i] = key(x)
	}
	at := sortedPositions(ks, order)
	var keys []K
	var groups []List[T]
	items := make([]T, len(at))
	for from := 0; from < len(at); {
		first, to := ks[at[from]], from
		for ; to < len(at) && order.cmp(first, ks[at[to]]) == 0; to++ {
			items[to] = l.Items[at[to]]
		}
		keys, groups = append(keys, first), append(groups, List[T]{Items: items[from:to:to]})
		from = to
	}
	return dictFrom(order, keys, groups)
}

// sortedPositions is the stable sorted order of keys, as positions into them.
func sortedPositions[K any](keys []K, order Ord[K]) []int32 {
	if order.natural != nil {
		if at := plainOrder(any(keys)); at != nil {
			return at // numbers and text: no call through `order` while sorting
		}
	}
	at := make([]int32, len(keys))
	for i := range at {
		at[i] = int32(i)
	}
	slices.SortStableFunc(at, func(a, b int32) int { return order.cmp(keys[a], keys[b]) })
	return at
}

// plainOrder is the stable sorted order of numbers or text, as positions; nil for other keys.
func plainOrder(keys any) []int32 {
	switch k := keys.(type) {
	case []Int:
		return positions(k)
	case []string:
		return positions(k)
	}
	return nil
}

// positions sorts (key, position) pairs, with the comparison written into the sort.
func positions[K cmp.Ordered](keys []K) []int32 {
	type placed struct {
		k  K
		at int32
	}
	p := make([]placed, len(keys))
	for i, k := range keys {
		p[i] = placed{k, int32(i)}
	}
	slices.SortFunc(p, func(a, b placed) int {
		if c := cmp.Compare(a.k, b.k); c != 0 {
			return c
		}
		return int(a.at - b.at)
	})
	at := make([]int32, len(p))
	for i := range p {
		at[i] = p[i].at
	}
	return at
}

// Sum adds integers, checking overflow.
func Sum(l List[Int]) Int {
	var total Int
	for _, x := range l.Items {
		total = total.Add(x)
	}
	return total
}

// Collect turns results into one result: the first error wins.
func Collect[T any](l List[Result[T]]) Result[List[T]] {
	out := make([]T, 0, len(l.Items))
	for _, r := range l.Items {
		if r.IsErr {
			return Err[List[T]](r.Err)
		}
		out = append(out, r.Value)
	}
	return Ok(List[T]{Items: out})
}

// Somes keeps the present values.
func Somes[T any](l List[Option[T]]) List[T] {
	out := make([]T, 0, len(l.Items))
	for _, o := range l.Items {
		if o.Some {
			out = append(out, o.Value)
		}
	}
	return List[T]{Items: out}
}

// Enumerate pairs each item with its index.
func Enumerate[T, R any](l List[T], make_ func(Int, T) R) List[R] {
	out := make([]R, len(l.Items))
	for i, x := range l.Items {
		out[i] = make_(Int(i), x)
	}
	return List[R]{Items: out}
}

// Partition splits by a test in one pass.
func Partition[T, R any](l List[T], holds func(T) bool, pair func(List[T], List[T]) R) R {
	// one array of the right size: what passes fills it from the front, the rest from the back
	out := make([]T, len(l.Items))
	i, j := 0, len(out)
	for _, x := range l.Items {
		if holds(x) {
			out[i] = x
			i++
		} else {
			j--
			out[j] = x
		}
	}
	slices.Reverse(out[j:])
	return pair(List[T]{Items: out[:i:i]}, List[T]{Items: out[j:]})
}

// Min is the least item of a non-empty list.
func (l List[T]) Min(order Ord[T]) T {
	least := l.Items[0]
	for _, x := range l.Items[1:] {
		if order.cmp(x, least) < 0 {
			least = x
		}
	}
	return least
}

// ListView is a list seen as empty or as a head and a tail that shares its memory.
type ListView[T any] interface {
	isListView(T)
	Tag__() string
}

// Nil and Cons are the two cases of viewing a list as head and tail.
type Nil[T any] struct{}
type Cons[T any] struct {
	Head T
	Tail List[T]
}

// The methods that make both a ListView.
func (Nil[T]) isListView(T)   {}
func (Cons[T]) isListView(T)  {}
func (Nil[T]) Tag__() string  { return "nil" }
func (Cons[T]) Tag__() string { return "cons" }

// View lets a program match on a list without copying it.
func View[T any](l List[T]) ListView[T] {
	if len(l.Items) == 0 {
		return Nil[T]{}
	}
	return Cons[T]{l.Items[0], List[T]{Items: l.Items[1:]}}
}
