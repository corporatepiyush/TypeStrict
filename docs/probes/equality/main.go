// Go == on pointer constructors is identity, not ML structural equality.
package main

import "fmt"

type List interface{ isList() }
type Cons struct {
	H int
	T List
}

func (*Cons) isList() {}

func main() {
	var a, b List = &Cons{1, nil}, &Cons{1, nil}
	fmt.Println(a == b) // false: the compiler must generate structural equality
}
