# Research: ML features and the Go 1.27 target

Date: 2026-12-26. Probes: `probes/` (passing programs, `go run ./check rejected` for expected failures). Confidence tags: **[src]** = checked against a source in the list below this session; **[probe]** = compiled with go1.27.5; untagged = background knowledge, verify before relying on it.

## 1. Standard ML '97 (the baseline)

| Area | Features |
|---|---|
| Core | Hindley–Milner inference, let-polymorphism, value restriction, first-class functions, currying |
| Data | tuples, records (`#label`, `...` in patterns), `datatype`, `withtype`, `abstype`, type abbreviations |
| Patterns | nested, `as`, wildcard, literals; compiler warns on non-exhaustive/redundant |
| Equality | equality types (`''a`), structural `=` |
| Overloading | built-in only (`+`, `<`), defaulting to `int` |
| Control | `exception`, `raise`, `handle`; **procedural:** `while`, `;`, `ref`, `!`, `:=`, arrays |
| Modules | structures, signatures, functors (generative), `:` / `:>` (transparent/opaque), `sharing`, `where type`, `open`, `local`, `include` |
| Library | Basis: Int, IntInf, Word, Real, Char, String, List, ListPair, Vector, Array, slices, TextIO, OS, Time |

Known weaknesses of the Definition (Rossberg's defect list [src]): value-restriction wording that is hard to implement faithfully, unbounded flexible-record resolution, and others. A new dialect should not copy these.

Also missing from SML: type classes, record update, higher-kinded types, or-patterns, guards, a package system.

## 2. Successor ML [src]

Line comments `(*)`; `1_000` and binary literals; record punning, extension, update `{r where b = 1}`; optional leading `|` and trailing `;`; or-patterns; conjunctive patterns; nested matches `pat with pat = exp`; guards `pat if exp`; `do` declarations; simpler `val rec`; stricter value restriction; `withtype` in signatures. MLton exposes these behind flags such as `allowOptBar` and `allowRecordPunExps` [src, from search summary; MLton's own page did not load].

## 3. SML implementations

| Implementation | What to learn from it |
|---|---|
| SML/NJ | or-patterns, vector patterns, `callcc`, higher-order functors, quote/antiquote |
| MLton | whole-program compilation and monomorphisation; MLB build files; clean FFI |
| Poly/ML | threads, IDE protocol |
| MLKit | region inference; also has a JavaScript backend (SMLtoJs) [src] |
| Moscow ML | first-class and higher-order modules |
| Alice ML | first-class packages with dynamic signature checks, concurrency [src]; futures |
| SML# | record polymorphism, direct C calls, typed SQL embedded in the language [src] |

No SML-to-Go compiler turned up in search [src].

## 4. Other ML-family and adjacent languages

| Language | Declarative type features worth taking |
|---|---|
| OCaml | GADTs, polymorphic variants, row-typed objects, first-class modules, labelled/optional args, `private` types, `[@@deriving]`, `let*` operators; effect handlers (5.x), labelled tuples and immutable arrays (5.4), modular explicits (5.5) [src] |
| F# | units of measure, active patterns, computation expressions, anonymous records, type providers [src]; pipelines |
| 1ML | core and modules unified: modules and types are ordinary values, still decidable [src] |
| Koka | row-polymorphic effect types with inference [src] |
| Flix | pure/impure tracking, effect polymorphism, type classes with higher kinds and associated types/effects, first-class Datalog [src] |
| Haskell | type classes, deriving, associated types, rank-n, `newtype` |
| Liquid Haskell, F* | refinement types (SMT-checked predicates on types) |
| Idris, Agda | termination (totality) checking |
| Gleam / Roc / Elm | small surface, `use`/pipelines, structural records and tags, good errors |

Also relevant:

- **Dependent ML** (Xi, Pfenning): ML with integer-indexed types, used to prove array accesses safe; type checking reduces to constraint solving [src].
- **Concurrent ML** (Reppy): SML concurrency where synchronous operations are first-class `event` values composed with `choose` and run with `sync` [src].

Notes on the comparison table you pasted (background knowledge): cubical type theory is Cubical Agda's, not Idris 2's; in Idris 2 totality checking is opt-in by default, not enforced on every function.

## 5. Compiles-to-Go prior art [src]

Borgo (Rust-like, Option/Result), Dingo, Goanna, GALA. All add sum types; Goanna and GALA lower them to sealed types/interfaces with exhaustiveness checks. Recurring pain: Go's zero values make true sum types leaky, and tooling (LSP, source maps) is a large share of the work.

## 6. Go 1.27 facts that shape the design

| Fact | Effect | Evidence |
|---|---|---|
| Methods may declare type parameters | generic helpers can hang off types | [src][probe] |
| Interface methods still cannot be generic | no direct traits with polymorphic methods, no direct rank-n | [probe] `interface method must have no type parameters` |
| No generic function literals | local polymorphic functions must be lifted to top level | [probe] |
| No higher-kinded type parameters | `Functor`-like traits must be specialised away | [probe] |
| Polymorphic recursion rejected | must box as `any` | [probe] `instantiation cycle` |
| No tail-call elimination; 1 GB default stack | 10M-deep recursion ran; 100M crashed, even as a tail call | [probe] |
| `==` on pointers is identity; on interfaces holding funcs it panics | generate structural equality | [probe] |
| Generic type aliases, `iter.Seq`, self-referential constraints | usable for output | [probe] aliases and `iter`; [src] constraints |
| `new(expr)` (1.26) | easy `option`-to-pointer at FFI | [src] |
| Relative `//line` paths now resolve against the containing file's directory | emit source maps accordingly | [src] |
| A parent's `recover` does not see a child goroutine's panic | exceptions must be carried across `spawn` | [probe] |
| `reflect.Select` handles a run-time set of channels | dynamic `select` is possible | [probe] |
| Green Tea GC, cheaper small allocations | favourable for persistent data | [src] |
| `hash/maphash.Hasher` | hook for persistent hash maps | [src] |

No sum types and no pattern matching in the 1.26/1.27 notes [src].

## Sources

- https://go.dev/doc/go1.27
- https://www.cs.bu.edu/~hwxi/atslangweb/MYDATA/DML-jfp07.pdf (search summary only)
- https://web.mit.edu/~firebird/arch/sun4x_59/bin/sml/cml/doc/HTML/cml.html (search summary only)
- https://go.dev/doc/go1.26
- https://github.com/SMLFamily/Successor-ML/wiki/Summary-of-proposed-changes
- https://people.mpi-sws.org/~rossberg/sml-defects.html
- https://smlfamily.github.io/successor-ml/OldSuccessorMLWiki/Disjunctive_patterns.html
- https://mlton.sourceforge.io/SuccessorML (search summary only; direct fetch returned 404)
- https://smlsharp.github.io/en/about/features
- https://www.ps.uni-saarland.de/alice/manual/modules.html
- https://github.com/melsman/mlkit
- https://ocaml.org/releases/5.4.0
- https://ocaml.org/news/platform-2026-05
- https://learn.microsoft.com/dotnet/fsharp/language-reference/
- https://people.mpi-sws.org/~rossberg/1ml/
- https://www.microsoft.com/en-us/research/publication/koka-programming-with-row-polymorphic-effect-types/
- https://pure.au.dk/ws/files/451736920/3656393.pdf
- https://en.wikipedia.org/wiki/Flix_(programming_language)
- https://news.ycombinator.com/item?id=40211891
- https://github.com/MadAppGang/dingo
- https://github.com/goanna-lang/goanna
- https://martianov.dev/pattern-matching-in-go-how-gala-brings-sealed-types-and-exhaustive-matching-to-the-go-ecosystem

## Safety comparison

See `safety.md` for the per-failure comparison and its sources.

## TypeScript type system

See `typescript-types.md`: the types TypeScript can express, its measured limits and safety patterns.
