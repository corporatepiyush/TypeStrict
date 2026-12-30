// Dict is an immutable map kept in key order: a persistent B+tree whose nodes are never
// changed once shared.
//
// Data-Oriented Layout (`OPT-M3`):
//   - `Dict[K, V]` holds an 8-byte `*Ord[K]` pointer instead of a 32-byte inline `Ord[K]`
//     value (shrinking `Dict` from 56B → 32B and halving GC pointer scanning in nested dicts
//     like `Dict[Json, Dict[Int, bool]]`).
//   - Persistent updates keep exact-size slices and share `n.keys` directly on value overwrites,
//     avoiding wasted slack on small persistent maps.
//   - Owned in-place nodes (`SetOwned`/`ChangeOwned`/`RemoveOwned`) preallocate `cap = dictWidth`
//     once and shift inline without `slices.Insert` growth reallocations, while zeroing all
//     vacated slots for GC (`RT24`) and checking `!d.edit.sealed.Load()` (`RT7`).
package rt

import (
	"slices"
	"sync/atomic"
)

const dictWidth = 32 // max keys per leaf and children per internal node (height 2 for 1K keys)

// dnode is one node of a B+tree: sorted keys, values (leaves), or children (internal).
type dnode[K, V any] struct {
	owner *editor
	keys  []K
	vals  []V
	kids  []*dnode[K, V]
}

// editor marks the nodes one holder of a dictionary made for itself while updating it in
// place. A persistent update shares nodes with its result, so it ends that: the editor is
// sealed, and the next update in place takes a new one and copies what it touches.
type editor struct{ sealed atomic.Bool }

// Dict is an ordered map that never changes; an update shares all untouched nodes.
// Packed to 32 bytes (3 pointers first, 1 scalar int last) to minimize GC scan bytes.
type Dict[K, V any] struct {
	order *Ord[K]
	root  *dnode[K, V]
	edit  *editor
	count int
}

// share is what every operation does whose result has nodes in common with d.
func (d *Dict[K, V]) share() {
	if d.edit != nil {
		d.edit.sealed.Store(true)
		d.edit = nil
	}
}

// NewDict is an empty dictionary in the given order.
func NewDict[K, V any](order Ord[K]) Dict[K, V] {
	p := order.shared
	if p == nil {
		p = new(Ord[K])
		*p = order
	}
	return Dict[K, V]{order: p}
}

// each walks all entries in key order, safely handling empty dictionaries.
func (d Dict[K, V]) each(f func(K, V) bool) {
	d.root.each(f)
}

// search is the position of k among sorted keys, and whether it is there.
func (d *Dict[K, V]) search(keys []K, k K) (int, bool) {
	o := d.order
	if o.find != nil {
		return o.find(keys, k)
	}
	lo, hi := 0, len(keys)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if c := o.cmp(keys[mid], k); c < 0 {
			lo = mid + 1
		} else if c > 0 {
			hi = mid
		} else {
			return mid, true
		}
	}
	return lo, false
}

// childFor finds which child may hold a key.
func (d *Dict[K, V]) childFor(n *dnode[K, V], k K) int {
	i, found := d.search(n.keys, k)
	if found {
		i++
	}
	return i
}

// Get looks a key up.
func (d Dict[K, V]) Get(k K) Option[V] {
	n := d.root
	if n == nil {
		return None[V]()
	}
	for n.kids != nil {
		n = n.kids[d.childFor(n, k)]
	}
	if i, ok := d.search(n.keys, k); ok {
		return Some(n.vals[i])
	}
	return None[V]()
}

// GetOr looks a key up, returning fallback when absent without constructing Option[V].
// Stage 2 rewrites `d.Get(k).OrElse(fallback)` into GetOr.
func (d Dict[K, V]) GetOr(k K, fallback V) V {
	n := d.root
	if n == nil {
		return fallback
	}
	for n.kids != nil {
		n = n.kids[d.childFor(n, k)]
	}
	if i, ok := d.search(n.keys, k); ok {
		return n.vals[i]
	}
	return fallback
}

// Size is the number of keys.
func (d Dict[K, V]) Size() Int { return Int(d.count) }

// inserted is a copy of s with x at i, with room for nothing more.
func inserted[T any](s []T, i int, x T) []T {
	out := make([]T, len(s)+1)
	copy(out, s[:i])
	out[i] = x
	copy(out[i+1:], s[i:])
	return out
}

// replaced copies a slice with one element changed.
func replaced[T any](s []T, i int, x T) []T {
	out := slices.Clone(s)
	out[i] = x
	return out
}

// removed copies a slice without one element.
func removed[T any](s []T, i int) []T {
	out := make([]T, len(s)-1)
	copy(out, s[:i])
	copy(out[i:], s[i+1:])
	return out
}

// set returns the new subtree; if it had to split, also the key that divides it and the
// second half.
func (d *Dict[K, V]) set(n *dnode[K, V], k K, v V) (left *dnode[K, V], divider K, right *dnode[K, V], added bool) {
	if n.kids == nil {
		i, found := d.search(n.keys, k)
		if found {
			return &dnode[K, V]{keys: n.keys, vals: replaced(n.vals, i, v)}, divider, nil, false
		}
		keys, vals := inserted(n.keys, i, k), inserted(n.vals, i, v)
		if len(keys) <= dictWidth {
			return &dnode[K, V]{keys: keys, vals: vals}, divider, nil, true
		}
		half := len(keys) / 2
		return &dnode[K, V]{keys: keys[:half:half], vals: vals[:half:half]}, keys[half],
			&dnode[K, V]{keys: keys[half:], vals: vals[half:]}, true
	}
	i := d.childFor(n, k)
	child, key, sibling, added := d.set(n.kids[i], k, v)
	if sibling == nil {
		return &dnode[K, V]{keys: n.keys, kids: replaced(n.kids, i, child)}, divider, nil, added
	}
	keys := inserted(n.keys, i, key)
	kids := inserted(n.kids, i+1, sibling)
	kids[i] = child
	if len(kids) <= dictWidth {
		return &dnode[K, V]{keys: keys, kids: kids}, divider, nil, added
	}
	half := len(kids) / 2
	return &dnode[K, V]{keys: keys[: half-1 : half-1], kids: kids[:half:half]}, keys[half-1],
		&dnode[K, V]{keys: keys[half:], kids: kids[half:]}, added
}

// Set returns a dictionary with the key bound, copying only the path to it.
func (d Dict[K, V]) Set(k K, v V) Dict[K, V] {
	d.share()
	if d.root == nil {
		d.root, d.count = &dnode[K, V]{keys: []K{k}, vals: []V{v}}, 1
		return d
	}
	left, divider, right, added := d.set(d.root, k, v)
	if right != nil {
		left = &dnode[K, V]{keys: []K{divider}, kids: []*dnode[K, V]{left, right}}
	}
	d.root = left
	if added {
		d.count++
	}
	return d
}

// remove returns the subtree without k, nil if nothing is left of it.
func (d *Dict[K, V]) remove(n *dnode[K, V], k K) (*dnode[K, V], bool) {
	if n.kids == nil {
		i, found := d.search(n.keys, k)
		if !found {
			return n, false
		}
		if len(n.keys) == 1 {
			return nil, true
		}
		return &dnode[K, V]{keys: removed(n.keys, i), vals: removed(n.vals, i)}, true
	}
	i := d.childFor(n, k)
	child, found := d.remove(n.kids[i], k)
	if !found {
		return n, false
	}
	if child != nil {
		return &dnode[K, V]{keys: n.keys, kids: replaced(n.kids, i, child)}, true
	}
	if len(n.kids) == 1 {
		return nil, true
	}
	return &dnode[K, V]{keys: removed(n.keys, max(0, i-1)), kids: removed(n.kids, i)}, true
}

// Remove returns a dictionary without the key.
func (d Dict[K, V]) Remove(k K) Dict[K, V] {
	d.share()
	if d.root == nil {
		return d
	}
	root, found := d.remove(d.root, k)
	if !found {
		return d
	}
	for root != nil && root.kids != nil && len(root.kids) == 1 {
		root = root.kids[0]
	}
	d.root, d.count = root, d.count-1
	return d
}

// each calls f with every entry in key order, until it says to stop.
func (n *dnode[K, V]) each(f func(K, V) bool) bool {
	if n == nil {
		return true
	}
	if n.kids == nil {
		for i, k := range n.keys {
			if !f(k, n.vals[i]) {
				return false
			}
		}
		return true
	}
	for _, c := range n.kids {
		if !c.each(f) {
			return false
		}
	}
	return true
}

// Keys lists keys in order.
func (d Dict[K, V]) Keys() List[K] {
	out := make([]K, 0, d.count)
	d.root.each(func(k K, _ V) bool { out = append(out, k); return true })
	return List[K]{Items: out}
}

// dictFrom builds a tree from entries already in key order, each key once: O(n).
func dictFrom[K, V any](order Ord[K], keys []K, vals []V) Dict[K, V] {
	d := NewDict[K, V](order)
	d.count = len(keys)
	if len(keys) == 0 {
		return d
	}
	const fill = dictWidth * 3 / 4
	level := make([]*dnode[K, V], 0, (len(keys)+fill-1)/fill)
	firsts := make([]K, 0, cap(level))
	for from := 0; from < len(keys); from += fill {
		to := min(len(keys), from+fill)
		level = append(level, &dnode[K, V]{keys: keys[from:to:to], vals: vals[from:to:to]})
		firsts = append(firsts, keys[from])
	}
	for len(level) > 1 {
		above := make([]*dnode[K, V], 0, (len(level)+fill-1)/fill)
		aboveFirsts := make([]K, 0, cap(above))
		for from := 0; from < len(level); from += fill {
			to := min(len(level), from+fill)
			above = append(above, &dnode[K, V]{keys: firsts[from+1 : to : to], kids: level[from:to:to]})
			aboveFirsts = append(aboveFirsts, firsts[from])
		}
		level, firsts = above, aboveFirsts
	}
	d.root = level[0]
	return d
}

// compareEntries orders two dictionaries by their entries, for `derive`.
func (d Dict[K, V]) entries() (keys []any, vals []any) {
	d.root.each(func(k K, v V) bool { keys, vals = append(keys, k), append(vals, v); return true })
	return keys, vals
}

// Clone and Put are the transient forms of Set, for the stage-2 refiner. A tree is shared
// safely, so there is nothing to copy first: the copy only may not edit what it was given.
func (d Dict[K, V]) Clone() Dict[K, V] {
	d.share()
	return d
}

// Put updates a dictionary being built, in place where it owns the nodes.
func (d *Dict[K, V]) Put(k K, v V) { *d = d.SetOwned(k, v) }

// ---- updates in place, used only by the stage-2 refiner ----
// Used only where it has proved that nothing else will read d again. Nodes that d still
// shares with older versions are copied once with full dictWidth+1 capacity so subsequent
// inserts shift in place with ZERO slice reallocations.

// insertOwned inserts x at index i in s, shifting in place when cap(s) > len(s).
func insertOwned[T any](s []T, i int, x T) []T {
	n := len(s)
	if n < cap(s) {
		s = s[:n+1]
		copy(s[i+1:], s[i:n])
		s[i] = x
		return s
	}
	out := make([]T, n+1, dictWidth+1)
	copy(out, s[:i])
	out[i] = x
	copy(out[i+1:], s[i:])
	return out
}

// own gives a node d may change: itself, or a copy with full dictWidth+1 capacity.
// RT7: checks `!d.edit.sealed.Load()` so snapshots created inside a ChangeOwned
// callback (`change(old)`) can NEVER be mutated in place after sealing `d.edit`!
func (d *Dict[K, V]) own(n *dnode[K, V]) *dnode[K, V] {
	if n.owner == d.edit && d.edit != nil && !d.edit.sealed.Load() {
		return n
	}
	if d.edit == nil || d.edit.sealed.Load() {
		d.edit = new(editor)
	}
	capK := dictWidth + 1
	out := &dnode[K, V]{owner: d.edit, keys: append(make([]K, 0, capK), n.keys...)}
	if n.kids == nil {
		out.vals = append(make([]V, 0, capK), n.vals...)
	} else {
		out.kids = append(make([]*dnode[K, V], 0, capK), n.kids...)
	}
	return out
}

// editing marks a new round of in-place edits, so older copies are never touched.
func (d *Dict[K, V]) editing() {
	if d.edit == nil || d.edit.sealed.Load() {
		d.edit = new(editor)
	}
}

// cutAt splits s at i: the first part stays where it is (keeping full capacity), the second
// is a fresh slice with full dictWidth+1 capacity so it never reallocates until its next split.
func cutAt[T any](s []T, i int) ([]T, []T) {
	rest := append(make([]T, 0, dictWidth+1), s[i:]...)
	clear(s[i:])
	return s[:i], rest
}

// put inserts below a node, splitting it when full.
func (d *Dict[K, V]) put(n *dnode[K, V], k K, v V, change func(Option[V]) V) (left *dnode[K, V], divider K, right *dnode[K, V], added bool) {
	if n.kids == nil {
		i, found := d.search(n.keys, k)
		if change != nil { // before anything is touched: it may read the dictionary
			old := None[V]()
			if found {
				old = Some(n.vals[i])
			}
			v = change(old)
		}
		n = d.own(n)
		if found {
			n.vals[i] = v
			return n, divider, nil, false
		}
		n.keys, n.vals = insertOwned(n.keys, i, k), insertOwned(n.vals, i, v)
		if len(n.keys) <= dictWidth {
			return n, divider, nil, true
		}
		// Bias rightmost-edge splits (e.g. monotonic timestamps in LRU / sorted loads) so
		// left leaves stay ~94% full and leaf splits/cutAt allocations drop nearly 2x, while
		// keeping random inserts balanced at 50/50.
		splitAt := len(n.keys) / 2
		if i == len(n.keys)-1 {
			splitAt = len(n.keys) - 2
		}
		other := &dnode[K, V]{owner: d.edit}
		n.keys, other.keys = cutAt(n.keys, splitAt)
		n.vals, other.vals = cutAt(n.vals, splitAt)
		return n, other.keys[0], other, true
	}
	i := d.childFor(n, k)
	child, key, sibling, added := d.put(n.kids[i], k, v, change)
	n = d.own(n)
	n.kids[i] = child
	if sibling == nil {
		return n, divider, nil, added
	}
	n.keys, n.kids = insertOwned(n.keys, i, key), insertOwned(n.kids, i+1, sibling)
	if len(n.kids) <= dictWidth {
		return n, divider, nil, added
	}
	half := len(n.kids) / 2
	other := &dnode[K, V]{owner: d.edit}
	divider = n.keys[half-1]
	n.kids, other.kids = cutAt(n.kids, half)
	n.keys, other.keys = cutAt(n.keys, half)
	// RT24: zero the popped divider slot before reslicing so GC can reclaim large keys.
	var zeroK K
	n.keys[half-1] = zeroK
	n.keys = n.keys[:half-1]
	return n, divider, other, added
}

// SetOwned is Set for a dictionary stage two proved unshared.
func (d Dict[K, V]) SetOwned(k K, v V) Dict[K, V] { return d.insert(k, v, nil) }

// ChangeOwned is SetOwned of what change makes of the value there now, with one walk down the
// tree where a `get` and a `set` would take two.
func (d Dict[K, V]) ChangeOwned(k K, change func(Option[V]) V) Dict[K, V] {
	var none V
	return d.insert(k, none, change)
}

// Update is ChangeOwned on a dictionary still being built.
func (d *Dict[K, V]) Update(k K, change func(Option[V]) V) { *d = d.ChangeOwned(k, change) }

// insert is SetOwned, taking the value from change when there is one to ask.
func (d Dict[K, V]) insert(k K, v V, change func(Option[V]) V) Dict[K, V] {
	d.editing()
	if d.root == nil {
		if change != nil {
			v = change(None[V]())
			d.editing()
		}
		ks := make([]K, 1, 8)
		vs := make([]V, 1, 8)
		ks[0], vs[0] = k, v
		d.root, d.count = &dnode[K, V]{owner: d.edit, keys: ks, vals: vs}, 1
		return d
	}
	left, divider, right, added := d.put(d.root, k, v, change)
	if right != nil {
		ks := make([]K, 1, dictWidth+1)
		kids := make([]*dnode[K, V], 2, dictWidth+1)
		ks[0] = divider
		kids[0], kids[1] = left, right
		left = &dnode[K, V]{owner: d.edit, keys: ks, kids: kids}
	}
	d.root = left
	if added {
		d.count++
	}
	return d
}

// drop_ removes k in a single tree traversal, returning whether k was present and zeroing
// vacated slots for GC (`RT24`). Leaves nodes completely untouched when k is absent.
func (d *Dict[K, V]) drop_(n *dnode[K, V], k K) (*dnode[K, V], bool) {
	if n.kids == nil {
		i, found := d.search(n.keys, k)
		if !found {
			return n, false
		}
		if len(n.keys) == 1 {
			return nil, true
		}
		n = d.own(n)
		last := len(n.keys) - 1
		copy(n.keys[i:], n.keys[i+1:])
		copy(n.vals[i:], n.vals[i+1:])
		var zeroK K
		var zeroV V
		n.keys[last], n.vals[last] = zeroK, zeroV
		n.keys, n.vals = n.keys[:last], n.vals[:last]
		return n, true
	}
	i := d.childFor(n, k)
	child, found := d.drop_(n.kids[i], k)
	if !found {
		return n, false
	}
	if child == nil && len(n.kids) == 1 {
		return nil, true
	}
	n = d.own(n)
	if child != nil {
		n.kids[i] = child
		return n, true
	}
	at := max(0, i-1)
	lastK := len(n.keys) - 1
	lastC := len(n.kids) - 1
	copy(n.keys[at:], n.keys[at+1:])
	copy(n.kids[i:], n.kids[i+1:])
	var zeroK K
	n.keys[lastK] = zeroK
	n.kids[lastC] = nil
	n.keys, n.kids = n.keys[:lastK], n.kids[:lastC]
	return n, true
}

// RemoveOwned is Remove for an unshared dictionary (single-pass traversal).
func (d Dict[K, V]) RemoveOwned(k K) Dict[K, V] {
	if d.root == nil {
		return d
	}
	d.editing()
	root, found := d.drop_(d.root, k)
	if !found {
		return d
	}
	for root != nil && root.kids != nil && len(root.kids) == 1 {
		root = root.kids[0]
	}
	d.root, d.count = root, d.count-1
	return d
}

// end follows the first or the last branch down to a leaf.
func (d Dict[K, V]) end(last bool) Option[K] {
	n := d.root
	if n == nil {
		return None[K]()
	}
	for n.kids != nil {
		if last {
			n = n.kids[len(n.kids)-1]
		} else {
			n = n.kids[0]
		}
	}
	if last {
		return Some(n.keys[len(n.keys)-1])
	}
	return Some(n.keys[0])
}

// FirstKey and LastKey are the ends of the order.
func (d Dict[K, V]) FirstKey() Option[K] { return d.end(false) }
func (d Dict[K, V]) LastKey() Option[K]  { return d.end(true) }

// Fold visits entries in key order.
func (d Dict[K, V]) Fold[A any](start A, step func(A, K, V) A) A {
	d.root.each(func(k K, v V) bool { start = step(start, k, v); return true })
	return start
}

// CeilingKey is the smallest key not below k. A subtree may hold no such key even though
// the one after it does, so the search goes on to the next child.
func (d Dict[K, V]) CeilingKey(k K) Option[K] {
	var find func(n *dnode[K, V]) Option[K]
	find = func(n *dnode[K, V]) Option[K] {
		if n.kids == nil {
			if i, _ := d.search(n.keys, k); i < len(n.keys) {
				return Some(n.keys[i])
			}
			return None[K]()
		}
		for i := d.childFor(n, k); i < len(n.kids); i++ {
			if found := find(n.kids[i]); found.Some {
				return found
			}
		}
		return None[K]()
	}
	if d.root == nil {
		return None[K]()
	}
	return find(d.root)
}

// FloorKey is the greatest key not above k.
func (d Dict[K, V]) FloorKey(k K) Option[K] {
	var find func(n *dnode[K, V]) Option[K]
	find = func(n *dnode[K, V]) Option[K] {
		if n.kids == nil {
			i, ok := d.search(n.keys, k)
			if ok {
				return Some(n.keys[i])
			}
			if i > 0 {
				return Some(n.keys[i-1])
			}
			return None[K]()
		}
		for i := d.childFor(n, k); i >= 0; i-- {
			if found := find(n.kids[i]); found.Some {
				return found
			}
		}
		return None[K]()
	}
	if d.root == nil {
		return None[K]()
	}
	return find(d.root)
}

// KeysBetween walks only the subtrees that can hold keys in the range.
func (d Dict[K, V]) KeysBetween(low, high K) List[K] {
	var out []K
	var walk func(n *dnode[K, V])
	walk = func(n *dnode[K, V]) {
		if n.kids == nil {
			i, _ := d.search(n.keys, low)
			for ; i < len(n.keys) && d.order.cmp(n.keys[i], high) <= 0; i++ {
				out = append(out, n.keys[i])
			}
			return
		}
		for i := d.childFor(n, low); i < len(n.kids); i++ {
			if i > 0 && d.order.cmp(n.keys[i-1], high) > 0 {
				return
			}
			walk(n.kids[i])
		}
	}
	if d.root != nil && d.order.cmp(low, high) <= 0 {
		walk(d.root)
	}
	return List[K]{Items: out}
}
