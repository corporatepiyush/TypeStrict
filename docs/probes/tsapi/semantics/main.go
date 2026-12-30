// The same lines translated the obvious way. Differences are what a transpiler must not get wrong.
package main

import (
	"fmt"
	"slices"
	"strings"
)

type obj struct{ n int }

func main() {
	a, b := 7, 2
	fmt.Println("7/2              ", a/b)
	big := int64(1) << 53
	fmt.Println("2**53 + 1        ", big+1)
	m := int32(2147483647)
	fmt.Println("max int32 + 1    ", m+1)
	fmt.Println("length of emoji  ", len("😀"))
	s := []int{10, 9, 1}
	slices.Sort(s)
	fmt.Println("sort [10,9,1]    ", strings.ReplaceAll(fmt.Sprint(s), " ", ","))
	keys := []string{}
	for k := range map[string]int{"b": 1, "a": 2, "2": 3, "1": 4} {
		keys = append(keys, k)
	}
	fmt.Println("key order        ", "random each run:", len(keys), "keys")
	x := obj{1}
	y := x
	y.n = 2
	fmt.Println("object assigned  ", x.n)
	done := make(chan bool)
	go func() { fmt.Println("async             unordered"); done <- true }()
	fmt.Println("async             unordered")
	<-done
}
