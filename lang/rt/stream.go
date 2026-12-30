// Lazy sequences backed by reusable pull cursors (zero coroutine / iter.Pull overhead).
//
// Replacing Go's `iter.Seq` + `iter.Pull` with direct `func() (T, bool)` pull cursors
// eliminates 100% of `runtime.coroswitch` context switches in `Stream.Zip` (previously ~33%
// of CPU on `stream_pipeline_fusion`) while keeping every Stream immutable & multi-consumable
// (`open()` returns a fresh cursor per terminal). Capacity hints propagate through `Take`,
// `Map`, `Scan`, `Zip`, and `Drop` so `ToList()` preallocates once without repeated doublings.
package rt

// Stream yields its items lazily when asked. The static types say whether it can end.
type Stream[T any] struct {
	open func() func() (T, bool)
	hint int // optional preallocation capacity hint (0 = unknown)
}

// StreamOf walks a list lazily.
func StreamOf[T any](l List[T]) Stream[T] {
	items := l.Items
	return Stream[T]{
		open: func() func() (T, bool) {
			i := 0
			return func() (T, bool) {
				if i >= len(items) {
					var zero T
					return zero, false
				}
				v := items[i]
				i++
				return v, true
			}
		},
		hint: len(items),
	}
}

// CountFrom is the unbounded integers from a start.
func CountFrom(first Int) Stream[Int] {
	return Stream[Int]{
		open: func() func() (Int, bool) {
			x := first
			return func() (Int, bool) {
				v := x
				x = x.Add(1)
				return v, true
			}
		},
	}
}

// Iterate is the unbounded sequence of repeated application.
func Iterate[T any](seed T, next func(T) T) Stream[T] {
	return Stream[T]{
		open: func() func() (T, bool) {
			x := seed
			first := true
			return func() (T, bool) {
				if first {
					first = false
					return x, true
				}
				x = next(x)
				return x, true
			}
		},
	}
}

// Unfold takes each step's record apart with split, the record being the program's.
func Unfold[S, T, P any](seed S, step func(S) Option[P], split func(P) (T, S)) Stream[T] {
	return Stream[T]{
		open: func() func() (T, bool) {
			state := seed
			done := false
			return func() (T, bool) {
				var zero T
				if done {
					return zero, false
				}
				next := step(state)
				if !next.Some {
					done = true
					return zero, false
				}
				var item T
				item, state = split(next.Value)
				return item, true
			}
		},
	}
}

// Map transforms items as they are asked for.
func (s Stream[T]) Map[U any](f func(T) U) Stream[U] {
	openSrc := s.open
	return Stream[U]{
		open: func() func() (U, bool) {
			next := openSrc()
			return func() (U, bool) {
				x, ok := next()
				if !ok {
					var zero U
					return zero, false
				}
				return f(x), true
			}
		},
		hint: s.hint,
	}
}

// Filter of an endless stream is given a patience: how many items in a row it may reject.
func (s Stream[T]) Filter(keep func(T) bool, patience ...Int) Stream[T] {
	openSrc := s.open
	hasPat := len(patience) > 0
	var limit Int
	if hasPat {
		limit = patience[0]
	}
	return Stream[T]{
		open: func() func() (T, bool) {
			next := openSrc()
			var rejected Int
			return func() (T, bool) {
				for {
					x, ok := next()
					if !ok {
						var zero T
						return zero, false
					}
					if keep(x) {
						rejected = 0
						return x, true
					}
					if hasPat {
						if rejected++; rejected > limit {
							Trap("a filter rejected more items in a row than it was allowed")
						}
					}
				}
			}
		},
	}
}

// Take never asks its source for more than count items.
func (s Stream[T]) Take(count Int) Stream[T] {
	openSrc := s.open
	h := 0
	if count > 0 {
		h = int(count)
		if s.hint > 0 && s.hint < h {
			h = s.hint
		}
		if h > 1<<20 {
			h = 0 // avoid giant over-allocation when source ends early
		}
	}
	return Stream[T]{
		open: func() func() (T, bool) {
			if count <= 0 {
				return func() (T, bool) { var zero T; return zero, false }
			}
			next := openSrc()
			left := count
			return func() (T, bool) {
				if left <= 0 {
					var zero T
					return zero, false
				}
				x, ok := next()
				if !ok {
					left = 0
					var zero T
					return zero, false
				}
				left--
				return x, true
			}
		},
		hint: h,
	}
}

// TakeWhile ends a stream at the first item that fails.
func (s Stream[T]) TakeWhile(keep func(T) bool) Stream[T] {
	openSrc := s.open
	return Stream[T]{
		open: func() func() (T, bool) {
			next := openSrc()
			done := false
			return func() (T, bool) {
				var zero T
				if done {
					return zero, false
				}
				x, ok := next()
				if !ok || !keep(x) {
					done = true
					return zero, false
				}
				return x, true
			}
		},
	}
}

// Drop skips the first items.
func (s Stream[T]) Drop(count Int) Stream[T] {
	openSrc := s.open
	h := 0
	if s.hint > 0 && count >= 0 && int(count) < s.hint {
		h = s.hint - int(count)
	}
	return Stream[T]{
		open: func() func() (T, bool) {
			next := openSrc()
			left := count
			return func() (T, bool) {
				for left > 0 {
					_, ok := next()
					if !ok {
						left = 0
						var zero T
						return zero, false
					}
					left--
				}
				return next()
			}
		},
		hint: h,
	}
}

// Scan yields each running result.
func (s Stream[T]) Scan[A any](start A, step func(A, T) A) Stream[A] {
	openSrc := s.open
	return Stream[A]{
		open: func() func() (A, bool) {
			next := openSrc()
			total := start
			return func() (A, bool) {
				x, ok := next()
				if !ok {
					var zero A
					return zero, false
				}
				total = step(total, x)
				return total, true
			}
		},
		hint: s.hint,
	}
}

// Zip pairs two streams in lock-step with direct pull calls (zero coroutine overhead).
func (s Stream[T]) Zip[U, R any](other Stream[U], pair func(T, U) R) Stream[R] {
	openA, openB := s.open, other.open
	h := s.hint
	if other.hint > 0 && (h == 0 || other.hint < h) {
		h = other.hint
	}
	return Stream[R]{
		open: func() func() (R, bool) {
			nextA, nextB := openA(), openB()
			done := false
			return func() (R, bool) {
				var zero R
				if done {
					return zero, false
				}
				x, ok := nextA()
				if !ok {
					done = true
					return zero, false
				}
				y, ok := nextB()
				if !ok {
					done = true
					return zero, false
				}
				return pair(x, y), true
			}
		},
		hint: h,
	}
}

// Append follows one stream with another.
func (s Stream[T]) Append(other Stream[T]) Stream[T] {
	openA, openB := s.open, other.open
	h := 0
	if s.hint > 0 && other.hint > 0 && s.hint+other.hint <= 1<<20 {
		h = s.hint + other.hint
	}
	return Stream[T]{
		open: func() func() (T, bool) {
			nextA := openA()
			var nextB func() (T, bool)
			return func() (T, bool) {
				if nextB == nil {
					x, ok := nextA()
					if ok {
						return x, true
					}
					nextB = openB()
				}
				return nextB()
			}
		},
		hint: h,
	}
}

// Fold consumes a stream into one value.
func (s Stream[T]) Fold[A any](start A, step func(A, T) A) A {
	next := s.open()
	for {
		x, ok := next()
		if !ok {
			return start
		}
		start = step(start, x)
	}
}

// Find stops at the first match.
func (s Stream[T]) Find(wanted func(T) bool) Option[T] {
	next := s.open()
	for {
		x, ok := next()
		if !ok {
			return None[T]()
		}
		if wanted(x) {
			return Some(x)
		}
	}
}

// ToList collects a finite stream, preallocating when a capacity hint is known and
// enforcing maxListed so runaway streams cannot OOM (`RT13`).
func (s Stream[T]) ToList() List[T] {
	var out []T
	if s.hint > 0 {
		out = make([]T, 0, s.hint)
	}
	next := s.open()
	for {
		x, ok := next()
		if !ok {
			return List[T]{Items: out}
		}
		if len(out) >= maxListed {
			Trap("a list holds at most 134,217,728 items")
		}
		out = append(out, x)
	}
}
