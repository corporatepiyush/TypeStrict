// Every case below compiles and passes go vet, then fails or misbehaves at run time.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"

	"probe/safety/go/positive"
)

type Shape interface{ shape() }
type Circle struct{}
type Square struct{}

func (Circle) shape() {}
func (Square) shape() {}

type User struct{ Name string }

func try(name string, f func()) {
	defer func() {
		if p := recover(); p != nil {
			fmt.Printf("%-18s run-time panic: %v\n", name, p)
		}
	}()
	f()
}

func main() {
	try("nil pointer", func() { var u *User; fmt.Println(u.Name) })
	try("index", func() { xs := []int{1}; i := len(xs); fmt.Println(xs[i]) })
	try("type assertion", func() { var x any = "a"; fmt.Println(x.(int)) })
	try("nil map write", func() { var m map[string]int; m["a"] = 1 })
	try("divide by zero", func() { z := len(os.Args) - 1; fmt.Println(1 / z) })
	try("closed channel", func() { c := make(chan int); close(c); c <- 1 })

	file, _ := os.Open(os.Args[0])
	file.Close()
	_, err := file.Read(make([]byte, 1))
	fmt.Println("use after close    run-time error:", err != nil)

	var s Shape = Square{}
	switch s.(type) {
	case Circle:
		fmt.Println("circle")
	}
	fmt.Println("missing case       silently did nothing")

	n, _ := strconv.Atoi("oops")
	fmt.Println("ignored error      got", n)

	var x int32 = 1<<31 - 1
	x++
	fmt.Println("overflow           wrapped to", x)

	var p positive.Int // no call to New
	fmt.Println("broken invariant   positive =", p.Value())

	count, wg := 0, sync.WaitGroup{}
	for range 1000 {
		wg.Go(func() { count++ })
	}
	wg.Wait()
	fmt.Println("data race          1000 increments gave", count)
}
