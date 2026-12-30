// One example for each check: the check named above a declaration must fire inside it.
package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"lang/rt"
)

var global int
var mu sync.Mutex

type big struct{ a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p, q int }
type wide struct{ a, b, c, d, e, f, g, h, i, j int }

// want: padded-struct
type padded struct {
	a bool
	b int64
	c bool
}

type deep struct{ x struct{ y struct{ z int } } }

var sink []any

//go:noinline
func use(v ...any)      { sink = v }
func take(s []int)      {}
func ident(x int) int   { return x }
func two() (int, error) { return 1, nil }
func one() error        { return nil }

// want: defer-in-loop
func c1(n int) {
	for range n {
		defer use()
	}
}

// want: goroutine-per-turn goroutine-unwaited goroutine-without-recover
func c2(n int) {
	for range n {
		go func() { use() }()
	}
}

// want: append-unreserved
func c3(n int) []int {
	var out []int
	for i := range n {
		out = append(out, i)
	}
	return out
}

// want: string-grow
func c4(words []string) (s string) {
	for _, w := range words {
		s += w
	}
	return s
}

// want: map-unsized
func c5(words []string) map[string]int {
	m := map[string]int{}
	for i, w := range words {
		m[w] = i
	}
	return m
}

// want: make-in-loop pointer-literal-in-loop slice-literal-in-loop closure-in-loop
func c6(n int) {
	for i := range n {
		use(make([]int, 4), &wide{}, []int{i}, func() int { return i })
	}
}

// want: regexp-in-loop timer-in-loop fmt-in-loop error-in-loop reflect-in-loop
func c7(n int) {
	for i := range n {
		use(regexp.MustCompile("a"), time.After(1), fmt.Sprintf("%d", i), errors.New("x"), reflect.TypeOf(i))
	}
}

// want: sort-in-loop linear-search-in-loop lock-in-loop channel-in-loop
func c8(s []int, ch chan int) {
	for i := range 10 {
		slices.Sort(s)
		use(slices.Contains(s, i))
		mu.Lock()
		ch <- i
		mu.Unlock()
	}
}

// want: list-set-copies dict-set-copies list-concat-grows bytes-concat-grows
func c9(l rt.List[rt.Int], d rt.Dict[rt.Int, rt.Int], b rt.Bytes) {
	for i := range rt.Int(10) {
		l = l.Set(i, i)
		d = d.Set(i, i)
		l = l.Concat(l)
		b = b.Concat(b)
	}
	use(l, d, b)
}

// want: conversion-invariant call-invariant map-lookup-invariant branch-invariant divide-invariant
func c10(name string, m map[string]int, d int, flag bool) {
	for i := range 10 {
		use([]byte(name), strings.ToUpper(name), m[name], i/d)
		if flag {
			use()
		}
	}
}

// want: multiply-induction
func c11(s []int, stride int) {
	for i := 0; i < len(s)-1; i++ {
		use(i*stride, s[i+1])
	}
}

// want: bounds-second-slice index-repeated
func c12(a, b []int) {
	for i := range a {
		use(b[i], a[i]+a[i])
	}
}

// want: field-repeated
func c13(d deep) {
	for range 10 {
		use(d.x.y.z, d.x.y.z, d.x.y.z)
	}
}

// want: range-copies-struct box-in-loop
func c14(s []wide) {
	for _, w := range s {
		use(w)
	}
}

// want: copy-by-hand fill-by-hand append-by-hand
func c15(a, b []int) []int {
	for i, x := range a {
		b[i] = x
	}
	for i := range a {
		a[i] = 0
	}
	var out []int
	for _, x := range a {
		out = append(out, x)
	}
	return out
}

// want: loops-to-fuse
func c16(a []int) {
	for i := range a {
		use(i)
	}
	for _, x := range a {
		use(x)
	}
	for _, x := range a {
		use(x)
	}
}

// want: build-then-consume
func c17(n int) {
	var tmp []int
	for i := range n {
		tmp = append(tmp, i)
	}
	for _, x := range tmp {
		use(x)
	}
}

// want: nested-search
func c18(a, b []int) {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				break
			}
		}
	}
}

// want: loop-never-ends
func c19() {
	for {
		use()
	}
}

// want: length-then-append
func c20() []int {
	s := make([]int, 3)
	s = append(s, 1)
	return s
}

func c21(n int) rt.List[rt.Int] {
	t := make([]rt.Int, n)
	return rt.SortedNumbers(rt.ListOf(t...))
}

// want: clone-of-fresh clone-never-changed
func c22(s []int) {
	use(slices.Clone(append([]int{}, 1)))
	c := slices.Clone(s)
	for _, x := range c {
		use(x)
	}
}

// want: enumerate-not-fused range-materialized pipeline-not-fused
func c23(l rt.List[rt.Int]) {
	e := rt.Enumerate(l, func(i, x rt.Int) rt.Int { return i + x })
	for _, x := range e.Items {
		use(x)
	}
	r := rt.Range(0, 3)
	for _, x := range r.Items {
		use(x)
	}
	m := l.Map[rt.Int](func(x rt.Int) rt.Int { return x })
	for _, x := range m.Items {
		use(x)
	}
}

// want: pipeline-chained single-use-temporary
func c24(l rt.List[rt.Int], n int) {
	use(l.Map[rt.Int](func(x rt.Int) rt.Int { return x }).Filter(func(x rt.Int) bool { return true }))
	t := make([]rt.Int, n)
	use(rt.SumInts(rt.ListOf(t...)))
}

// want: sprintf-simple sprint-single writestring-sprintf bytes-of-sprintf builder-without-grow
func c25(n int) {
	var b strings.Builder
	for range n {
		b.WriteString(fmt.Sprintf("%d,", n))
	}
	use(fmt.Sprint(n), []byte(fmt.Sprintf("%x", n)), b.String())
}

// want: number-to-string-joined explicit-boxing
func c26(a, b int) string {
	use(any(a))
	return strconv.Itoa(a) + " " + strconv.Itoa(b)
}

// want: variadic-in-loop
func c27(n int) {
	for i := range rt.Int(n) {
		use(rt.ListOf(i, i))
	}
}

// want: address-returned
func c28() *wide { return &wide{} }

// want: large-struct-parameter large-array-parameter large-struct-result
func c29(b big, a [20]int) big { return b }

// want: large-value-receiver
func (b big) c30() {}

// want: immediate-closure
func c31() (n int) {
	func() { n++ }()
	return
}

// want: wrapper-closure
func c32() {
	use(func(x int) int { return ident(x) })
}

// want: queue-reslice
func c33(q []int) {
	for len(q) > 0 {
		q = q[1:]
	}
}

// want: blank-of-used discarded-pure-call copy-alias self-assignment
func c34(s string, x int) {
	y := x
	_ = y
	strings.ToUpper(s)
	s = s
	use(y, s)
}

// want: written-never-read parameter-unused
func c35(unused int) {
	a := 1
	a = 2
	use(a)
	b := 3
	_ = b
}

// want: function-unused
func c36() {}

func c37callee() int { return 1 }

// want: result-ignored
func c37result() int { return 1 }

func c37() { c37result() }

// want: branches-identical condition-constant condition-repeated compare-with-bool
func c38(a bool, x int) {
	if a == true {
		use(1)
	} else {
		use(1)
	}
	if 1 > 2 {
		use()
	}
	if x > 1 {
		use(2)
	} else if x > 1 {
		use(3)
	}
}

// want: if-returns-bool
func c39(x int) bool {
	if x > 1 {
		return true
	}
	return false
}

// want: else-after-return
func c39b(x int) int {
	if x > 1 {
		return 1
	} else {
		return 2
	}
}

// want: double-negation negated-comparison
func c40(a bool, x int) {
	use(!!a, !(x < 1))
	return
	use()
}

// want: conversion-to-same length-never-negative arithmetic-identity
func c41(x int, s []int) {
	use(int(x), len(s) >= 0, x+0)
}

// want: call-repeated
func c42(s string) {
	use(strings.ToUpper(s))
	use(strings.ToUpper(s))
}

// want: map-looked-up-twice map-double-hash
func c43(m map[string]int, k string) {
	if _, ok := m[k]; ok {
		use(m[k])
	}
	m[k] = m[k] + 1
}

// want: type-switch-small type-switch-in-loop string-switch-in-loop
func c44(v []any, s string) {
	for _, x := range v {
		switch x.(type) {
		case int:
		}
		switch s {
		case "a":
		}
	}
}

// want: if-chain-of-constants
func c45(x int) {
	if x == 1 {
		use(1)
	} else if x == 2 {
		use(2)
	} else if x == 3 {
		use(3)
	}
}

func c46callee(a int, k int) int { return a + k }

// want: argument-always-same
func c46same(a int, k int) int { return a + k }

func c46() {
	use(c46same(1, 7), c46same(2, 7))
}

// want: parameter-only-passed-on tail-call-not-looped
func c47(n, k int) int {
	if n == 0 {
		return 0
	}
	return c47(n-1, k)
}

// want: recursion-not-tail
func c48(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + c48(n-1)
}

// want: mutual-recursion
func c49(n int) bool {
	if n == 0 {
		return true
	}
	return c50(n - 1)
}

func c50(n int) bool { return n != 0 && c49(n-1) }

// want: copying-recursion
func c51(l rt.List[rt.Int], i rt.Int) rt.List[rt.Int] {
	if i == 0 {
		return l
	}
	return c51(l.Set(i, i), i-1)
}

// want: hot-function-too-big
func c52big(a, b, c, d int) int {
	x := a*b + c*d + a*c + b*d + a*d + b*c + a*a + b*b + c*c + d*d
	y := x*a + x*b + x*c + x*d + x*x + a*b*c*d + a + b + c + d + x
	z := y*a + y*b + y*c + y*d + y*y + x*y + a + b + c + d + x + y
	return x + y + z
}

func c52() {
	for i := range 10 {
		use(c52big(i, i, i, i))
	}
}

// want: tiny-function-with-check power-small-integer signed-power-of-two
func c53(x int, f float64) {
	use(math.Pow(f, 2), x%8)
	panic(fmt.Sprintf("bad %d", x))
}

// want: case-bodies-identical deep-nesting
func c54(x int) {
	switch x {
	case 1:
		use(1)
	case 2:
		use(1)
	}
	if x > 0 {
		if x > 1 {
			if x > 2 {
				if x > 3 {
					if x > 4 {
						use()
					}
				}
			}
		}
	}
}

// want: integer-truncated sign-lost sign-gained assertion-unchecked
func c55(i int64, u uint64, v any) {
	use(int32(i), uint64(i), int64(u), v.(int))
}

// want: index-unchecked-constant string-indexed-by-byte string-sliced
func c56(s []int, t string) {
	use(s[3], t[0], t[1:2])
}

// want: map-order-escapes float-equality divide-then-multiply shift-unbounded integer-overflow
func c57(m map[string]int, a, b float64, x, n int, p rt.Int) (out []string) {
	for k := range m {
		out = append(out, k)
	}
	use(a == b, x/3*3, x<<n, p+p)
	return out
}

type cents int64

func (c cents) AddWrapping(d cents) cents { return c + d }

type plain int64

// want: integer-overflow
func c57b(a, b cents) { use(a * b) }

// silent: integer-overflow
func c57c(a, b plain, n int) { use(a*b, n*n) }

// want: slice-of-parameter-written append-to-part part-of-parameter-returned
func c58(s []int) []int {
	s[0] = 1
	use(append(s[:1], 2))
	return s[1:]
}

// want: append-to-parameter-lost
func c59(s []int) {
	s = append(s, 1)
	var m map[string]int
	m["a"] = len(s)
}

// want: error-ignored error-dropped
func c60() {
	v, _ := two()
	use(v)
	one()
}

// want: goroutine-writes-outer waitgroup-add-inside
func c61() {
	var wg sync.WaitGroup
	total := 0
	go func() {
		wg.Add(1)
		total++
		wg.Done()
	}()
	wg.Wait()
	use(total)
}

// want: channel-closed-in-loop receive-without-escape send-without-escape
func c62(ch chan int) {
	mu.Lock()
	for range 2 {
		close(ch)
	}
	use(<-ch)
	ch <- 1
}

// want: sleep-to-wait exit-skips-defers recover-discarded global-written
func c63() {
	defer func() { recover() }()
	time.Sleep(1)
	global = 2
	os.Exit(1)
}

func main() {}

type shaped struct {
	kind, name string
	bounds     []int
	checked    bool
}

// want: partial-copy
func renamedShape(s *shaped) *shaped {
	out := &shaped{kind: s.kind, name: s.name}
	return out
}

// silent: partial-copy
func changedShape(s *shaped) *shaped {
	out := &shaped{kind: s.kind, name: s.name}
	out.bounds = s.bounds
	out.checked = true
	return out
}

// want: first-of-map
func anyAbove(m map[string]int, n int) string {
	for k, v := range m {
		if v > n {
			return k
		}
	}
	return ""
}

// silent: first-of-map
func valueOf(m map[string]int, name string) int {
	for k, v := range m {
		if k == name {
			return v
		}
	}
	return 0
}

// silent: first-of-map
func isAbove(m map[string]int, n int) bool {
	for _, v := range m {
		if v > n {
			return true
		}
	}
	return false
}

// silent: string-grow
func oneEach(codes []string) string {
	parts := make([]string, len(codes))
	for i, c := range codes {
		parts[i] = c
		parts[i] += "()"
	}
	for i := 0; i < len(parts); i++ {
		parts[i] += ";"
	}
	return parts[0]
}

// silent: captured-and-changed
func writesThrough(p *struct{ n int }, list []int, seen map[int]bool) {
	do := func() {
		p.n = 1
		list[0] = 2
		seen[3] = true
	}
	do()
}

// want: captured-and-changed
func writesOutside(values chan func()) int {
	total := 0
	values <- func() { total++ }
	return total
}

// want: bounds-neighbour
func neighbourUnproved(s []int, n int) {
	for i := range n {
		use(s[i+1])
	}
}

// silent: bounds-neighbour
func neighbourProved(s []int) {
	for i := 0; i < len(s)-1; i++ {
		use(s[i+1])
	}
}

// silent: captured-and-changed
func changedAtOnce() (n int) {
	func() { n++ }()
	return
}

// silent: sign-lost
func inRange(s []int, i int) bool {
	return uint64(i) < uint64(len(s))
}
