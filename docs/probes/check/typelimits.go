// Finds where the TypeScript checker gives up.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// checker is a tsc and the folder its probe file is written to.
type checker struct{ tsc, dir string }

// check type-checks one source and gives the first error code, or "" when accepted.
func (c checker) check(source string, flags ...string) (code, log string) {
	path := filepath.Join(c.dir, "a.ts")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		return err.Error(), ""
	}
	args := append([]string{"--ignoreConfig", "--noEmit", "--strict", "--target", "es2024", "--module", "nodenext"}, flags...)
	log, ok := run(c.dir, c.tsc, append(args, path)...)
	if ok {
		return "", log
	}
	if m := regexp.MustCompile(`error (TS\d+)`).FindStringSubmatch(log); m != nil {
		return m[1], log
	}
	return "error", log
}

// largest finds the largest n in [low, high] that type-checks, assuming success then failure.
func (c checker) largest(source func(int) string, low, high int) (string, string) {
	if code, _ := c.check(source(high)); code == "" {
		return ">= " + strconv.Itoa(high), ""
	}
	for low+1 < high {
		mid := (low + high) / 2
		if code, _ := c.check(source(mid)); code == "" {
			low = mid
		} else {
			high = mid
		}
	}
	code, _ := c.check(source(high))
	return strconv.Itoa(low), code
}

// typelimits prints where each kind of type-level computation stops.
func typelimits(tsc string, slow bool) {
	dir, done := temp()
	defer done()
	if abs, err := filepath.Abs(tsc); err == nil && strings.ContainsRune(tsc, filepath.Separator) {
		tsc = abs
	}
	c := checker{tsc, dir}
	a := func(n int) string { return strings.Repeat("a", n) }
	tail := "type R<S extends string, A extends 0[] = []> = S extends `a${infer T}` ? R<T, [...A, 0]> : A['length'];\n"
	build := "type Build<N, A extends 0[] = []> = A['length'] extends N ? A : Build<N, [...A, 0]>;"
	for _, probe := range []struct {
		name   string
		source func(int) string
		high   int
	}{
		{"non-tail recursion depth", func(n int) string {
			return "type R<S extends string> = S extends `a${infer T}` ? [0, ...R<T>] : [];\n" + fmt.Sprintf("const x: R<'%s'>['length'] = %d;", a(n), n)
		}, 5000},
		{"tail recursion depth", func(n int) string { return tail + fmt.Sprintf("const x: R<'%s'> = %d;", a(n), n) }, 20000},
		{"tuple built by tail recursion", func(n int) string { return build + fmt.Sprintf("\nconst x: Build<%d>['length'] = %d;", n, n) }, 20000},
		{"distributed union size", func(n int) string {
			keys := make([]string, n)
			for i := range n {
				keys[i] = fmt.Sprintf("'k%d'", i)
			}
			return "type D<T> = T extends string ? { v: T } : never;\ntype U = " + strings.Join(keys, "|") + ";\nconst x: D<U> = { v: 'k0' };"
		}, 60000},
		{"statements of a type-level stack machine", func(n int) string {
			return "type Run<P extends string, A extends 0[] = []> = P extends `+${infer R}` ? Run<R, [...A, 0]> : A['length'];\n" +
				fmt.Sprintf("const x: Run<'%s'> = %d;", strings.Repeat("+", n), n)
		}, 20000},
	} {
		value, code := c.largest(probe.source, 1, probe.high)
		if code != "" {
			code = "  then " + code
		}
		fmt.Printf("%s: %s%s\n", probe.name, value, code)
	}
	accepted := func(source string) string {
		if code, _ := c.check(source); code != "" {
			return code
		}
		return "ok"
	}
	// chunking: run tail-recursive steps in blocks so that no single chain passes the limit
	chunked := `
type Ten<T extends 0[]> = [...T,...T,...T,...T,...T,...T,...T,...T,...T,...T];
type Digit<N extends number> = [[],[0],[0,0],[0,0,0],[0,0,0,0],[0,0,0,0,0],[0,0,0,0,0,0],[0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0]][N];
type Make<S extends string, A extends 0[] = []> = S extends ` + "`${infer H}${infer R}`" + ` ? Make<R, [...Ten<A>, ...Digit<H extends ` + "`${infer D extends number}`" + ` ? D : never>]> : A;
`
	for _, n := range []int{999, 9999, 10000, 20000} {
		fmt.Printf("tuple of %d built by digits (no deep recursion): %s\n", n, accepted(chunked+fmt.Sprintf("const x: Make<'%d'>['length'] = %d;", n, n)))
	}
	for _, size := range []int{316, 317} {
		keys := make([]string, size)
		for i := range size {
			keys[i] = fmt.Sprintf("'%d'", i)
		}
		source := "type U = " + strings.Join(keys, "|") + ";const x: `${U}-${U}` = null as never; export { x };"
		fmt.Printf("template literal %dx%d = %d members: %s\n", size, size, size*size, accepted(source))
	}
	// recursion through a property is only expanded when looked at
	lazy := "type R<S extends string> = S extends `a${infer T}` ? { n: R<T> } : 0;\n" + fmt.Sprintf("const x: R<'%s'> | null = null; export { x };", a(5000))
	fmt.Println("5000 levels through an object property:", accepted(lazy))
	// total work in one statement; 6000 takes about a minute
	counts := []int{2000}
	if slow {
		counts = append(counts, 6000)
	}
	instantiations := regexp.MustCompile(`(?m)^Instantiations:\s+(\d+)`)
	for _, k := range counts {
		chains := make([]string, k)
		for i := range k {
			chains[i] = fmt.Sprintf("R<'%s%d'>", a(990), i)
		}
		_, log := c.check(tail+"type M = "+strings.Join(chains, " | ")+";\nconst x: M = 990; export { x };", "--extendedDiagnostics")
		count, errors := "?", "no error"
		if m := instantiations.FindStringSubmatch(log); m != nil {
			count = m[1]
		}
		if strings.Contains(log, "error TS") {
			errors = "errors"
		}
		fmt.Printf("%d chains of 990 steps: %s instantiations, %s\n", k, count, errors)
	}
}
