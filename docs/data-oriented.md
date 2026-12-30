# Data-oriented practices: where TypeStrict stands (2026-12-27)

A checklist in three columns. "Done" means it is in the code; "to do" means it would apply
here and is missing. "Compiler" is the transpiler itself, "runtime" is `lang/rt`, "output" is
the Go it generates.

| Area | Done | Partly | To do | Not for us, and why |
|---|---|---|---|---|
| Layout | flat `[]int`, `[]float64`; `Grid` in one row-major slice; B-tree nodes as slices; syntax nodes in one block with one string of names | narrow fields in lexer tables | struct-of-arrays for lists of records (output); smaller syntax nodes, 96 bytes each (compiler) | Z-order, tiles for images: no image types |
| Hot paths | loop fusion; 4-way unrolled float kernels; fast path for short lists | hot/cold: rare failures build no message inline | hot/cold record splitting; fast paths for small integers in `show` | software pipelining: the hardware's job |
| Memory, cache | sizing once; reuse of unshared values; per-worker results | blocking (`transposed` only); Go's escape analysis for stack values | arenas for compiler passes; pools for proven-dead temporaries; cache-oblivious recursion | non-temporal stores, alignment: Go cannot express them |
| Branches, instructions | lookup table for ASCII in lexers; inlinable checked arithmetic | cold panics kept out of the inline budget | jump tables for `match` (integer tag) | branch hints, conditional moves: chosen by the Go compiler |
| SIMD | | | 8 bytes at a time in lexers and text search | intrinsics: `simd/archsimd` is experimental and amd64 only; we measure on arm64 |
| Structures, algorithms | bitset of token kinds; B-tree; interned regex states | open addressing: Go's own `map` | interned types; sparse sets in compiler analyses | spatial trees, ring and triple buffers: programs write these, the compiler does not need them |
| Batching | list kernels; deferred effects (`IO`) | buffered input and output | batched checker requests (types at locations and their texts); coalesced writes | quantization: would change results |
| Parallel | partitioning; grain size; deterministic reduction; workers take the next piece | | sharded state for transactions (one global lock today) | lock-free structures, NUMA: Go's channels and scheduler |
| Compiler, tooling | checked bounds-elimination hints (`y = y[:len(x)]`) | profile-guided builds (`profile` command); devirtualised sorting of numbers and text | monomorphise hot generics | link-time optimisation, `restrict`: not in Go |
| Domain patterns | streaming with bounded memory (`Stream`, `foldLines`) | | | entities, rendering, GPU batching: another domain |
| Serialization | | row storage in `Database` | generated decoders; dictionary encoding of repeated strings | columnar and delta formats: no columnar store |
| Measurement | profiles and before/after benchmarks | Pareto by hand | hardware counters | `perf`, cachegrind: not on macOS |
| Design | unrepresentable invalid states; value semantics; ownership moves; stable state numbers | | handles for compiler nodes and types | |
| Numerics | precomputed lexer tables | | | approximate and fixed-point math: would change results |

## Anti-patterns still present

- **Pointer chasing:** syntax nodes (contiguous, but linked by pointers), `Dict` and grammar nodes.
- **One allocation per object:** every compiler type and every logic term.
- **Unpredictable boxing:** logic terms are `any`.
- **Comparing by rebuilding:** two compiler types are compared by printing both (it does not
  show in the compile profile, so it waits).

## What the auditor looks for

`tools/goaudit` turns the items that can be seen in Go source into checks. The data-oriented
ones need facts about the whole program: which functions run many times, which fields of each
struct every function touches (through the calls it makes), and how indexes move in nested loops.

| Practice | Checks |
|---|---|
| AoS to SoA; hot and cold splitting | `sparse-fields-in-loop`, `hot-and-cold-together`, `padded-struct` |
| Contiguous values over pointers | `slice-of-small-pointers`, `allocation-per-element`, `pointer-chasing` |
| Access order, loop interchange | `column-order-walk`, `indirect-indexing` |
| Bit sets, dense sets | `number-set-as-map`, `large-flag-slice` |
| Tables and branch-free code | `switch-is-a-table`, `small-constant-map`, `branch-on-data` |
| Parallel layout | `contended-in-goroutines`, `false-sharing`, `atomics-side-by-side` |
| Batching | `system-call-per-item`, `query-per-item`, `clock-in-loop`, `channel-in-loop`, `lock-in-loop` |
| Buffers and queues | `buffer-per-turn`, `queue-without-ring`, `queue-reslice`, `make-in-loop` |
| Incremental computation | `window-recomputed`, `call-invariant`, `multiply-induction` |
| Devirtualisation, inlining | `dynamic-call-in-loop`, `hot-function-too-big` |
| Dictionary encoding | `string-as-tag`, `map-key-built` |
| Hidden work on hot paths | `allocation-in-hot-function`, `slow-call-in-hot-function`, `box-in-loop` |

**Not looked for, because source does not show it:** Z-order and tiling choices, loop unrolling
and software pipelining, prefetching and non-temporal stores, SIMD, quantisation and fixed-point
(they change results), cache-oblivious recursion, NUMA placement, profile and link-time
optimisation, and the rendering and entity-system patterns of other domains.
