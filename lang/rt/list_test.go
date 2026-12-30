package rt

import (
	"slices"
	"sync"
	"testing"
)

// Appending shares storage, and must never show in any other version of a list.
func TestListAppendIsPersistent(t *testing.T) {
	want := func(l List[int], items ...int) {
		t.Helper()
		if !slices.Equal(l.Items, items) {
			t.Fatalf("got %v, want %v", l.Items, items)
		}
	}
	a := ListOf[int]().Append(1).Append(2)
	b := a.Append(3)
	c := a.Append(4) // a is no longer the latest: c must not overwrite b's 3
	want(a, 1, 2)
	want(b, 1, 2, 3)
	want(c, 1, 2, 4)
	want(b.Take(1).Append(9), 1, 9)
	want(b.Drop(1).Append(8), 2, 3, 8)
	want(b, 1, 2, 3)
	d := b.Concat(c)
	e := b.Concat(a)
	want(d, 1, 2, 3, 1, 2, 4)
	want(e, 1, 2, 3, 1, 2)
	want(b.Concat(b), 1, 2, 3, 1, 2, 3)
	// many tasks appending to the same version
	base := ListOf[int]().Append(0)
	var all sync.WaitGroup
	for i := range 100 {
		all.Go(func() {
			mine := base
			for range 50 {
				mine = mine.Append(i)
			}
			for _, x := range mine.Items[1:] {
				if x != i {
					t.Errorf("task %d saw %d", i, x)
					return
				}
			}
		})
	}
	all.Wait()
}

func TestRotateLeftPrefix(t *testing.T) {
	want := func(l List[int], items ...int) {
		t.Helper()
		if !slices.Equal(l.Items, items) {
			t.Fatalf("got %v, want %v", l.Items, items)
		}
	}
	base := ListOf[int](10, 20, 30, 40, 50)
	// Persistent RotateLeftPrefix must never mutate base.
	want(base.RotateLeftPrefix(3), 20, 30, 10, 40, 50)
	want(base, 10, 20, 30, 40, 50)
	want(base.RotateLeftPrefix(1), 10, 20, 30, 40, 50)
	want(base.RotateLeftPrefix(5), 20, 30, 40, 50, 10)
	want(base.RotateLeftPrefix(99), 20, 30, 40, 50, 10)
	// n <= 0 matches Take(n).Drop(1).Concat(ListOf(At(0))).Concat(Drop(n)) == [At(0), ...base].
	want(base.RotateLeftPrefix(0), 10, 10, 20, 30, 40, 50)
	want(base.RotateLeftPrefix(-3), 10, 10, 20, 30, 40, 50)

	// Owned RotateLeftPrefixOwned rotates in place for n >= 1.
	owned := base.Clone()
	want(owned.RotateLeftPrefixOwned(4), 20, 30, 40, 10, 50)
	want(owned.RotateLeftPrefixOwned(1), 20, 30, 40, 10, 50)
	want(owned.RotateLeftPrefixOwned(0), 20, 20, 30, 40, 10, 50)
	want(base, 10, 20, 30, 40, 50)

	// Empty list MUST trap (matching p.At(0)).
	for _, ownedMode := range []bool{false, true} {
		panicked := false
		func() {
			defer func() {
				if recover() != nil {
					panicked = true
				}
			}()
			if ownedMode {
				_ = ListOf[int]().RotateLeftPrefixOwned(2)
			} else {
				_ = ListOf[int]().RotateLeftPrefix(2)
			}
		}()
		if !panicked {
			t.Fatalf("empty RotateLeftPrefix (owned=%v) must trap", ownedMode)
		}
	}
}
