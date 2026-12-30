# The parts of TypeStrict, the problem each solves, and how others solve it (2026-12-27)

Each part is looked at twice: as a problem (the best known algorithm) and as Go (how to do it
well here). Figures are the source's own unless marked **ours**. "Read" means the page was
read; "search" means only a search summary was seen, so check before relying on it.

## Compiler

| Part (files) | The problem | As a problem | In Go | What to do here |
|---|---|---|---|---|
| Source rewrites (`yield.go`, `operators.go`, `program.go`) | rewrite source and keep positions | incremental reparsing (rust-analyzer), transform source maps (Biome) — search | edit lists, not repeated re-parses | measure how many rewrite rounds real programs take |
| Type checking (`check.go`, `ast.go`) | ask an external checker | snapshots, batched requests (TS API) — search | decode the binary tree lazily, flat arrays ([Zig](https://github.com/ziglang/zig/pull/7920), [flattening](https://www.cs.cornell.edu/~asampson/blog/flattening.html)) | index-based nodes if decoding shows in the profile |
| Lowering (`translate.go`, `emit.go`) | patterns, generics | decision trees ([Maranget](https://www.cs.tufts.edu/~nr/cs257/archive/luc-maranget/good-trees08.pdf)); monomorphise ([Go study](https://arxiv.org/pdf/2208.06810)) | integer tag + `switch` gives a jump table at 8+ cases; a type switch does not | tag sum types; monomorphise hot generics |
| Fusion (`fuse.go`) | build no intermediate list | complete fusion ([strymonas](https://arxiv.org/html/2412.15768v2)) covers zip and flatMap | a `for` loop, checks hoisted | done for `map`, `filter`, `enumerate`, `flatMap`, `zip`, `take`, `drop` and the consumers |
| Second stage check (`refine/main.go`) | type-check the Go again | cache export data ([gopls](https://go.googlesource.com/tools/+/21d2256f2cdf2aa29551f16deb6a51975db463d9)) | skip bodies where possible | done: cached package paths, reused checks |
| Reuse (`unique.go`, `boundary.go`) | use dead memory again | reset/reuse ([Lean](https://arxiv.org/abs/1908.05647), 1.74× slower without, per summary), [Perceus](https://www.microsoft.com/en-us/research/publication/perceus-garbage-free-reference-counting-with-reuse/) | static: prove it, then write in place | done, `sorted()` included |
| `go build` | build the output fast | build cache; split large functions | `-s -w` | done |

## Runtime

| Part | The problem | As a problem | In Go | What to do here |
|---|---|---|---|---|
| `List` | a sequence that never changes | flat copy-on-write vs [RRB trees](https://www.cs.purdue.edu/homes/rompf/papers/stucki-icfp15.pdf) (random reads 2–3.5× an array) | flat slices; no checks in `range` | stay flat; write in place when unique |
| `Dict` | an ordered map that never changes | [CHAMP](https://ir.cwi.nl/pub/25538/Thesis_MSteindorfer.pdf) for hashed; B-tree for ordered ([tidwall](https://github.com/tidwall/btree) path hints) | keys and values in arrays, few pointers | benchmark ours against a B-tree with path hints |
| Integers | catch overflow | range analysis, [ABCD](https://homes.cs.washington.edu/~bodik/ucb/research/pldi00.html) | `math/bits`; inline budget 80 | **ours**: removing `i+1` checks alone gained nothing |
| Text, numbers | build output | one buffer, size first | `strconv.Append*`, `Builder.Grow` | done for builders and templates |
| JSON | decode to a schema | generated codecs, no reflection ([easyjson](https://github.com/mailru/easyjson), [vtprotobuf](https://github.com/planetscale/vtprotobuf)) — read | `jsontext`; intern repeated strings | generate per-type decoders |
| Lexer | longest match | direct code vs tables: code wins small, tables large — search | `switch` per state ([re2c](https://re2c.org/manual/manual_go.html)) — read; NUL sentinel, 8 bytes at a time ([go-json](https://github.com/goccy/go-json)) — read | emit code for small lexers |
| Grammar | parse LL(1) | [flap](https://arxiv.org/html/2304.05276v3): normalize the typed grammar and fuse the lexer in; no tokens, no closures; 1.4 GB/s JSON — read | a loop over a state, not mutual recursion | **the largest win available**: same type system as ours |
| Sorting, kernels | use the cores when worth it | [heartbeat scheduling](https://www.andrew.cmu.edu/user/mrainey/papers/heartbeat.pdf) | no setup for short lists | done: short lists not set up, scratch pooled |
| Tasks, IO | wait cheaply | bounded concurrency | `net.Buffers`, large copy buffers | measure server programs under load first |
| Logic | unify | triangular substitutions, persistent map past ~100 bindings ([faster-miniKanren](https://github.com/metareflection/faster-miniKanren)) — search | — | check ours |

## flap, as it would apply

1. Normalize the typed grammar so every rule is `n → token n₁ … nₖ` or `n → ε`, at most one
   rule per token. Our type check already guarantees what this needs, **except** for our
   relaxation for a nullable left side, which must be re-checked.
2. Replace each token by its regular expression, specialised per rule; skip rules become a loop.
3. Emit one state per (live derivatives, what to do on a match): a `switch` on the byte.

Not covered by the paper: `map` actions (attach them to the rules) and error messages, which we
must keep.

## Pools

What is true of Go 1.27.5:

- `sync.Pool` is per processor and empties over two garbage collections.
- Storing a slice in it allocates its header; store a pointer to a box.
- Large buffers stay alive ([golang/go#23199](https://github.com/golang/go/issues/23199)); cap what goes back.
- Of five pools read, [libp2p](https://github.com/libp2p/go-buffer-pool/blob/master/pool.go)'s rule is the safe one:
  `Put` files under the class below the capacity, `Get` asks the class above the length.
- `runtime.freegc` (the compiler freeing dead slices) exists but is off unless
  `GOEXPERIMENT=runtimefreegc`; milestone Go 1.28 ([issue](https://github.com/golang/go/issues/74299)).
- Go already puts small slices on the stack (1.25, 1.26) and has faster small allocations (1.27).

The order to try, for a temporary: do not make it (fusion); write into a dead one (reuse);
keep it on the stack; only then pool it. A pool may only take a value the second stage proves
dead, never one the program can still see.

### Measured here (M1 Pro, `GOGC=200`: make, fill, sum, drop; ns per round)

| Elements | `[]int64` make | pooled | records (string + int) make | pooled |
|---|---|---|---|---|
| 8 | 18 | 25 | 40 | 25 |
| 64 | 87 | 59 | 202 | 95 |
| 512 | 609 | 363 | 1,288 | 703 |
| 4,096 | 4,275 | 2,622 | 9,754 | 5,528 |
| 32,768 | 31,364 | 23,488 | 76,221 | 45,949 |
| 262,144 | 247,504 | 189,365 | 724,398 | 368,183 |

The same at 1 and 10 processors. This is a pool's best case: each slice is taken again at once,
and nothing is cleared (records put back would keep their strings alive until overwritten).
