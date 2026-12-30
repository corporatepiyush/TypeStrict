# Performance: what Go projects and the Go toolchain teach, and what applies here (2026-12-27)

Numbers in the "claimed" column are the source's own, on its own hardware and Go version.
"Ours" says what we have done or measured; "open" means neither.

## What Go does not do, so the transpiler must

| Fact | Source | Ours |
|---|---|---|
| A function over 80 cost units is never inlined; a call inside costs 57 | [inl.go](https://github.com/golang/go/blob/master/src/cmd/compile/internal/inline/inl.go) | keep hot helpers small; fused pipelines are written inline |
| Checks remain on `s[i+1]`, `s[i-1]`, `s[i*4]`, and on two slices of one length | [segflow, Go 1.21](https://segflow.github.io/post/bounds-check-elimination/), [go101](https://go101.org/optimizations/5-bce.html) | `range` loops have none; `List.At` is checked once (verified with `-d=ssa/check_bce`) |
| Methods on type parameters go through a dictionary: no inlining, up to 2× slower | [PlanetScale, Go 1.18](https://planetscale.com/blog/generics-can-make-your-go-code-slower) | open: generic user functions become Go generics; monomorphising them is a candidate |
| An integer `switch` is a jump table only at 8+ dense cases; a type switch is hashed | [switch.go](https://github.com/golang/go/blob/master/src/cmd/compile/internal/walk/switch.go) | open: `match` is a type switch; a tag field could make it a table |
| A pointer written in a loop is stored every turn: 3,024 ns against 567 with a local | [go101](https://go101.org/optimizations/1-pointer.html) | generated loops keep state in locals |
| `m[k] = m[k] + 1` hashes twice | [go101](https://go101.org/optimizations/6-map.html) | dictionaries are trees; one walk where the dictionary is updated in place and the key is a plain name |
| Overflow checks are ours, and Go cannot remove them | — | measured: 20% of `quicksort`; open: drop `i+1` under `i < n` |

## Memory

| Technique | Claimed | Source | Ours |
|---|---|---|---|
| Preallocate to the known length | 28.5 µs, 19 allocs → 7.1 µs, 1 | [goperf](https://goperf.dev/01-common-patterns/mem-prealloc/) | done for ranges, `map`, `filter`, `flatMap`, fused pipelines and counted `fold`/`Push` |
| One block for many small values | 101 → 2 allocations | [go101](https://go101.org/optimizations/0.3-memory-allocations.html) | open: records built in a loop |
| Put several objects in one struct with an inline array | 4 → 1 allocation per read | [CockroachDB](https://www.cockroachlabs.com/blog/how-to-optimize-garbage-collection-in-go/) | open |
| All strings of a record in one string | "smaller heap" | [Prometheus stringlabels](https://prometheus.io/blog/2023/03/21/stringlabel/) | open |
| Intern repeated strings | 3× in their diagram | [VictoriaMetrics](https://victoriametrics.com/blog/tsdb-performance-techniques-strings-interning/) | open: decoders; immutability makes it safe |
| Pool scratch buffers (`sync.Pool`) | 864 → 42 ns | [goperf](https://goperf.dev/01-common-patterns/object-pooling/), [VictoriaMetrics](https://victoriametrics.com/blog/tsdb-performance-techniques-sync-pool/) | runtime buffers only: reuse of a value the program can see would break immutability |
| Bump arena with offsets instead of pointers | — | [Pebble](https://github.com/cockroachdb/pebble/tree/master/internal/arenaskl) | open: flat data with one lifetime |
| Columns and a selection vector, filtered without copying | — | [TiDB chunk](https://github.com/pingcap/tidb/blob/master/pkg/util/chunk/chunk.go) | open |
| Slices of pointer-free values are not scanned | — | [Go wiki](https://go.dev/wiki/CompilerOptimizations) | `List<Int>` is flat |
| Pointer-free map keys and values are not scanned | — | [go101](https://go101.org/optimizations/6-map.html) | — |

## Speed

| Technique | Claimed | Source | Ours |
|---|---|---|---|
| Profile-guided optimization | 2–14% | [go.dev/doc/pgo](https://go.dev/doc/pgo) | `profile` command; `go run ./tools/dev pgo` |
| `strconv` over `fmt`; a table for small numbers | 143 → 64 ns, 2 → 1 allocs | [Uber guide](https://github.com/uber-go/guide/blob/master/style.md), [Valyala](https://speakerdeck.com/gopherconrussia/performance-optimization-sins-aliaksandr-valialkin) | numbers go straight into string builders |
| Direct-coded lexers (`switch`/`goto`) rather than tables | "generally faster"; no Go numbers | [re2c](https://re2c.org/manual/manual_go.html) | open: ours is a table |
| Lazy work: decode or find only what is read | — | Valyala | tokens are built when a grammar takes them: 663 → 213 MB, measured |
| Few passes over data; parallel where independent | esbuild: 3 AST passes | [esbuild](https://github.com/evanw/esbuild/blob/main/docs/architecture.md) | the second stage reuses its type checks: 8–10% faster builds, measured |
| Memoise pure functions with few inputs | — | [VictoriaMetrics](https://victoriametrics.com/blog/tsdb-performance-techniques-functions-caching/) | open; unbounded growth |
| SIMD (`simd/archsimd`) | — | [pkg.go.dev](https://pkg.go.dev/simd/archsimd) | amd64 only, experimental; measured 2× on dot, not adopted |
| GC: Green Tea (default), `GOGC` | 10–40% less GC time; doubling `GOGC` halves it | [Go 1.26](https://go.dev/doc/go1.26), [GC guide](https://go.dev/doc/gc-guide) | 200 in programs and the checker, 400 in the compiler and `go build` |

## In the compiler itself

A compile is one short process, so what pays is allocating less, converting less, and doing
independent work at the same time.

| Practice | How it is used |
|---|---|
| Index once, then search | positions are found in an index of line starts |
| Convert straight, and once | text goes between bytes and the checker's UTF-16 with no `[]rune`, and a file is converted when it changes |
| Keep a digest, not the bytes | one tree per file is kept, and the reply it came from is not copied |
| Size from the last run | the second stage's type maps start as large as its last check filled them |
| Run independent checks side by side | a program with imports has its modules and the program joined from them checked in two checkers; the text is joined from the files as parsed, the rules of each module run on the rewritten trees |
| A collector target for each Go process | 200 for the checker, 400 for the compiler and `go build` |

## Not adopted, and why

JIT and assembly (sonic, simdjson-go, klauspost) need code generated Go cannot carry, mostly
amd64 only. Object pools for program values, zero-copy aliasing and in-place parser reuse
conflict with values that never change, except where the second stage proves no one can see it.

## Not found

No primary source read for: loop-invariant code motion, common subexpression elimination,
unrolling, branch-free rewrites, range-over-func cost. fasthttp's own repository, Badger,
etcd, Dolt's internals and InfluxDB were not read.
