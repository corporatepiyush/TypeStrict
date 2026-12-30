// Lowerings for spawn, typed channels, select and exceptions across spawn.
package main

import (
	"fmt"
	"iter"
	"reflect"
)

// spawn: recover inside the child and hand the exception to whoever joins.
type result[A any] struct {
	val A
	exn any
}

func spawn[A any](f func() A) func() A {
	ch := make(chan result[A], 1)
	go func() {
		var r result[A]
		defer func() {
			r.exn = recover()
			ch <- r
		}()
		r.val = f()
	}()
	return func() A {
		r := <-ch
		ch <- r
		if r.exn != nil {
			panic(r.exn)
		}
		return r.val
	}
}

func joinCaught(j func() int) (s string) {
	defer func() {
		if p := recover(); p != nil {
			s = fmt.Sprint("caught ", p)
		}
	}()
	return fmt.Sprint(j())
}

// select over a fixed set of channels: plain Go select.
func fixed(a, b <-chan int) int {
	select {
	case x := <-a:
		return x
	case y := <-b:
		return y
	}
}

// select over a list built at run time: reflect.Select.
func dynamic(chs []chan int) (int, int) {
	cases := make([]reflect.SelectCase, len(chs))
	for i, c := range chs {
		cases[i] = reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)}
	}
	i, v, _ := reflect.Select(cases)
	return i, int(v.Int())
}

// effect handler on iter.Pull whose computation also spawns a goroutine.
func handled() int {
	var out int
	next, stop := iter.Pull(func(yield func(*int) bool) {
		j := spawn(func() int { return 1 })
		var a int
		yield(&a)
		out = a + j()
	})
	defer stop()
	for p, ok := next(); ok; p, ok = next() {
		*p = 41
	}
	return out
}

func main() {
	fmt.Println(joinCaught(spawn(func() int { panic("Boom") })))
	a, b := make(chan int, 1), make(chan int, 1)
	b <- 7
	fmt.Println(fixed(a, b))
	chs := []chan int{make(chan int, 1), make(chan int, 1), make(chan int, 1)}
	chs[2] <- 9
	fmt.Println(dynamic(chs))
	fmt.Println(handled())
}
