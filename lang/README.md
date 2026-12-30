# TypeStrict: the language

A strict language with TypeScript's syntax. It is not TypeScript, Node or Go: TypeScript is the surface, Go the engine, and the library in `prelude/` is all that exists. A program is accepted only if `tsc` (with no standard library) and our checker both accept it. Programs as written also pass plain `tsc` (`../tsconfig.json`, as an editor runs it), which checks less.

```sh
npm install
```
```sh
go run ./compiler run examples/network/098_crawler.ts
```
```sh
go run ./compiler test examples/run/294_tests.ts
```
```sh
go run ./tools/dev accept
```
```sh
go run ./tools/dev run
```
```sh
go run ./tools/dev pgo
```

## What it looks like

```ts
type Job = { name: string; workers: Between<1, 64> };
const jobs = schema<Job>();                       // the decoder is written from the type
export const load = (path: string) => Do(function* () {  // errors and effects are inferred
  const raw = yield* reading(path, (f) => f.read());
  const job = yield* jobs.decode(raw);            // a Result steps through too
  return 1000 / job.workers;                    // 1..64 is already a divisor
});
```

## Three layers

A feature is put in the highest layer that can carry it.

1. **Types** (`prelude/`): `tsc` itself refuses the program.
2. **Compiler** (`compiler/`): what types cannot see, and writing Go from types.
3. **Native Go** (`rt/`): behaviour, behind a typed interface.

| Feature | Types do | Compiler does | Go does |
|---|---|---|---|
| `match`: every case, or a chain of nested patterns and guards | exhaustiveness, dead cases, narrowing, an example of what is missed | writes `if`s and switches | |
| `import` | privacy between files; `Abstract` types | renames and joins modules; unique names | |
| Signatures, functors, rows | all of it | specialises `R extends {...}` | |
| `service` / `provide` | requirements in effects; `main` accepts none | unique names | passes them with the running `IO` |
| Streams | endless ones cannot be read whole; a filter on one says when to give up | | lazy iteration |
| Typed terms (GADT uses) | `Apply` over `IdKind`, `ConstKind` | one copy per kind | |
| Scopes | only plain data leaves | where a task is forked | closes handles |
| `timeout` | | marks loop turns | cancels and waits |
| `schema<T>()` | refuses undecodable types | writes the decoder | strict parsing |
| `regex`, `lexer`, grammars | typed groups and token kinds | checks patterns and ambiguity; builds the lexer's automaton | runs them in linear time |
| Ranges | bounds, their sums, and the proofs they give | | run-time check |

## How it works

| Stage | What | Where |
|---|---|---|
| 0 | `tsc` with only our library (which also states what may leave a scope), then our rules (exact values, where a task is forked, `Once`, `Total`) | `prelude/`, `compiler/check.go`, `scopes.go`, `linear.go` |
| 1 | TypeScript syntax tree and types to static Go. Tail calls, mutual tail calls and recursion through `andThen` or `return yield` become loops; do-blocks and `andThen` chains become straight-line code; schemas, regular expressions, lexers and grammars are generated from the type or literal; `map`, `filter`, `fold` with a literal function become loops | `compiler/` |
| 2 | Reads that Go with `go/ast` and `go/types`: removes copies, reads through records that only carry fields, builds accumulators in place, turns unused ranges into counted loops, preallocates, limits stack size, updates lists and dictionaries in place where nothing can tell, refuses unexpected imports. A pass whose output does not type-check is discarded | `refine/` |
| 3 | `go build`, optionally with a profile (`-pgo`) | `go run ./tools/dev pgo` |

`check | build | run | profile` are the compiler's commands. `check` also compiles the Go it writes, so what it accepts, builds. `run` runs the program in the caller's directory, which is all the program can reach. `profile` runs it five times under Go's CPU profiler and saves `file.pgo` beside it, which later `run`s build with: 3–13% faster on the benchmarks tried. `OPT=none` turns stage 1's optional optimisations off (loops for recursion are not optional). Stage 2 is `go run ./refine main.go`.

**Profiling:** every compiled program obeys `LANG_STATS=1`, `LANG_CPUPROFILE=file` and `LANG_MEMPROFILE=file`, for `go tool pprof`. A program is built without symbols or debugging data; `LANG_DEBUG=1` keeps them, for a debugger.

**Run-time safety:** file access cannot leave the working directory (`os.Root`); outside data enters only through a schema that rejects missing, unknown, duplicate and wrong-typed fields; integer overflow traps; input sizes are capped.

## The wider library

A prelude file listed in `compiler/native.go` is implemented by Go functions of the same names: adding to these takes a declaration and a Go function, and nothing in the compiler. `std/logic`, `std/units`, `std/secrets`, `std/time` and `std/sql` are imported by name; the rest is always there.

| Area | What | Not there |
|---|---|---|
| `bytes.d.ts` | immutable bytes, big-endian integers, base64, SHA-256, HMAC, PBKDF2 | |
| `socket.d.ts` | TCP client and server, scoped like files, deadlines, cancellation | TLS, UDP, Unix sockets; listening is on this machine alone unless `LANG_LISTEN` says otherwise |
| `files.d.ts` | binary read and write, directories, rename, size, time | streaming writes, seeking |
| `std/time` | `Instant`, `Duration`, IANA zones, calendar days; adding two instants does not type-check | custom formats |
| `std/logic` | unification search over typed terms with a step limit; semi-naive `fixpoint` and `joinOn` | negation, disequality, tabling |
| lists of numbers, `Grid` | `sum`, `minimum`, `maximum`, `mean`, `sorted`, `runningSum`, `zipWith`, `histogram` run as kernels, parallel above 32,768 items | GPU, SIMD |

Also in the library: bit operations and size conversions on integers, mathematics on `number`, `List.set` / `insertAt` / `removeAt`, neighbour and range queries on `Dict`.

Also missing for general use: command-line arguments, subprocesses, arbitrary-precision and decimal numbers, a hash map.

## No mutation; updates in place

Every value is immutable, and there is no mutable array. `xs.set(i, v)`, `swap`, `update`, `insertAt`, `removeAt` and `dropLast` give a new list. Stage two does the update in place where it can prove that nobody will read the old list again and nothing else holds its storage (`refine/unique.go`); anywhere it cannot, it copies. So a gap in the proof costs speed, and a wrong proof would change meaning: `go run ./tools/dev fuzz` generates programs full of shared lists and compares their output with and without the pass.

- It follows lists and dictionaries held in variables and in records at any depth, through function calls, loops, mutual recursion, conditional expressions and the running total of a `fold`. It does not follow collections inside lists, options, unions or dictionaries, or state held by an `IO` loop: those copy.
- A dictionary updated in place copies each node of its tree the first time it touches it, so older versions that share nodes are unaffected.
- Where code that runs once still needs a list it passes to a recursive function that updates it, it passes a copy, once, instead of every update copying.
- A list captured by a function or a task is never updated in place.
- `OPT_REPORT=1` says how many updates are done in place, and `REFINE_EXPLAIN=1` why each of the others copies. `run`, `build` and `check` all apply stage two; with `OPT=none` every update copies, so a loop of `set` is quadratic.

## Numbers

A whole number is written plainly. Its type comes from where it stands: `Int` when nothing asks, a sized integer, `NonZero` or `Natural` when a parameter or annotation asks for one, and a float where a float is asked (beside a float, or as a `number` argument); a sum of whole numbers, `24 * 60`, is typed the same way. A number with a decimal point is always a float, so a `fold` over floats starts at `0.0`.

```
const byte: Byte = 200;                 // 300 is refused: it does not fit
const step: NonZero = 7;                // 0 is refused
const high: Integer<"u64"> = 0x9e3779b97f4a7c15;
const total = xs.fold(0, (t, n) => t + n);
```

A constant that must be `NonZero` or a size other than `Int` says so, as above: `const k = 7` is an `Int`. A literal can never stand for a checked or named type (`Port`, a refinement, an `Abstract`): those are built by their own functions.

Between sizes the rule is Haskell's `int-cast`: a conversion that can lose nothing is plain (`byte.toU32()`), and one that could gives an `Option` (`n.toByte()`, `u.toInt()` from a `u64`), as Haskell's `toIntegralSized` does. Keeping only the low bits, which is what `fromIntegral` and Idris's `cast` do without saying, is asked for by name: `toByteWrapping()`.

To do this the compiler reads the files, finds the whole numbers in the syntax tree, and hands the checker a copy in which each is `__n(3)`; positions are mapped back. Plain `tsc` is given other integer types (`prelude/editor/`), so that an editor accepts bare literals.

## One `do`

`Do(function* () { ... })` is the only block. What it is, its steps say: a step on a `Ref` makes a transaction, a step on an `IO` an `IO`, otherwise `Result` or `Option`. A `Result` may be stepped through in an `IO` block, and where only `Result` steps stand but an `IO` is expected, the block is an `IO`. A block with no step takes its kind from its type; if nothing says, it is refused.

This is decided before the last type check: the compiler names the block, and from there each of the four is typed and written as it always was. `IO`, tasks and transactions are generated by the same code as before, and every program's Go was identical after the change. The block is written `Do`, since `do` is a reserved word that TypeScript cannot parse.

## Operators

Integers take `+ - * / % < <= > >= === !==`, as numbers do where there is a class of numbers. `/` and `%` need a divisor that cannot be zero, overflow stops the program, and two sizes do not mix (`byte + int` is refused; convert one). `===` also compares records, unions, lists and options, all the way down; values that hold functions cannot be compared, and two different types are refused. What has an operator has no method; methods remain for the rest: `min`, `max`, `shiftRight`, the wrapping forms.

`tsc` has these operators only for `number`, so the compiler asks it what each operand is and hands it an internal call for `a + b`, round by round until nothing is left to type. Each round costs a type check: large programs compile in 0.3–0.4 s rather than 0.2–0.3 s.

`match(v, { circle: f, _: g })` gives `g` every case not written.

## Steps and context

- A step is written `yield* e`, and may stand anywhere in an expression that is sure to run once. A bare `yield` is refused: only a delegating step tells TypeScript the type of what it gives, so plain `tsc` types every step.
- Every generated function takes the context first, so `timeout` and cancellation reach pure loops.

## Optimisation across a program

- A pipeline of `map` and `filter` ending in `fold`, `len`, `count`, `sum` or a list is one loop, followed into top-level functions in any file.
- A list named in one statement and read once by the next is part of that loop: `const a = xs.map(f); return a.filter(g)...` costs what the chain does.
- A `range` that is only walked is a counted loop; no list is built.
- `OPT_REPORT=1` says what was rewritten. `advise file.ts` also reports what was not: a list scanned once per item of another (found through calls), `.filter(f).len()`, sorting to take one end.
- Type queries are batched and their text cached: a generated 2,000-line project checks in 1.4 s (3.3 s before). Compilation is whole-program, not incremental.

An application written in the language, and what it exposed, is in [`apps/notes`](../apps/notes/README.md).

## Errors

A message says what is wrong and, where there is one, what to write instead, then shows the line:

```
2:3 error: `if` does not exist; write `condition ? a : b`, or `match`
      if (b) { return 1; }
      ^
```

Refused syntax is named before `tsc` runs (`compiler/refused.go`). `tsc`'s diagnostics are rewritten from their code and the reasons attached to them (`compiler/translate.go`); one with no rewrite is shown as `tsc` wrote it, with its code. Under `run`, a deadlock or stack overflow is one `crash:` line in place of Go's dump; a program from `build`, compiled by hand, still prints the dump.

## Tests

`examples/run/` holds 274 programs with expected output, and `bench/` holds 71 more (see [`bench/README.md`](bench/README.md)). The programs that open a local port are in `examples/network/`: they are checked, not run. `go run ./tools/dev run` builds each three ways (stage 1 unoptimised, stage 1 optimised, both stages) and requires identical output; `examples/matrix/` holds 3,006 more, run by `--matrix`; the programs in `bench/` are too large to run with every update copying, so they run with both stages only. `go run ./tools/dev fuzz` compares random programs full of shared lists with and without in-place updates; `--race` adds Go's race detector. `examples/reject/` holds 227 programs that must be refused, each with the expected message on its first line; `go run ./tools/dev accept` checks them and the guide's programs. Go fuzz targets cover the lexer, the source rewriting, regular expressions and grammar parsing.

## Measured (`bench/`)

| Benchmark | Stage 1 | Stage 1 + 2 |
|---|---|---|
| append 30,000 items in a fold | 0.5 ms, 1.5 MB | 0.3 ms, 1.4 MB |
| build a 108 kB string in a fold | 59 ms, 1,090 MB | 0.6 ms, 0.8 MB |
| count 40,000 keys in a dictionary | 13 ms, 27 MB | 6.4 ms, 0.6 MB |
| range, map, filter, fold, 3,000 times | 7.2 ms, 25 MB | 3.9 ms, 0.2 MB |
| 200,000-step `IO` loop | 0.3 ms, 0.2 MB | 0.3 ms, 0.2 MB |
| decode 5,000 JSON records | 8.1 ms, 7.6 MB | 7.7 ms, 7.6 MB |
| expression interpreter | 15 ms, 4.4 MB | 15 ms, 4.4 MB |

Measured 2026-12-28 on an M1 Pro, best of five: `go run ./tools/dev measure` (`--opt stmt,fuse,loops` for
stage 1 alone).

## Libraries written in the language, and applications

`lib/` holds a JSON reader and writer, a document store (queries compiled to functions, indexes, aggregation) and an HTTP/1.1 layer (query strings, chunked bodies, routes, ETags). [`apps/docstore`](../apps/docstore/main.ts) puts them together as a database server with a log on disk and lock-free reads of a snapshot; [`apps/notes`](../apps/notes/README.md) is HTTP in front of PostgreSQL. `bench/apps/` compares JSON, XML and the store, in memory and on file, with the same programs in JavaScript.

Numbers are written as JSON writes them (`1000000`, not `1e+06`). `appending(path, use)` adds to a file that `writing` would empty.

## Gone on purpose

`any`, `unknown`, `null`, `undefined`, optional `?`, `as`, `!`, `let`, loops, classes, `throw`, `==`, truthiness, array literals, index access, `console`, `JSON`, `Math`, and every other JavaScript built-in.

## What the library gives, and who enforces it

"Checker" means our rules in `compiler/`, which run after `tsc`.

| Idea | Borrowed from | Surface | Enforced by |
|---|---|---|---|
| Nested pattern matching | SML, OCaml | `match(v).case(pattern, f).when(pattern, guard, f).else(f)` | tsc: exhaustive, no dead case |
| Modules, sealed types | SML signatures, OCaml `private` | `import`, `Abstract`, `newtype` | tsc; unique names: compiler |
| Row polymorphism | PureScript, OCaml | `<R extends { name: string }>` | tsc; compiled once per type |
| Required services | Haskell mtl, Effect, Koka | `service`, `.use`, `.provide` | tsc |
| Lazy, possibly endless data | Haskell | `Stream<T, "finite" \| "endless">` | tsc |
| No null | ML, Haskell | `Option<T>`, `Unit` | tsc + checker |
| Errors as values | Rust, Haskell | `Result<T, E>`, typed errors in `IO` | tsc |
| Do-notation, early return | Haskell, Rust `?` | `yield*` in `Do`; errors and effects inferred | tsc; which kind of block: compiler; step position: checker |
| Exhaustive cases | ML | `match` | tsc |
| Sized, checked integers | Rust | `Integer<S>`, checked and wrapping ops | tsc; literal range: checker |
| No divide by zero | Idris | `NonZero`, `Positive` | tsc |
| Immutable collections | ML | `List`, `NonEmptyList`, `Dict` | tsc |
| Index in range | Dependent ML, Idris | `Vec<T, N>`, `Fin<N>` | tsc |
| Grid shapes | Dependent ML | `Grid<R, C>` | tsc |
| Refinements | Liquid Haskell | `newtype("Even", test)`, `Refined<Base, Name>` | tsc; one definition per name: checker |
| Units of measure | F# | `Quantity<{ m: 1; s: -1 }>`, `times`, `per` | tsc |
| What GADTs are used for | Haskell, tagless final | a signature over `F extends Kind`, `IdKind`, `ConstKind<X>` | tsc; compiled once per kind |
| Typed routes | Servant | `route("GET", "/users/:id", ...)`, `router` | tsc |
| Secrets | information-flow types | `Secret<T>`, `reveal(why)` | tsc |
| Integer ranges | Ada, Liquid Haskell | `Between<1, 10>`, `between<1, 10>(n)`; a positive range is `NonZero` | tsc |
| Schemas from types | Haskell deriving, serde | `schema<T>()`: records, tagged unions, lists, options, ranges and marked numbers, recursion, unions of unlike values | tsc refuses undecodable types; strictness at run time |
| Text formats | Haskell `regex-applicative`, typed lexers and grammars | `regex`, `lexer`, `Grammar` | tsc for field types; pattern and ambiguity: compiler |
| Type classes | Haskell | `Eq`, `Ord`, `Show`, `derive` | tsc; `derive` on data only: checker |
| Higher-kinded types | Haskell | `Kind`, `Functor`, `Monad` | tsc; compiled once per kind |
| Pure by default | Haskell, Koka | `IO<A, E, Effects>` | tsc: nothing acts except through `IO` |
| Resources | ATS, Haskell | `reading`, `writing`, `scoped` | tsc: only plain data leaves (`prelude/confine.d.ts`); checker: a task is forked only where its scope opens |
| Used exactly once | Idris, Rust | `Once<T>` | checker |
| Termination, when asked | Idris | `Total<R>` result type | checker: something must get smaller |
| Transactions | Haskell | `STM`, `Ref`, `atomically` | tsc |
| Structured concurrency | Go, Concurrent ML | `scoped`, `both`, `parallel`, `Channel`, `select` | tsc + checker |
| Untrusted input | Rust serde | `Untrusted`, `Schema<T>` | tsc; strictness at run time |
| Compile-time SQL | ts-sql | `database<DB>(file).query`, over tables in a JSON file | tsc |

`tsc` is not sound, and each place it is loose has to be closed by hand: a method's parameter is
checked both ways (`Service` is therefore `in out`), a generic indexed access is checked by its
constraint (`Apply` is therefore written case by case), and an explicit type argument can be a union
where one value was meant (`vec` demands one length).

Scope safety needs no region types: a handle can only be used through an effect, so it is enough that the result holds no handle and no unrun work. The walk that decides this is a whitelist, so a type it does not know, including `{}`, is refused.

Programs may also use `import` and `export`, `function*` as a do-block, destructuring, template strings, record spread, generic functions, and TypeScript's conditional, mapped, indexed and template-literal types.

## Limits

- **`yield*`** cannot stand in a branch of `?:`, after `&&` or `||`, or inside another function.
- **Scopes are strict:** returning from inside one a function that does any work is refused, even if it captured nothing.
- **Schemas** cannot read an option of an option, a function, a secret, a sealed type or an unsigned 64-bit number. **Regular expressions** are RE2's: no back-references or look-around. Only `plus` keeps a range; other arithmetic gives a plain integer.
- **Endless streams:** `filter` on one takes a patience and traps when that many items in a row are rejected.
- **`match` chains:** a union inside a pattern needs its `tag`; a pattern's shape is checked only through "can this ever match".
- **A definition that only one branch of `?:` reads** is worked out in that branch, so a trap it would have raised on the other path does not happen. `orElse` likewise works out its argument only when the value is missing.
- **Recursion that is not last** (including in `do` blocks of `Result` and `Option`) uses the stack: `f(n - 1).andThen((x) => more)` or `1 + f(n - 1)` a few million deep will crash.
- **`Total`** accepts two shapes only: a part of a matched value, or counting down past a bound. Functions passed in as arguments are assumed to finish. Mutual recursion is refused.
- **`Once`** values cannot be stored, and only named top-level functions can receive them.
- **`timeout`** stops work where it waits and at each turn of a loop, including pure tail recursion. Work inside one library call (a huge sort) finishes first.
- **Shapes** are exact in Go: passing a wider record or a narrower union copies it (a list of them is copied item by item). A `Dict`, `Ref` or `Channel` cannot be widened.
- **TypeScript narrows** a union-typed constant to its case, so `fold` sometimes needs its type argument.
- **Higher kinds:** the library's `OptionKind`, `ListKind`, `IdKind`, `ConstKind`, and a program's own, declared as an interface extending `OwnKind` over a named type. A kind takes one argument and has one dictionary, whose functions are written in it as arrows.
- **Typed terms** are functions over the signature, not data: they cannot be stored or parsed, and a signature member cannot itself be generic.
- **Imports** are of your own files, by relative path; there is no re-export and no package system.
- **`serve`** and `absurd` are not exercised by any example.
- **Stage 2** rewrites only what is listed under "How it works" and "No mutation".
