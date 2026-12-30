package main

import (
	"fmt"
	"iter"
	"math/big"
)

// structural record: anonymous struct, labels sorted, exported
func mkRec() struct{ Age int; Name string } { return struct{ Age int; Name string }{36, "ada"} }

// trait with higher-order use: dictionary passing
type Monoid[A any] struct {
	Empty  A
	Append func(A, A) A
}

func Concat[A any](m Monoid[A], xs []A) A {
	acc := m.Empty
	for _, x := range xs {
		acc = m.Append(acc, x)
	}
	return acc
}

// self tail call -> loop
func sum(n, acc int) int {
	for {
		if n == 0 {
			return acc
		}
		n, acc = n-1, acc+n
	}
}

// mutual tail recursion -> trampoline
type step func() (step, bool)

func even(n int) step {
	return func() (step, bool) {
		if n == 0 {
			return nil, true
		}
		return odd(n - 1), false
	}
}
func odd(n int) step {
	return func() (step, bool) {
		if n == 0 {
			return nil, false
		}
		return even(n - 1), false
	}
}
func run(s step) (r bool) {
	for s != nil {
		s, r = s()
	}
	return
}

// one-shot effect handler on coroutines (iter.Pull)
type Ask struct{ Reply *int }

func comp(perform func(Ask)) int {
	var a, b int
	perform(Ask{&a})
	perform(Ask{&b})
	return a + b
}

func handleAsk(c func(func(Ask)) int) int {
	var result int
	next, stop := iter.Pull(func(yield func(Ask) bool) {
		result = c(func(e Ask) { yield(e) })
	})
	defer stop()
	for e, ok := next(); ok; e, ok = next() {
		*e.Reply = 21
	}
	return result
}

// GADT: indices erased, casts inserted
type Expr interface{ isExpr() }
type Int struct{ V int }
type Eq struct{ L, R Expr }

func (Int) isExpr() {}
func (Eq) isExpr()  {}
func eval(e Expr) any {
	switch e := e.(type) {
	case Int:
		return e.V
	case Eq:
		return eval(e.L).(int) == eval(e.R).(int)
	}
	panic("unreachable")
}

func main() {
	r := mkRec()
	fmt.Println(r)
	fmt.Println(Concat(Monoid[string]{"", func(a, b string) string { return a + b }}, []string{"a", "b"}))
	fmt.Println(sum(100_000_000, 0))
	fmt.Println(run(even(10_000_001)))
	fmt.Println(handleAsk(comp))
	fmt.Println(eval(Eq{Int{1}, Int{1}}))
	fmt.Println(new(big.Int).Exp(big.NewInt(2), big.NewInt(100), nil))
}
