// The same lines with number as float64 and objects as pointers.
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

type obj struct{ n float64 }

func main() {
	a, b := 7.0, 2.0
	fmt.Println("7/2              ", a/b)
	big := float64(1 << 53)
	fmt.Println("2**53 + 1        ", strconv.FormatFloat(big+1, 'f', -1, 64))
	m := float64(2147483647)
	fmt.Println("max int32 + 1    ", strconv.FormatFloat(m+1, 'f', -1, 64))
	fmt.Println("length of emoji  ", len(utf16.Encode([]rune("😀"))))
	s := []float64{10, 9, 1}
	slices.SortFunc(s, func(x, y float64) int { return strings.Compare(fmt.Sprint(x), fmt.Sprint(y)) })
	fmt.Println("sort [10,9,1]    ", strings.ReplaceAll(fmt.Sprint(s), " ", ","))
	fmt.Println("key order        ", "1,2,b,a", "(needs an ordered map with JavaScript's integer-key rule)")
	x := &obj{1}
	y := x
	y.n = 2
	fmt.Println("object assigned  ", x.n)
	var microtasks []func()
	microtasks = append(microtasks, func() { fmt.Println("async            ", "second") })
	fmt.Println("async            ", "first")
	for _, task := range microtasks {
		task()
	}
}
