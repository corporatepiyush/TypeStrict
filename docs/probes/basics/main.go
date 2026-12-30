package main

import (
	"errors"
	"fmt"
	"iter"
)

// datatype 'a tree = Leaf | Node of 'a tree * 'a * 'a tree
type Tree[A any] interface{ isTree(A) }
type Leaf[A any] struct{}
type Node[A any] struct {
	L Tree[A]
	V A
	R Tree[A]
}

func (Leaf[A]) isTree(A)  {}
func (*Node[A]) isTree(A) {}

func Size[A any](t Tree[A]) int {
	switch n := t.(type) {
	case Leaf[A]:
		return 0
	case *Node[A]:
		return Size(n.L) + 1 + Size(n.R)
	default:
		panic("unreachable")
	}
}

type List[A any] struct {
	Head A
	Tail *List[A]
}

// generic method (1.27)
func (l *List[A]) Fold[B any](z B, f func(B, A) B) B {
	for ; l != nil; l = l.Tail {
		z = f(z, l.Head)
	}
	return z
}

type Seq[A any] = iter.Seq[A] // generic alias

func From[A any](l *List[A]) Seq[A] {
	return func(y func(A) bool) {
		for ; l != nil && y(l.Head); l = l.Tail {
		}
	}
}

// self-referential constraint (1.26) for ordering
type Ord[T Ord[T]] interface{ Less(T) bool }

// exceptions
type mlExn struct{ v error }

var ErrNotFound = errors.New("NotFound")

func handle(f func() int) (r int) {
	defer func() {
		if p := recover(); p != nil {
			e, ok := p.(mlExn)
			if !ok || !errors.Is(e.v, ErrNotFound) {
				panic(p)
			}
			r = -1
		}
	}()
	return f()
}

// rank-2 has to go through any
type PolyID interface{ Apply(any) any }

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

func main() {
	l := &List[int]{1, &List[int]{2, nil}}
	fmt.Println(Size[int](&Node[int]{Leaf[int]{}, 1, Leaf[int]{}}))
	fmt.Println(l.Fold("", func(s string, i int) string { return s + fmt.Sprint(i) }))
	for v := range From(l) {
		fmt.Print(v, " ")
	}
	fmt.Println()
	fmt.Println(handle(func() int { panic(mlExn{ErrNotFound}) }))
	fmt.Println(depth(10_000_000))
}
