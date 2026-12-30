# What each language catches, and when

Date: 2026-12-26. Tags: **P** = run on this machine (`go run ./check` in `probes/`; Go 1.27.5, OCaml 5.5.2). **D** = official docs or paper. **B** = background knowledge, unverified. **?** = not researched or not confirmed. Also run: rustc 1.100.1 with Clippy, TypeScript 7.1.2 on Node 26.10.0, GHC 9.14.1, Idris 2 0.8.0, PureScript 0.15.17. Dependent ML and ATS are not installed.

## Haskell, C and Go

- GHC can produce C, but its default backend is native code. The docs call the C backend the oldest code generator, deprecated around GHC 7.0; it remains for "unregisterised" builds of GHC (D).
- I was wrong to call Haskell a poor fit for Go. GHC already compiles a lazy language to strict machine code, so laziness does not block a Go target (B). The output would need thunks, a run-time cost (B). Evaluation order is also separate from the type features below.

## Where safety comes from

- Our transpiler checks the types before emitting Go. The target language, and the language the transpiler is written in, do not limit which of these checks it can offer.

## Failure by failure

**compile** = the program is rejected. **warn** = it still builds. **run** = fails while running. **none** = silently wrong or never detected.

| Failure | Go | Rust | OCaml | Haskell | PureScript | Idris 2 | Dependent ML |
|---|---|---|---|---|---|---|---|
| Absent value (nil) | run (P) | compile, `Option` (P) | compile, `option` (P) | compile, `Maybe` (P) | compile, `Maybe` (P) | compile, `Maybe` (P) | compile, `option` (B) |
| Index out of range | run (P) | run (P); Clippy can ban indexing (P) | run (P) | run, `!!` (P) | ? | compile with `Vect`/`Fin` (P) | compile, linear arithmetic (D) |
| Missing case | none (P) | compile (P) | warn (P) | warn, off by default (P) | compile (P) | compile (P) | ? |
| Wrong type at a cast or constructor | run (P) | compile (P) | compile (P) | compile (P) | compile (P) | compile (P) | compile (B) |
| Ignored error | none (P) | warn; silent with `let _` (P); Clippy can ban that (P) | warn; silent with `let _` (P) | warn with `-Wall` only (P) | ? | compile in `do`; silent with `_ <-` (P) | ? |
| Integer overflow | none (P) | run in debug, silently wraps with `-O` (P) | none (P) | none (P) | none, wraps at 32 bits (D) | none, `Int` wraps (P) | ? |
| Divide by zero | run (P) | run (P) | run (P) | run (P) | none, returns 0 (D) | run with prelude `div`; compile if a proof is required (P) | ? |
| Broken invariant (e.g. a "positive" that is 0) | compile through a constructor, but the zero value bypasses it: none (P) | compile, private field (P), unless the type's author derives `Default` (P) | compile, private type; the predicate itself runs (P) | compile, hidden constructor (P); predicate proofs with Liquid Haskell (D) | compile, hidden constructor (P) | compile, proof in the type (P) | compile for linear integer facts (D) |
| Use after close | run (P) | compile, moves (P) | typed state helps, old handle still works (P) | same (P); `LinearTypes` rejects it (P), experimental (D) | typed state, old handle still works (P) | compile, quantity 1 (P) | ATS linear types (D) |
| Data race | none; detector at run time (P) | compile (P) | none (P); OxCaml: compile (D) | none with `IORef` (P); STM avoids it (D) | ? (JavaScript runtime is single-threaded, B) | none with `IORef` (P) | ? |
| Side effect in the wrong place | none (B) | none (B) | none (B) | compile, `IO` in the type (P) | compile, `Effect` in the type (D) | compile, `IO` in the type (P) | ? |
| Non-termination | none (B) | none (P) | none (P) | none (P); Liquid Haskell checks it (D) | none (P) | compile if `total` (P) | none (B); ATS proofs are total (D) |
| False type on a foreign call | none (B) | none (P); `forbid(unsafe_code)` bans the block (P) | none (P) | none (P) | none (P) | none (P) | ? |

The OCaml entry in the last row uses a compiler primitive (`%identity`) to stand in for a foreign function. The Haskell and Idris 2 entries declare C's `abs` with the wrong type. PureScript was probed without its libraries, so `Maybe` and `Effect` there are declared in the probe itself.

The last row matters for us: hand-written Go behind a foreign call is unchecked in every language here.

Go does check some things at compile time: ordinary type errors, unused variables and imports, constant indexes out of range for arrays, and mixing two named types (B).

## The features, and what is left for run time

| Feature | Where | What it rules out at compile time | Left at run time |
|---|---|---|---|
| Sum types + exhaustive matching | all but Go | unhandled variants in Rust, PureScript and Idris 2; OCaml and Haskell only warn | the branch itself |
| Abstract / private / `newtype` | OCaml, Haskell, PureScript, Rust | building a value without its constructor function | the constructor's own check (D) |
| Parametric polymorphism | all; Go has a weaker form | a generic function inspecting or inventing values (B) | nothing |
| Type classes, higher-kinded types | Haskell, PureScript, Idris 2 | calling an operation on a type that lacks it | dictionary passing, unless specialised (B) |
| Row polymorphism | PureScript; OCaml objects and variants (B) | reading a field a record lacks (D) | nothing |
| GADTs | OCaml, Haskell, Idris 2 | ill-typed syntax trees and states (P in OCaml) | nothing extra |
| Effect types (`IO`, `Effect`) | Haskell, PureScript, Idris 2 | side effects inside pure code (P in Haskell and Idris 2) | the effects |
| STM | Haskell | `IO` inside a transaction (P) | conflict detection and retry (B) |
| Refinement types | Liquid Haskell | predicates such as bounds and ordering (D) | input validation; needs an SMT solver at build time (D) |
| Index types | Dependent ML, ATS | length and bounds facts in linear integer arithmetic (D) | checks you write for unknown input (D) |
| Full dependent types | Idris 2 | any property you can state and prove (B) | input validation; indices are erased (D) |
| Linearity / uniqueness / ownership | Idris 2, ATS, OxCaml, Rust; Haskell (experimental) | reusing a consumed value (P in Haskell and Idris 2; D for ATS, OxCaml) | nothing |
| Types computed from values in the source | TypeScript (P); Haskell type-level strings, Idris 2, Rust macros (B, not tested) | ill-formed embedded programs such as SQL | values known only at run time |
| Totality checking | Idris 2, Liquid Haskell, ATS proofs | missing cases and non-terminating recursion (D) | partial primitives such as `div` (P) |

## The same features in TypeScript 7.1

TypeScript 7.1.2, `--strict --noUncheckedIndexedAccess --noImplicitReturns` (P, `probes/safety/typescript/`). **Yes** = the compiler enforces it. **Partly** = in some cases, or through an encoding. **No** = the guarantee cannot be had in the cases tried. Of 13 rows: 3 Yes, 9 Partly, 1 No.

`as`, `any` and `!` can undercut any row. Only a lint could ban them, and no TypeScript lint was tested.

| Feature | TypeScript | What holds | Where it gives way |
|---|---|---|---|
| Sum types + exhaustive matching | Yes, opt-in per `switch` | a `never` line rejects a forgotten variant (`sum`) | without it, the case silently does nothing (`sum_plain`) |
| Abstract / private / `newtype` | Yes for classes | private constructor and `#field` (`private`) | `as unknown as Positive` compiles, though reading a forged object throws (`private_cast_class`); branded types: `0 as Positive` (`private_cast`) |
| Parametric polymorphism | No | generics type-check | a function body may inspect `T` with `typeof` and invent one with `as T` (`parametric`); computing on literal types does not restrict a body |
| Type classes, higher-kinded types | Partly | explicit dictionaries (`typeclass`); a higher-kind encoding without casts (`hkt_encoded`) | you pass the instance yourself; no direct higher-kind syntax (`hkt_direct`) |
| Row polymorphism | Yes | a generic over `{ name: string }` requires the field and keeps others (`row`) | widening through an optional property changes a field's type (`row_hole`) |
| GADTs | Partly | ill-typed trees rejected; per-constructor `eval` needs no casts (`gadt_build`, `gadt_encoded`) | matching a tag does not refine `T` (`gadt_narrow`) |
| Effect types | Partly | opaque `IO` and `STM` classes are not interchangeable (`effect_opaque`) | a plain function type cannot promise purity (`effect`) |
| STM | Partly | passing an `IO` to `atomically` is rejected (`effect_opaque`) | I/O in a function body inside a transaction compiles (`stm`, `effect_opaque_hole`) |
| Refinement types | Partly | type-level code checks literals, from `-1` (`refine_literal`) to whole SQL statements (`sql/`) | run-time values pass (`refine_runtime`), and a guard that lies is trusted (`refine`) |
| Index types | Partly | every array read is `T \| undefined` (`index_array`); tuple lengths and literal arithmetic (`index_tuple`, `index_length`) | a run-time bounds check proves nothing (`index_check`); `xs[5]!` (`index_bang`) |
| Full dependent types | Partly | types compute from values written in the source: a query string decides the row type and parameters (`sql/`); literal lengths relate (`dependent_literal`); a callback-scoped tag keeps run-time lengths apart (`vec_generic`) | a value known only at run time cannot be analysed (`sql/runtime_string`); matching run-time lengths rests on a trusted guard (`vec_guard`) |
| Linearity | Partly | a program written as literal data is checked, aliases included (`sql/script_alias`); a single method chain cannot read after close (`sql/typestate`) | ordinary code: an alias or a saved value still reads after close (`linear_method_alias`, `sql/typestate_saved`, `linear_direct`) |
| Totality | Partly | missing cases, as for sum types | endless recursion compiles (`totality`) |

### Compile-time SQL

An earlier version of this table said types cannot compute from values. That was wrong for values written in the source: template literal types and recursive conditional types can parse and evaluate them while type-checking.

- [`@codemix/ts-sql`](https://github.com/codemix/ts-sql) (read: README, `Parser.ts`, `Query.ts`) is "a SQL database implemented purely in TypeScript type annotations": `SELECT` with conditions and joins, `INSERT`, `UPDATE`, `DELETE`. It is [listed as abandoned](https://dbdb.io/db/ts-sql) since 2020 (search summary). It was not installed or run.
- [`@kuindji/sql-type-parser`](https://github.com/kuindji/sql-type-parser) and `typed-sql` also check SQL in types (search summary).
- A different technique: [SafeQL](https://docsearch.algolia.com/mcp/docs/repo/ts-safeql/safeql) and [postguard](https://www.npmjs.com/package/postguard) check queries with a real database or the Postgres parser at build time, not in types (search summary).

Two small engines written here (P, `probes/safety/typescript/sql/`):

| Case | Result |
|---|---|
| `eval.ts`: `SELECT ... WHERE` with `=`, `<`, `>` over literal data, no run-time code | the result **rows** are the type; a wrong expected answer does not compile (`eval_ok`, `eval_wrong`) |
| `engine.ts`: query checked in types, run by ordinary code | unknown column or table, wrong comparison type, misspelt keyword and wrong parameters are rejected |
| a query assembled from a `string` variable | rejected: it cannot be analysed (`runtime_string`) |
| `query("..." as never)` | accepted: one cast switches checking off (`cast_escape`) |
| the run-time half of `engine.ts` returning the wrong shape | accepted: nothing ties that code to the types (`lying_engine`) |
| 1000 selected columns / 1100 | checks / `TS2589`. This is the limit of this validator's recursion, not a general TypeScript cap |

What got through in all the TypeScript probes concerns ordinary run-time code and data: aliases (`linear_method_alias`), what a function body does (`parametric`, `effect`), endless recursion (`totality`), casts, and values known only at run time (`sql/runtime_string`).

Two more holes, outside the table:

- Array covariance: a `Cat` pushed into a `Dog[]` compiles and fails with `TypeError` (`variance`).
- Outside data: `JSON.parse` returns `any`, so a wrong document takes whatever type you write (`boundary`; see [Untrusted input](#untrusted-input)).

"Sound or provably correct" typing is a stated [non-goal](https://github.com/microsoft/TypeScript/wiki/TypeScript-Design-Goals) of TypeScript. The [7.1 announcement](https://devblogs.microsoft.com/typescript/announcing-typescript-7-1/) showed no new type-system feature that changes the rows above, though only part of it was read in full. Libraries such as Effect or zod, and `typescript-eslint`, were not tested; a library types the code written through it, but cannot stop plain code next to it.

## Notes per language

**OCaml.** Effect handlers are not checked statically: an unhandled effect raises at run time (P, D). OxCaml, Jane Street's extended compiler, adds modes for locality, uniqueness and data-race freedom (D).

**Haskell.** Non-exhaustive matches need `-Wincomplete-patterns` (on with `-W` or `-Wall`) and `-Werror` to stop a build (D). `LinearTypes` is experimental, and GHC has no dependent function types (D). Liquid Haskell is a separate checker that needs Z3, CVC4 or MathSat (D).

**PureScript.** Strict, with row-typed records. A non-exhaustive match adds a `Partial` constraint that is an error unless you declare it (D). `Effect` is a single type; I found no effect rows on the pages read (D). A Go backend, `psgo` on the `golang` branch of purescript-native, is listed for PureScript 0.14.x; its current maintenance is unconfirmed (D).

**Idris 2.** Quantities are `0` (erased), `1` (used exactly once) or unrestricted (D). Functions must cover all inputs by default; termination is required only under `total` (P). The docs warn not to rely on the totality checker for proofs yet (D). Escape hatches: `partial`, `assert_total`, `assert_smaller` (D), and `believe_me`, which passed an `Int` off as a `String` (P).

**A checker gap in Idris 2 0.8.0.** The prelude declares `div` as `partial` (D), yet a function marked `total` that calls it on `Int` is accepted, `:total` reports it total, and it crashes on a zero divisor (P, `idris/divtotal.idr`). The safe route exists: `Data.Nat.divNatNZ` demands a `NonZero` proof, and a zero divisor is then rejected at compile time (P, `idris/divproof.idr`).

**Dependent ML.** ML syntax plus integer indices, so it needs no new style of programming (D). The solver uses Fourier-Motzkin elimination, rejects nonlinear constraints and is incomplete over integers (D). It became part of ATS, which compiles to C (D).

```sml
(* illustrative, DML style: the index must be inside the array *)
fun first (a) = sub (a, 0)
withtype {n : nat | n > 0} 'a array(n) -> 'a
```

Where DML proves an access safe it drops the bounds check (D). Go would still check unless the generated code used `unsafe` (B).

## Add-on tools: what kind of guarantee each gives

| Tier | Meaning |
|---|---|
| **type** | the compiler; always on |
| **lint** | heuristic, opt-in, can be suppressed; not a proof |
| **library, build check** | a type you choose to use (checks at run time unless noted), or a check on the built binary |
| **verifier** | a proof, but you write specifications and often need a solver |
| **dynamic** | finds bugs only on code paths that actually ran |

| Tool | Tier | What it adds | Tested |
|---|---|---|---|
| Go: `errcheck`, `exhaustive`, `go-check-sumtype`, `exhaustruct`, `gosec` G115, `govet` `nilness` (via golangci-lint) | lint | ignored errors and assertions, missing cases, unset struct fields, lossy conversions, obvious nil | P |
| Go: NilAway | lint | nil flows across functions; its README says it has false positives and misses some panics | D |
| Go: race detector, `goleak` | dynamic | races, leaked goroutines | race detector P, `goleak` D |
| Go: Gobra | verifier | memory safety, data-race freedom, partial correctness on annotated `.gobra` files; needs Z3; calls itself a prototype | D |
| Rust: Clippy `indexing_slicing`, `unwrap_used`, `panic`, `arithmetic_side_effects`, `let_underscore_must_use` | lint | **bans** the construct; all allowed by default. It does not prove your arithmetic safe | P (`panic` lint: default level checked, not exercised) |
| Rust: Miri, loom | dynamic | undefined behaviour, thread interleavings | D |
| Rust: Kani | verifier (model checking) | panics, overflow, assertions; may run out of resources; limited concurrency | D |
| Rust: Verus, Prusti, Creusot | verifier | functional correctness and absence of panics or overflow; Verus is in active development, Prusti a prototype | D |
| Rust: Flux | verifier (refinement types) | predicates in types | D |
| Rust: `no-panic` | build check | fails the build if a function can panic | D |
| Rust: `nutype` | library | validated newtypes; compile-time only for constants | D |
| Haskell: `-Wall -Werror` | type (opt-in flags) | missing cases, discarded results | P |
| Haskell: Liquid Haskell | verifier | totality, termination, bounds, refinements; needs Z3, CVC4 or MathSat | D |
| Haskell: Stan, HLint | lint | code smells; HLint does not know types | D |
| Haskell: `refined`, `linear-base` | library | refinements checked at run time (compile time for literals); linear data types | D |
| OCaml: `-warn-error +a` | type (opt-in flags) | makes missing cases and unused results fatal | P |
| OCaml: Gospel with Cameleer / Ortac | verifier / dynamic | proofs through Why3 / run-time checks from specifications | D |
| OCaml: zanuda | lint | Clippy-like linter ([nemakin/zanuda](https://github.com/nemakin/zanuda)) | search summary |
| PureScript: Whine | lint | configurable rules ([package](https://pursuit.purescript.org/packages/purescript-whine-core)) | search summary |
| Idris 2 | type | proofs and totality are in the language | P |

Not found: a `purescript-refined` library. The OCaml `data-encoding` repository appears to be archived (search summary).

**The installed Go linters lag the language.** golangci-lint 2.12.2 and staticcheck 2026.2.1 cannot read Go 1.27's standard library (P). The Go lint results above are from an import-free module declared `go 1.26`. It still missed nil through a function call, index out of range, addition overflow and divide by zero (P, `probes/safety/golint/`).

## Untrusted input

The same JSON documents, each decoding into `{host, port}` where port is an unsigned 16-bit number that must not be 0 (P, `probes/safety/boundary/`). "Takes" means the bad input was accepted, with the resulting port.

| Input | `encoding/json` | `json/v2` | v2 + reject unknown | Go `*uint16` + hand check, strict | Go validating type, strict | serde `derive` only | serde hardened | TS annotation | TS `unknown` + hand parser |
|---|---|---|---|---|---|---|---|---|---|
| field missing | takes 0 | takes 0 | takes 0 | rejects | **takes 0** | rejects | rejects | takes `undefined` | rejects |
| unknown field | takes | takes | rejects | rejects | rejects | takes | rejects | takes | rejects |
| duplicate key | takes 2 | rejects | rejects | rejects | rejects | rejects | rejects | takes 2 | **takes 2** |
| `PORT` for `port` | takes 7 | takes 0 | rejects | rejects | rejects | rejects | rejects | takes `undefined` | rejects |
| `null` | takes 0 | takes 0 | takes 0 | rejects | rejects | rejects | rejects | takes `null` | rejects |
| port 0 | takes 0 | takes 0 | takes 0 | rejects | rejects | takes 0 | rejects | takes 0 | rejects |
| wrong type | rejects | rejects | rejects | rejects | rejects | rejects | rejects | takes `"x"` | rejects |

- Go can reject all of these: a pointer field, a strict option and an `if`. It is hand-written for each field, and nothing makes you write it.
- A validating type alone is not enough in Go, because a missing field never reaches it.
- A TypeScript annotation checks nothing at run time. A hand-written parser rejects all but the duplicate key, which `JSON.parse` has already resolved.
- serde's hardening is two attributes (`deny_unknown_fields`, `try_from`). Its `Option` fields may still be absent.
- Idris 2 goes one step further: the run-time check returns a proof, and code that builds a `Port` without it does not compile (P, `boundary/idris/`).

This is "parse, don't validate": check once at the edge, keep the result in the type, and let the compiler refuse unchecked values inside.

## What each compile-time rule would require

If our language turned a failure into a compile error, this is the type feature it would take. None of it is decided or built. Probe paths are under `probes/safety/`.

| Failure | The rule | Needs | Shown by | Left at run time |
|---|---|---|---|---|
| nil | no null | sum types | `rust/absent.rs`, `idris/absent.idr` | converting nil values that come from Go |
| missing case | error, always | exhaustiveness checking | `rust/partial.rs`, `purescript/PartialCase.purs` | nothing |
| wrong type | no unchecked casts | a sound type checker | `idris/gadtbad.idr` | nothing |
| ignored error | discarding is explicit | a rule on unused results | `idris/ignored.idr` | nothing |
| index | proof, or an `option` result | indexed types | `idris/index.idr` | one check on untrusted indices |
| divide by zero | non-zero proof | proof arguments | `idris/divproof.idr` | one check on run-time divisors |
| broken invariant | only the checking function can build it | proofs or private constructors | `boundary/idris/skip.idr` | the check itself. Once lowered to Go a zero value exists again: not demonstrated |
| use after close | old value unusable | linear or ownership types | `idris/reuse.idr`, `rust/reuse.rs` | close errors |
| data race | no shared mutation | ownership, or immutability | `rust/race.rs` | hand-written Go |
| non-termination | totality, unless marked | a totality checker | `idris/nonterm.idr` | servers that loop on purpose: deadlines |
| overflow | bounds proofs | index types and a solver | **nothing run here** | other arithmetic: trap or explicit wrap |
| false foreign type | match Go's real signatures | reading them with `go/types` | not demonstrated (B) | panics and zero values from Go |
| deadlock | not prevented (Rust does not either, D) | | | timeouts |
| hostile size or nesting | none | | | decoder limits (B); Go cannot `recover` a stack overflow (P, `../rejected/deeprecover`) |

## Why linearity matters

Rust gets this from ownership: `close(self)` consumes the handle, so `rust/reuse.rs` does not compile while `reuseok.rs` runs (P).

`probes/safety/ocaml/state.ml` puts a file's state in its type, and reading the closed handle does not compile. `reuse.ml` uses the same module, reads the *old* handle after `close`, and runs: `READ AFTER CLOSE` (P). The Haskell and PureScript versions do the same (P). Types that change are not enough; the old value must also become unusable. Idris 2 quantity 1 and Haskell `LinearTypes` reject reading a handle after closing it, while the same program with one use per handle runs (P: `reuse`/`reuseok`, `linear`/`linearok`); ATS linear types and OxCaml uniqueness target the same gap (D).

## Sources

- Type-level SQL: https://github.com/codemix/ts-sql , https://github.com/kuindji/sql-type-parser , https://dbdb.io/db/ts-sql
- Build-time SQL checking: https://docsearch.algolia.com/mcp/docs/repo/ts-safeql/safeql , https://www.npmjs.com/package/postguard
- TypeScript: https://github.com/microsoft/TypeScript/wiki/TypeScript-Design-Goals , https://devblogs.microsoft.com/typescript/announcing-typescript-7-1/
- PureScript prelude: https://github.com/purescript/purescript-prelude (src/Data/EuclideanRing.js, Semiring.js)
- Idris 2 prelude: https://github.com/idris-lang/Idris2/blob/main/libs/prelude/Prelude/Num.idr
- Rust: https://doc.rust-lang.org/book/ , https://doc.rust-lang.org/reference/ , https://doc.rust-lang.org/nomicon/races.html , https://rust-lang.github.io/rust-clippy/ , https://serde.rs/container-attrs.html
- Rust tools: https://github.com/model-checking/kani , /verus-lang/verus , /viperproject/prusti-dev , /creusot-rs/creusot , /flux-rs/flux , /dtolnay/no-panic , /rust-lang/miri , /tokio-rs/loom , /greyblake/nutype
- Go tools: https://github.com/uber-go/nilaway , /nishanths/exhaustive , /alecthomas/go-check-sumtype , /kisielk/errcheck , /GaijinEntertainment/go-exhaustruct , /securego/gosec , /viperproject/gobra , /uber-go/goleak
- json/v2: https://pkg.go.dev/encoding/json/v2
- Haskell and OCaml tools: https://github.com/kowainik/stan , /ndmitchell/hlint , /nikita-volkov/refined , /tweag/linear-base , /ocaml-gospel/gospel , /ocaml-gospel/ortac , /ocaml-gospel/cameleer , /janestreet/ppx_yojson_conv
- Parse, don't validate: https://lexi-lambda.github.io/blog/2019/11/05/parse-don-t-validate/
- GHC: https://downloads.haskell.org/ghc/latest/docs/users_guide/codegens.html , .../using-warnings.html , .../exts/linear_types.html , .../exts/required_type_arguments.html
- Haskell 2010 report: https://www.haskell.org/onlinereport/haskell2010/haskellch6.html
- STM: https://hackage.haskell.org/package/stm/docs/Control-Monad-STM.html
- Liquid Haskell: https://ucsd-progsys.github.io/liquidhaskell/ , .../install/
- PureScript: https://github.com/purescript/documentation (language/, ecosystem/Alternate-backends.md), https://github.com/purescript/purescript-effect , https://github.com/andyarvanitis/purescript-native
- Idris 2: https://idris2.readthedocs.io/en/latest/ (tutorial, multiplicities, theorems, pragmas, FFI)
- OCaml: https://ocaml.org/manual/5.4/effects.html , .../privatetypes.html , .../comp.html , .../gadts-tutorial.html
- OxCaml: https://oxcaml.org/documentation/modes/intro/
- Dependent ML: https://www.cs.bu.edu/~hwxi/atslangweb/MYDATA/DML-jfp07.pdf
- ATS: https://ats-lang.sourceforge.net/
