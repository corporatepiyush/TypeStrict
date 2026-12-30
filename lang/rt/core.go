// Package rt is the run-time side of the prelude. Compiled programs import it.
package rt

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

// Unit is the result of work that has nothing to say.
type Unit struct{}

// Trap stops the program on a failed run-time guarantee.
// OPT-C2: //go:noinline keeps cold trap paths out of hot caller instruction caches and
// prevents register spills in tight arithmetic/indexing loops.
//
//go:noinline
func Trap(what string) { panic("trap: " + what) }

// Unreachable marks the end of an exhaustive switch.
//
//go:noinline
func Unreachable() { Trap("unreachable") }

// Option and Result are plain values: no allocation and no interface.
type Option[T any] struct {
	Value T
	Some  bool
}

// Some and None build an Option, the language's replacement for null.
func Some[T any](v T) Option[T] { return Option[T]{v, true} }
func None[T any]() Option[T]    { return Option[T]{} }

// Tag__ reports "some" or "none" so rt.TagOf works on Option values widened into any-unions (`RT8`).
func (o Option[T]) Tag__() string {
	if o.Some {
		return "some"
	}
	return "none"
}

// Map and AndThen work on a present value and pass absence along; OrElse supplies a default.
func (o Option[T]) Map[U any](f func(T) U) Option[U] {
	if !o.Some {
		return None[U]()
	}
	return Some(f(o.Value))
}

func (o Option[T]) AndThen[U any](f func(T) Option[U]) Option[U] {
	if !o.Some {
		return None[U]()
	}
	return f(o.Value)
}

func (o Option[T]) OrElse(fallback T) T {
	if o.Some {
		return o.Value
	}
	return fallback
}

// Result carries its error untyped; the checker has already fixed what it can be.
type Result[T any] struct {
	Value T
	Err   any
	IsErr bool
}

// Ok and Err build a Result, the language's replacement for exceptions.
func Ok[T any](v T) Result[T]    { return Result[T]{Value: v} }
func Err[T any](e any) Result[T] { return Result[T]{Err: e, IsErr: true} }

// Tag__ reports "ok" or "err" so rt.TagOf works on Result values widened into any-unions (`RT8`).
func (r Result[T]) Tag__() string {
	if r.IsErr {
		return "err"
	}
	return "ok"
}

// Map, AndThen and MapError transform whichever side a Result holds.
func (r Result[T]) Map[U any](f func(T) U) Result[U] {
	if r.IsErr {
		return Err[U](r.Err)
	}
	return Ok(f(r.Value))
}

func (r Result[T]) AndThen[U any](f func(T) Result[U]) Result[U] {
	if r.IsErr {
		return Err[U](r.Err)
	}
	return f(r.Value)
}

func (r Result[T]) MapError(f func(any) any) Result[T] {
	if r.IsErr {
		return Err[T](f(r.Err))
	}
	return r
}

// ---- text ----

// Text functions: length counts characters, not bytes.
func Length(s string) Int              { return Int(utf8.RuneCountInString(s)) }
func Split(s, sep string) List[string] { return List[string]{Items: strings.Split(s, sep)} }
func Join(parts List[string], sep string) string {
	return strings.Join(parts.Items, sep)
}

// ParseInt and ParseFloat give none for text that is not a number.
func ParseInt(s string) Option[Int] {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return None[Int]()
	}
	return Some(Int(n))
}

// ParseIntOr parses a base-10 integer or returns fallback without constructing Option[Int].
// Stage 2 rewrites `rt.ParseInt(s).OrElse(fallback)` into ParseIntOr.
func ParseIntOr(s string, fallback Int) Int {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fallback
	}
	return Int(n)
}

func ParseFloat(s string) Option[float64] {
	f, err := strconv.ParseFloat(s, 64)
	// digits, a point and an exponent: not Go's `1_000` or `0x1p3`
	if err != nil || strings.ContainsAny(s, "_xXpP") || math.IsNaN(f) || math.IsInf(f, 0) {
		return None[float64]()
	}
	return Some(f)
}

// ParseFloatOr parses a JSON/JS float or returns fallback without constructing Option[float64].
// Stage 2 rewrites `rt.ParseFloat(s).OrElse(fallback)` into ParseFloatOr.
func ParseFloatOr(s string, fallback float64) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || strings.ContainsAny(s, "_xXpP") || math.IsNaN(f) || math.IsInf(f, 0) {
		return fallback
	}
	return f
}

// FloatText and BoolText format concrete primitive values without interface boxing through Text(any).
func FloatText(v float64) string { return numberText(v) }
func BoolText(v bool) string     { return strconv.FormatBool(v) }

// numberText writes a number as JSON and JavaScript do: in full from a millionth up to 10^21,
// with an exponent outside that.
func numberText(v float64) string {
	if size := math.Abs(v); size != 0 && (size < 1e-6 || size >= 1e21) {
		text := strconv.FormatFloat(v, 'e', -1, 64)
		return strings.Replace(strings.Replace(text, "e-0", "e-", 1), "e+0", "e+", 1)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Finite rejects NaN and infinity.
func Finite(f float64) Option[float64] {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return None[float64]()
	}
	return Some(f)
}

// ToInt converts a float only when it fits in signed int64.
// Uses a single `math.Abs(f) < 0x1p63` check on the hot path (rejecting NaN, ±Inf,
// and >= 2^63 in one compare) with `-0x1p63` (exact math.MinInt64) on the cold edge.
func ToInt(f float64) Option[Int] {
	if math.Abs(f) < 0x1p63 {
		return Some(Int(f))
	}
	if f == -0x1p63 {
		return Some(Int(math.MinInt64))
	}
	return None[Int]()
}

// ToIntOr converts a float when it fits, or returns fallback without constructing Option[Int].
// Stage 2 rewrites `rt.ToInt(f).OrElse(fallback)` into ToIntOr.
func ToIntOr(f float64, fallback Int) Int {
	if math.Abs(f) < 0x1p63 {
		return Int(f)
	}
	if f == -0x1p63 {
		return Int(math.MinInt64)
	}
	return fallback
}

// Text renders a value for output.
func Text(v any) string {
	switch v := v.(type) {
	case float64:
		return numberText(v)
	case bool:
		return strconv.FormatBool(v)
	}
	Trap("text")
	return ""
}

// ---- lists: immutable ----

// List is immutable. Its items are a slice, which may have room after them: `end` says how
// much of that room is taken, and whoever holds the version that reaches that far may take
// the next place without copying. So appending to the latest version costs O(1) amortised,
// and every older version still sees exactly its own items. The place is claimed
// atomically, since lists are shared between tasks.
type List[T any] struct {
	Items []T
	end   *atomic.Int64 // nil: an append must copy
}

// ListOf wraps a slice as a list without copying.
func ListOf[T any](items ...T) List[T] { return List[T]{Items: items} }

// Range is the integers from `from` up to `to`.
func Range(from, to Int) List[Int] {
	if to <= from {
		return List[Int]{}
	}
	if uint64(to-from) > maxListed {
		Trap("a range held as a list has at most 134,217,728 numbers")
	}
	out := make([]Int, 0, to-from)
	for i := from; i < to; i++ {
		out = append(out, i)
	}
	return List[Int]{Items: out}
}

// Span sizes a walked range: the same trap as building it, never a wrapped or impossible size.
func Span(from, to Int) int {
	if to <= from {
		return 0
	}
	if uint64(to-from) > maxListed {
		Trap("a range held as a list has at most 134,217,728 numbers")
	}
	return int(to - from)
}

// Boxed once so List.At and List.Ref stay well below Go's inline cost threshold
// (calling Trap("...") directly allocates/costs more inliner budget).
var indexOutOfRange any = "trap: a list index is out of range"

// Len, Head and Get read a list; Get is the safe form.
func (l List[T]) Len() Int { return Int(len(l.Items)) }
func (l List[T]) Head() T  { return l.Items[0] }
func (l List[T]) Get(i Int) Option[T] {
	if uint64(i) >= uint64(len(l.Items)) {
		return None[T]()
	}
	return Some(l.Items[i])
}

// GetOr returns item i, or fallback when out of range.
// Stage 2 rewrites `xs.Get(i).OrElse(fallback)` into GetOr to avoid constructing
// an intermediate Option[T] in hot loops.
func (l List[T]) GetOr(i Int, fallback T) T {
	if uint64(i) < uint64(len(l.Items)) {
		return l.Items[i]
	}
	return fallback
}

// At is the checked read stage two and fused loops use.
func (l List[T]) At(i Int) T {
	if uint64(i) >= uint64(len(l.Items)) {
		panic(indexOutOfRange)
	}
	return l.Items[i]
}

// Ref is At without the copy, and Slot the place to write, nil where `set` would change nothing.
// Only the second stage writes these, for a list it has proved no one else holds.
func (l List[T]) Ref(i Int) *T {
	if uint64(i) >= uint64(len(l.Items)) {
		panic(indexOutOfRange)
	}
	return &l.Items[i]
}

// Slot is where the item at i lies, or nil for an index the list does not have.
func (l List[T]) Slot(i Int) *T {
	if uint64(i) >= uint64(len(l.Items)) {
		return nil
	}
	return &l.Items[i]
}

// Append shares the spare room of the array when it can, so repeated appends stay linear.
func (l List[T]) Append(x T) List[T] {
	n := len(l.Items)
	if l.end != nil && n < cap(l.Items) && l.end.CompareAndSwap(int64(n), int64(n+1)) {
		return List[T]{append(l.Items, x), l.end}
	}
	if n < smallList { // copying this few is cheaper than keeping room and a count for it
		items := make([]T, n+1)
		copy(items, l.Items)
		items[n] = x
		return List[T]{Items: items}
	}
	items := make([]T, n+1, roomFor(n+1))
	copy(items, l.Items)
	items[n] = x
	return listWithRoom(items)
}

// Concat joins two lists, reusing room where no one else has claimed it.
// OPT-M1: skips allocating an *atomic.Int64 room counter for small lists (<= smallList).
func (l List[T]) Concat(o List[T]) List[T] {
	n, m := len(l.Items), len(o.Items)
	switch {
	case m == 0:
		return l
	case n == 0:
		return o
	case l.end != nil && n+m <= cap(l.Items) && l.end.CompareAndSwap(int64(n), int64(n+m)):
		return List[T]{append(l.Items, o.Items...), l.end}
	}
	total := n + m
	if total <= smallList {
		items := make([]T, total)
		copy(items, l.Items)
		copy(items[n:], o.Items)
		return List[T]{Items: items}
	}
	items := make([]T, n, roomFor(total))
	copy(items, l.Items)
	return listWithRoom(append(items, o.Items...))
}

// Joined is Concat of several lists at once: one result, none of the lists between.
// OPT-M1: skips allocating *atomic.Int64 room counter for small lists (<= smallList).
func (l List[T]) Joined(others ...List[T]) List[T] {
	n := len(l.Items)
	total := n
	for _, o := range others {
		total += len(o.Items)
	}
	if total == n {
		return l
	}
	// as Concat does: into the room after l where nothing else has taken it
	grows := l.end != nil && total <= cap(l.Items) && l.end.CompareAndSwap(int64(n), int64(total))
	items := l.Items
	if !grows {
		if total <= smallList {
			items = make([]T, 0, total)
			items = append(items, l.Items...)
			for _, o := range others {
				items = append(items, o.Items...)
			}
			return List[T]{Items: items}
		}
		items = append(make([]T, 0, roomFor(total)), l.Items...)
	}
	for _, o := range others {
		items = append(items, o.Items...)
	}
	if grows {
		return List[T]{items, l.end}
	}
	return listWithRoom(items)
}

// ReverseConcat is the list reversed and then o, made once.
func (l List[T]) ReverseConcat(o List[T]) List[T] {
	n, m := len(l.Items), len(o.Items)
	switch {
	case m == 0:
		return l.Reverse()
	case n == 0:
		return o
	}
	// no spare room, as a reversed list has none: the first thing appended makes it
	items := make([]T, n+m)
	for i, x := range l.Items {
		items[n-1-i] = x
	}
	copy(items[n:], o.Items)
	return List[T]{Items: items}
}

const smallList = 8

// roomFor is the capacity to give a list that has just grown to n items.
func roomFor(n int) int { return n + n/2 + 4 }

// listWithRoom marks a slice whose spare capacity an append may claim.
func listWithRoom[T any](items []T) List[T] {
	end := new(atomic.Int64)
	end.Store(int64(len(items)))
	return List[T]{items, end}
}

// Take and Drop are slices of the same array, costing nothing.
func (l List[T]) Take(n Int) List[T] { return List[T]{Items: l.Items[:max(0, min(n, l.Len()))]} }
func (l List[T]) Drop(n Int) List[T] { return List[T]{Items: l.Items[max(0, min(n, l.Len())):]} }

// Reverse returns a reversed copy.
func (l List[T]) Reverse() List[T] {
	out := slices.Clone(l.Items)
	slices.Reverse(out)
	return List[T]{Items: out}
}

// Map, FlatMap and Filter build a new list; the compiler fuses chains of them when it can.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make([]U, len(l.Items))
	for i, x := range l.Items {
		out[i] = f(x)
	}
	return List[U]{Items: out}
}
func (l List[T]) FlatMap[U any](f func(T) List[U]) List[U] {
	var out []U
	for i, x := range l.Items {
		piece := f(x).Items
		if need := len(out) + len(piece); need > cap(out) {
			// room for what the rest will likely bring, judged by what has come, and never
			// more than eight times what is there: one long piece must not reserve for all
			room := min(need/(i+1)*len(l.Items), 8*need)
			out = append(make([]U, 0, max(need, room, 2*cap(out))), out...)
		}
		out = append(out, piece...)
	}
	return List[U]{Items: out}
}
func (l List[T]) Filter(keep func(T) bool) List[T] {
	out := make([]T, 0, len(l.Items))
	for _, x := range l.Items {
		if keep(x) {
			out = append(out, x)
		}
	}
	return List[T]{Items: out}
}

// Find, All and Any stop as soon as the answer is known.
func (l List[T]) Find(wanted func(T) bool) Option[T] {
	for _, x := range l.Items {
		if wanted(x) {
			return Some(x)
		}
	}
	return None[T]()
}
func (l List[T]) All(holds func(T) bool) bool {
	return !slices.ContainsFunc(l.Items, func(x T) bool { return !holds(x) })
}
func (l List[T]) Any(holds func(T) bool) bool { return slices.ContainsFunc(l.Items, holds) }

// Fold and Reduce combine the items in order.
func (l List[T]) Fold[A any](start A, step func(A, T) A) A {
	for _, x := range l.Items {
		start = step(start, x)
	}
	return start
}
func (l List[T]) Reduce(step func(T, T) T) T {
	total := l.Items[0]
	for _, x := range l.Items[1:] {
		total = step(total, x)
	}
	return total
}

// SortBy returns a sorted copy, keeping the order of equal items.
func (l List[T]) SortBy(order Ord[T]) List[T] {
	out := slices.Clone(l.Items)
	if order.natural != nil && sortPlain(out) {
		return List[T]{Items: out}
	}
	slices.SortStableFunc(out, order.cmp)
	return List[T]{Items: out}
}

// sortPlain sorts numbers and text without a call per comparison. Equal ones cannot be told
// apart, so there is no order among them to keep.
func sortPlain(items any) bool {
	switch x := items.(type) {
	case []Int:
		sortInts(x)
	case []string:
		slices.Sort(x)
	default:
		return false
	}
	return true
}

// Max is the greatest item of a non-empty list.
func (l List[T]) Max(order Ord[T]) T { return slices.MaxFunc(l.Items, order.cmp) }

// NonEmpty proves a list has items, so later code need not check.
func (l List[T]) NonEmpty() Option[List[T]] {
	if len(l.Items) == 0 {
		return None[List[T]]()
	}
	return Some(l)
}

// Text operations passed through to Go's library.
func Contains(s, part string) bool      { return strings.Contains(s, part) }
func Trim(s string) string              { return strings.TrimSpace(s) }
func Upper(s string) string             { return strings.ToUpper(s) }
func StartsWith(s, p string) bool       { return strings.HasPrefix(s, p) }
func Replace(s, from, to string) string { return strings.ReplaceAll(s, from, to) }

// Zip combines two lists item by item.
func Zip[A, B, R any](a List[A], b List[B], pair func(A, B) R) List[R] {
	out := make([]R, min(len(a.Items), len(b.Items)))
	for i := range out {
		out[i] = pair(a.Items[i], b.Items[i])
	}
	return List[R]{Items: out}
}

// CheckIndex and SameLength turn a bounds condition into a value that proves it.
func CheckIndex[T any](l List[T], i Int) Option[Int] {
	if i < 0 || i >= l.Len() {
		return None[Int]()
	}
	return Some(i)
}

// SameLength checks that `other` has the same length as `a` and returns `Some(other)` (`P6`).
func SameLength[A, B any](a List[A], b List[B]) Option[List[B]] {
	if len(a.Items) != len(b.Items) {
		return None[List[B]]()
	}
	return Some(b)
}

// Quotient is IEEE division.
func Quotient(a, b float64) float64 { return a / b }

// ---- transient forms, used only by the stage-2 refiner ----
// They change a value in place. The refiner calls Clone first and proves that nothing
// else can see the value while it is being built.

// Clone, Push and PushAll are for stage two's accumulators, on a list only it can see.
// Clearing `end` ensures no stale shared append counter survives in-place growth (`RT22`).
func (l List[T]) Clone() List[T]     { return List[T]{Items: slices.Clone(l.Items)} }
func (l *List[T]) Push(x T)          { l.Items = append(l.Items, x); l.end = nil }
func (l *List[T]) PushAll(o List[T]) { l.Items = append(l.Items, o.Items...); l.end = nil }

// Reserve makes room for n more pushes at once, for a loop whose turns are counted.
func (l *List[T]) Reserve(n int) { l.Items = slices.Grow(l.Items, n); l.end = nil }

// The dictionaries of the built-in monads carry no data: a call on one is compiled directly.
type OptionMonad struct{}

// ListMonad is the list's dictionary for code generic over containers.
type ListMonad struct{}

// holds reports that there is an item at i.
func (l List[T]) holds(i Int) bool { return uint64(i) < uint64(len(l.Items)) }

// Set returns a copy with one item changed.
// OPT-C3: inline uint64 bounds check + O(1) zero-alloc return on OOB (immutable items).
func (l List[T]) Set(i Int, x T) List[T] {
	if uint64(i) >= uint64(len(l.Items)) {
		return List[T]{Items: l.Items}
	}
	out := make([]T, len(l.Items))
	copy(out, l.Items)
	out[i] = x
	return List[T]{Items: out}
}

// InsertAt returns a copy with an item inserted.
func (l List[T]) InsertAt(i Int, x T) List[T] {
	i = max(0, min(i, l.Len())) // as `Data.Sequence.insertAt`: before the start or after the end
	out := make([]T, len(l.Items)+1)
	copy(out, l.Items[:i])
	out[i] = x
	copy(out[i+1:], l.Items[i:])
	return List[T]{Items: out}
}

// RemoveAt returns a copy without one item.
func (l List[T]) RemoveAt(i Int) List[T] {
	if uint64(i) >= uint64(len(l.Items)) {
		return List[T]{Items: l.Items}
	}
	out := make([]T, len(l.Items)-1)
	copy(out, l.Items[:i])
	copy(out[i:], l.Items[i+1:])
	return List[T]{Items: out}
}

// Swap returns a copy with two items exchanged.
func (l List[T]) Swap(i, j Int) List[T] {
	n := uint64(len(l.Items))
	if uint64(i) >= n || uint64(j) >= n {
		return List[T]{Items: l.Items}
	}
	out := slices.Clone(l.Items)
	out[i], out[j] = out[j], out[i]
	return List[T]{Items: out}
}

// Update returns a copy with one item transformed.
func (l List[T]) Update(i Int, change func(T) T) List[T] {
	if uint64(i) >= uint64(len(l.Items)) {
		return List[T]{Items: l.Items}
	}
	out := slices.Clone(l.Items)
	out[i] = change(out[i])
	return List[T]{Items: out}
}

// DropLast shares the storage; an append to what it returns copies.
func (l List[T]) DropLast() List[T] {
	return List[T]{Items: l.Items[:max(0, len(l.Items)-1)]}
}

const maxListed = 1 << 27

// Filled and Generate build a list of a given size, with a limit on it.
func Filled[T any](count Int, value T) List[T] {
	if count > maxListed {
		Trap("a list holds at most 134,217,728 items")
	}
	out := make([]T, max(0, count))
	for i := range out {
		out[i] = value
	}
	return List[T]{Items: out}
}

func Generate[T any](count Int, at func(Int) T) List[T] {
	if count > maxListed {
		Trap("a list holds at most 134,217,728 items")
	}
	out := make([]T, max(0, count))
	for i := range out {
		out[i] = at(Int(i))
	}
	return List[T]{Items: out}
}

// ---- updates in place, used only by the stage-2 refiner ----
// Each is the persistent update of the same name done to the list's own storage. The refiner
// uses one only where it has proved that nothing else holds that storage.

// AppendOwned appends x to an unshared list using Go's native slice growth, skipping
// smallList per-element copies, *atomic.Int64 heap allocation, and atomic CAS.
// Clearing end ensures that if the returned list later becomes shared, any subsequent
// persistent Append will safely copy instead of racing on an outdated end counter.
func (l List[T]) AppendOwned(x T) List[T] {
	return List[T]{Items: append(l.Items, x)}
}

// ConcatOwned appends o's items into an unshared list. When l is empty and o is
// non-empty, append allocates a fresh backing slice so o's storage is never aliased.
func (l List[T]) ConcatOwned(o List[T]) List[T] {
	if len(o.Items) == 0 {
		return l
	}
	return List[T]{Items: append(l.Items, o.Items...)}
}

// SetOwned writes in place, used only where stage two proved no one else holds the list.
// OPT-C3: inline unsigned bounds check keeps SetOwned/SwapOwned/UpdateOwned below Go's inline cost.
func (l List[T]) SetOwned(i Int, x T) List[T] {
	if uint64(i) < uint64(len(l.Items)) {
		l.Items[i] = x
	}
	return l
}

// SwapOwned exchanges in place, the core of an unshared sort.
func (l List[T]) SwapOwned(i, j Int) List[T] {
	n := uint64(len(l.Items))
	if uint64(i) < n && uint64(j) < n {
		l.Items[i], l.Items[j] = l.Items[j], l.Items[i]
	}
	return l
}

// UpdateOwned transforms one item in place.
func (l List[T]) UpdateOwned(i Int, change func(T) T) List[T] {
	if uint64(i) < uint64(len(l.Items)) {
		l.Items[i] = change(l.Items[i])
	}
	return l
}

// resized records how far the storage is now used, so that appending goes on in place.
func (l List[T]) resized(items []T) List[T] {
	if l.end == nil {
		return listWithRoom(items)
	}
	l.end.Store(int64(len(items)))
	return List[T]{items, l.end}
}

// ReversePrefix is the list with its first n items reversed, made once: what
// `take(n).reverse().concat(drop(n))` says.
func (l List[T]) ReversePrefix(n Int) List[T] {
	out := slices.Clone(l.Items)
	slices.Reverse(out[:max(0, min(n, l.Len()))])
	return List[T]{Items: out}
}

// ReversePrefixOwned does that where the list lies, for one nothing else holds.
func (l List[T]) ReversePrefixOwned(n Int) List[T] {
	slices.Reverse(l.Items[:max(0, min(n, l.Len()))])
	return l
}

// RotateLeftPrefix is `l.Take(n).Drop(1).Concat(ListOf(l.At(0))).Concat(l.Drop(n))`
// made in one allocation instead of three intermediate slices. Preserves exact At(0)
// out-of-range trap on empty lists and exact semantics for n <= 0.
func (l List[T]) RotateLeftPrefix(n Int) List[T] {
	if len(l.Items) == 0 {
		panic(indexOutOfRange)
	}
	if n <= 0 {
		out := make([]T, len(l.Items)+1)
		out[0] = l.Items[0]
		copy(out[1:], l.Items)
		return List[T]{Items: out}
	}
	out := slices.Clone(l.Items)
	k := int(min(n, Int(len(out))))
	if k > 1 {
		first := out[0]
		copy(out[:k-1], out[1:k])
		out[k-1] = first
	}
	return List[T]{Items: out}
}

// RotateLeftPrefixOwned left-rotates the first n elements in place with zero allocations,
// used only where Stage 2 has proved no other holder can observe l's backing slice.
func (l List[T]) RotateLeftPrefixOwned(n Int) List[T] {
	if len(l.Items) == 0 {
		panic(indexOutOfRange)
	}
	if n <= 0 {
		out := make([]T, len(l.Items)+1)
		out[0] = l.Items[0]
		copy(out[1:], l.Items)
		return List[T]{Items: out}
	}
	k := int(min(n, Int(len(l.Items))))
	if k > 1 {
		first := l.Items[0]
		copy(l.Items[:k-1], l.Items[1:k])
		l.Items[k-1] = first
	}
	return l
}

// ReverseOwned reverses a list nothing else holds.
func (l List[T]) ReverseOwned() List[T] {
	slices.Reverse(l.Items)
	return l
}

// SortByOwned sorts a list nothing else holds, keeping the order of equal items.
func (l List[T]) SortByOwned(order Ord[T]) List[T] {
	if order.natural == nil || !sortPlain(l.Items) {
		slices.SortStableFunc(l.Items, order.cmp)
	}
	return l
}

// TakeOwned keeps the first n of a list nothing else holds, leaving the room for what is
// appended next: a stack that is cut back and grown is not copied each time.
func (l List[T]) TakeOwned(n Int) List[T] {
	k := int(max(0, min(n, l.Len())))
	clear(l.Items[k:]) // let go of what they held
	return l.resized(l.Items[:k])
}

// DropLastOwned shortens in place, as a stack pop.
func (l List[T]) DropLastOwned() List[T] {
	n := len(l.Items)
	if n == 0 {
		return l
	}
	var zero T
	l.Items[n-1] = zero // let go of what it held
	return l.resized(l.Items[:n-1])
}

// InsertAtOwned inserts in place when there is room.
func (l List[T]) InsertAtOwned(i Int, x T) List[T] {
	i = max(0, min(i, l.Len()))
	moved := len(l.Items) == cap(l.Items)
	items := slices.Insert(l.Items, int(i), x)
	if moved { // the old count belongs to the old storage
		return listWithRoom(items)
	}
	return l.resized(items)
}

// RemoveAtOwned removes in place.
func (l List[T]) RemoveAtOwned(i Int) List[T] {
	if !l.holds(i) {
		return l
	}
	return l.resized(slices.Delete(l.Items, int(i), int(i)+1))
}
