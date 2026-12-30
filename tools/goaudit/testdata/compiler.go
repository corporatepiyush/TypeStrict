// Both ways, for the checks that ask the compiler.
package main

type node struct{ n int }

var keep []*node

// want: heap-allocation-in-loop bounds-check-in-loop
func grow(n int, a []int) {
	for i := 0; i < n; i++ {
		keep = append(keep, &node{i})
		a[i+1]++
	}
}

// silent: heap-allocation-in-loop bounds-check-in-loop
func local(n int, a []int) (t int) {
	for i := range a {
		v := &node{a[i]} // stays on the stack
		t += v.n
	}
	return t
}

func main() {
	grow(1, []int{1, 2})
	println(local(1, []int{1}))
}
