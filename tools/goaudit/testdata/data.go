// For each data-oriented check: a pattern it must flag, and the better or unrelated code
// beside it that it must stay silent on.
package main

import (
	"database/sql"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func use(...any) {}

var mu sync.Mutex

type particle struct {
	x, y, vx, vy, mass, charge, age, spin float64
}

// the field is only reached through two calls: the summaries must carry it back
func speed(p particle) float64     { return p.vx + 1 }
func faster(p particle) float64    { return speed(p) * 2 }
func describe(p particle) particle { return p }

// want: sparse-fields-in-loop
func d1(ps []particle) (t float64) {
	for _, p := range ps {
		t += faster(p)
	}
	return t
}

// silent: sparse-fields-in-loop
func d2(ps []particle) (t float64) {
	for i := range ps {
		t += describe(ps[i]).x
	}
	return t
}

// want: hot-and-cold-together
type order struct {
	total   int
	history [16]int
}

func d3(os []order) (t int) {
	for i := range os {
		t += os[i].total
	}
	return t
}

// silent: hot-and-cold-together
type small struct{ a, b int }

func d4(s []small) (t int) {
	for i := range s {
		t += s[i].a + s[i].b
	}
	return t
}

type point struct{ x, y int }

// want: slice-of-small-pointers
func d5() (t int) {
	ps := []*point{&point{1, 2}}
	for _, p := range ps {
		t += p.x
	}
	return t
}

// silent: slice-of-small-pointers
func d6(ps []point) (t int) {
	for _, p := range ps {
		t += p.x
	}
	return t
}

// want: allocation-per-element
func d7(n int) (out []*point) {
	for i := range n {
		out = append(out, &point{i, i})
	}
	return out
}

// silent: allocation-per-element
func d8(n int) (out []point) {
	for i := range n {
		out = append(out, point{i, i})
	}
	return out
}

type node struct {
	next *node
	v    int
}

// want: pointer-chasing
func d9(head *node) (t int) {
	for n := head; n != nil; n = n.next {
		t += n.v
	}
	return t
}

// silent: pointer-chasing
func d10(values []int) (t int) {
	for i := 0; i < len(values); i = i + 1 {
		t += values[i]
	}
	return t
}

// want: column-order-walk
func d11(m [][]int, flat []int, w, h int) (t int) {
	for x := range w {
		for y := range h {
			t += m[y][x]
			t += flat[y*w+x]
		}
	}
	return t
}

// silent: column-order-walk
func d12(m [][]int, flat []int, w, h int) (t int) {
	for y := range h {
		for x := range w {
			t += m[y][x]
			t += flat[y*w+x]
		}
	}
	return t
}

// want: indirect-indexing
func d13(data, by []int) (t int) {
	for i := range by {
		t += data[by[i]]
	}
	return t
}

// silent: indirect-indexing
func d14(data []int) (t int) {
	for i := range data {
		t += data[i]
	}
	return t
}

// want: number-set-as-map large-flag-slice
func d15() {
	use(make(map[int]bool), make([]bool, 100000))
}

// silent: number-set-as-map large-flag-slice
func d16() {
	use(make(map[string]bool), make(map[int]string), make([]bool, 64))
}

func kindA(k int) int {
	switch k {
	case 0:
		return 4
	case 1:
		return 8
	case 2:
		return 15
	case 3:
		return 16
	}
	return 0
}

func kindB(k int) int {
	switch k {
	case 0:
		return k * 2
	case 1:
		return 8
	case 2:
		return 15
	case 3:
		return 16
	}
	return 0
}

// want: switch-is-a-table
func kindC(k int) int {
	switch k {
	case 0:
		return 4
	case 1:
		return 8
	case 2:
		return 15
	case 3:
		return 16
	}
	return 0
}

// silent: switch-is-a-table
func kindD(k int) int {
	switch k {
	case 0:
		return k * 2
	case 1:
		return 8
	case 2:
		return 15
	case 3:
		return 16
	}
	return 0
}

func d17() {
	for i := range 10 {
		use(kindA(i), kindB(i), kindC(i), kindD(i))
	}
}

// want: small-constant-map
func d18(names []string) (t int) {
	for _, n := range names {
		t += map[string]int{"a": 1, "b": 2}[n]
	}
	return t
}

var sizes = map[string]int{"a": 1, "b": 2}

// silent: small-constant-map
func d19(names []string) (t int) {
	for _, n := range names {
		t += sizes[n]
	}
	return t
}

// want: branch-on-data
func d20(values []int) (t int) {
	for _, v := range values {
		if v > 128 {
			t += v
		}
	}
	return t
}

// silent: branch-on-data
func d21(values []int, on bool) (t int) {
	for _, v := range values {
		if on {
			t += v
		}
	}
	return t
}

// want: contended-in-goroutines false-sharing
func d22(parts [][]int, totals []int) {
	var all atomic.Int64
	var wg sync.WaitGroup
	for w, part := range parts {
		wg.Go(func() {
			for _, v := range part {
				all.Add(int64(v))
				totals[w] += v
			}
		})
	}
	wg.Wait()
}

// silent: contended-in-goroutines false-sharing
func d23(parts [][]int, totals []int) {
	var all atomic.Int64
	var wg sync.WaitGroup
	for w, part := range parts {
		wg.Go(func() {
			sum := 0
			for i, v := range part {
				sum += v
				part[i] = 0
			}
			totals[w] = sum
			all.Add(int64(sum))
		})
	}
	wg.Wait()
}

// want: atomics-side-by-side
type counters struct {
	read    atomic.Int64
	written atomic.Int64
}

// silent: atomics-side-by-side
type padded struct {
	read    atomic.Int64
	_       [56]byte
	written atomic.Int64
}

// want: system-call-per-item clock-in-loop
func d24(f *os.File, items []string) {
	for _, s := range items {
		f.WriteString(s)
		use(time.Now())
	}
}

// silent: system-call-per-item clock-in-loop
func d25(f *os.File, items []byte) {
	start := time.Now()
	f.Write(items)
	for range items {
		fmt.Fprintln(os.Stderr, "x")
	}
	use(time.Since(start))
}

// want: query-per-item
func d26(db *sql.DB, ids []int) {
	for _, id := range ids {
		use(db.Exec("delete from t where id = ?", id))
	}
}

// silent: query-per-item
func d27(db *sql.DB, ids []int) {
	use(db.Exec("delete from t"))
}

type shaped interface{ area() int }

// want: dynamic-call-in-loop
func d28(all []shaped) (t int) {
	for _, s := range all {
		t += s.area()
	}
	return t
}

// silent: dynamic-call-in-loop
func d29(all []point) (t int) {
	for _, s := range all {
		t += s.sum()
	}
	return t
}

func (p point) sum() int { return p.x + p.y }

// want: buffer-per-turn
func d30(cur []int, turns int) []int {
	for range turns {
		next := make([]int, len(cur))
		copy(next, cur)
		cur = next
	}
	return cur
}

// silent: buffer-per-turn
func d31(cur, next []int, turns int) []int {
	for range turns {
		copy(next, cur)
		cur, next = next, cur
	}
	return cur
}

// want: window-recomputed
func d32(a []int, k int) (out []int) {
	for i := range len(a) - k {
		sum := 0
		for j := i; j < i+k; j++ {
			sum += a[j]
		}
		out = append(out, sum)
	}
	return out
}

// silent: window-recomputed
func d33(a []int, k int) (out []int) {
	for i := range len(a) {
		for j := 0; j < i; j++ {
			out = append(out, a[j])
		}
	}
	return out
}

// want: queue-without-ring
func d34(q []int) {
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		if v > 0 {
			q = append(q, v-1)
		}
	}
}

// silent: queue-without-ring
func d35(stack []int) {
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if v > 0 {
			stack = append(stack, v-1)
		}
	}
}

type event struct{ kind string }

// want: map-key-built string-as-tag
func d36(m map[string]int, es []event, a, b string) (t int) {
	for _, e := range es {
		t += m[a+"/"+b]
		if e.kind == "click" {
			t++
		}
	}
	return t
}

// silent: map-key-built string-as-tag
func d37(m map[[2]string]int, es []event, a, b string) (t int) {
	for _, e := range es {
		t += m[[2]string{a, b}]
		if e.kind == "" {
			t++
		}
	}
	return t
}

func hot(n int) string {
	mu.Lock()
	defer mu.Unlock()
	buf := make([]byte, n)
	return fmt.Sprintf("%d", len(buf))
}

func cold(n int) string {
	mu.Lock()
	defer mu.Unlock()
	buf := make([]byte, n)
	return fmt.Sprintf("%d", len(buf))
}

// want: allocation-in-hot-function slow-call-in-hot-function
func hotToo(n int) string {
	mu.Lock()
	defer mu.Unlock()
	buf := make([]byte, n)
	return fmt.Sprintf("%d", len(buf))
}

// silent: allocation-in-hot-function slow-call-in-hot-function
func coldToo(n int) string {
	mu.Lock()
	defer mu.Unlock()
	buf := make([]byte, n)
	return fmt.Sprintf("%d", len(buf))
}

func d38() {
	for i := range 10 {
		use(hot(i), hotToo(i))
	}
	use(cold(1), coldToo(1))
}

// a length asked of a string or an array is not a walk over structs
func d39(s string, a [4]point) (t int) {
	for i := 0; i < len(s); i++ {
		t += int(s[i])
	}
	for i := 0; i < len(a); i++ {
		t += a[i].x
	}
	return t
}

// what is kept must be made, and what is only said on failure costs nothing
type held struct{ b []byte }

// silent: allocation-in-hot-function slow-call-in-hot-function
func keeps(n int, h *held) ([]byte, error) {
	d := make([]byte, n)
	h.b = d[1:]
	if n < 0 {
		return nil, fmt.Errorf("bad %d", n)
	}
	return make([]byte, n), nil
}

func d40(h *held) {
	for i := range 10 {
		use(keeps(i, h))
	}
}

type tree map[int]tree

// silent: buffer-per-turn
func d41(t tree, keys []int) {
	for _, k := range keys {
		child := make(tree)
		t[k] = child
		t = child
	}
}

type term struct{ v int }

func (t *term) zero() bool { return t.v == 0 }

// silent: slice-of-small-pointers branch-on-data
func d42() (n int) {
	terms := []*term{&term{1}, nil}
	for _, t := range terms {
		if t != nil {
			n += t.v
		}
	}
	for _, t := range terms {
		if t.zero() {
			n++
		}
	}
	return n
}

// silent: indirect-indexing
func d43(text []byte) (table [256]int) {
	for i := range text {
		table[text[i]]++
	}
	return table
}

func fill(dst []byte) []byte { return append(dst, 1) }

// silent: allocation-in-hot-function
func made(h *held) { h.b = fill(make([]byte, 0, 8)) }

func d44(h *held) {
	for range 10 {
		made(h)
	}
}

type worker interface{ work(int) }

type maker struct{}

// want: allocation-in-hot-function
func (maker) work(n int) { use(len(make([]byte, n))) }

func scratch(n int) { use(len(make([]byte, n))) }

// reached only through an interface and through a function value: both are hot
// want: allocation-in-hot-function
func viaValue(n int) { use(len(make([]byte, n))) }

func d45(w worker) {
	f := viaValue
	for i := range 10 {
		w.work(i)
		f(i)
	}
}

// silent: allocation-in-hot-function
func calledOnce(n int) { use(len(make([]byte, n))) }

func d46() {
	g := calledOnce
	g(1)
}

func main() {}
