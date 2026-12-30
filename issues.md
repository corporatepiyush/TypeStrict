# Open items

What is not done, or done only in part, and what was set aside, each with its reason.
An item is removed only when it is done and measured.

## Open

| # | Item | State |
|---|---|---|
| 2 | A true black-box review | the reviewer is kept from the source by instruction only; it needs a sandbox |
| 3 | Practices from `docs/performance.md` | monomorphise hot generics; batched record allocation; string interning; columns; one string per record; memoisation |
| 5 | Data-oriented design in generated code | no hot/cold or columnar layout; dictionary and grammar nodes are pointer structures |
| 6 | Fused lexer and grammar (flap) | not started |
| 10 | Audit checks taken from real fixes | 4 new checks kept of the 20 asked; of 20 checks measured on unmined code 6 pass (`docs/audit-scoreboard.md`). The other 200 or so are unmeasured; failing checks are marked, not deleted |
| 11 | Auditor: aliases, value ranges, untrusted input, generics, cross-package | second names of an opened resource, and request text reaching files, commands and queries, are followed within one function; the rest is not started |
| 13 | Custom data structures where the standard ones cost (dictionaries, lists of records, syntax nodes, logic terms) | not started |
| 17 | Audit patterns from GitHub issues as well as commits | only commit messages read |
| D40 | `show` and `===` of a self-holding value about a million deep stop with the stack-depth message | open |
| D19 | Termination is checked only where asked, with `Total<R>`, and only for a part of a matched value or `n - 1` after `n <= 0` | partial |
| D23 | No calling Go packages from a program (declarations generated from Go signatures, trusted modules): never built | not started |
| D24 | JetStream: 20 workloads written, not most of the suite | open |
| D35 | `fannkuch` takes 1.6 times as long as Node at size 9 and 3.3 at size 11. About four allocations a permutation: `rotate` makes a list and the 8-byte append counter every joined list gets, needed or not, and `flips` copies its list once a call. The state record is passed by value | partial |
| D36 | The 63 programs that open a local port (16 examples and 47 of the corpus) are set aside in `lang/examples/network`: they are checked for acceptance, not built or run, so the gate does not test HTTP or sockets. To restore, move them back to `examples/run` and, the `b17_` ones, to `examples/matrix/17` | open |
| D28 | Overlapping features: where two cover the same need, make the one with more compile-time guarantees the default. First count what each change would reject, from compiler output over every existing program, and get agreement before changing. Candidates, none measured: plain recursion and `Total<R>`; `.at(i)` and `.get(i)`; a `_` arm and naming every case; `ignore(...)`; the three ways to make a distinct type; the two forms of `match`; spread and `field`; `derive` and built-in `===`, `sorted`, `show` | queued |
| 18 | More Go APIs (TLS, UDP, Unix sockets) | after the performance work |
| D41 | A trap names each function and the line it starts on, not the line that failed | open |
| D44 | Recursion through a monad's steps uses the stack: a loop written as a recursive `Do` over a state monad runs to about a million turns, and crashes with a message at ten million. Haskell's does not | open |
| D43 | A monad made of functions, such as a state monad, allocates its closures on every run: five for a three-step block, about 57 ns. One made of records costs about 3 ns a block and allocates nothing. Removing the closures needs a pass that inlines a dictionary's functions into its `Do` | open |
| D42 | A monad step cannot stand inside an expression (`(yield* bind(x)) + 1`), and a kind takes one argument | open |
| — | Never reviewed in depth: `lang/refine/tool`, `lang/lib/mongo.ts`, `bench/jetstream`, most of the prelude. Reviewed since: the integer types (against exact arithmetic), the JSON and HTTP libraries |  |

## Set aside on purpose

| Item | Why |
|---|---|
| `const v: Shape = yield* pure({ tag: "c" })` | TypeScript does not carry a written type through `yield*`, so plain `tsc` refuses it, and what the compiler accepts it must. Write `pure<Shape>(...)`. A number is carried, since plain `tsc` takes it |
| A schema for an option of an option | JSON has one `null`, so `some(none())` and `none()` would be written alike and could not be told apart when read |
| Plain `tsc` refusing all the compiler refuses | it refuses 104 of the 185 rejected examples. The rest need more than types: operators (`tsc` has no overloading, so an integer mixes with a float and a `/` by zero passes), syntax such as `let` and `as`, a literal in a type annotation, linear use, termination, grammar ambiguity. `show` of a secret is left out too: checking it broke `show` in generic functions |
| Removing provably unneeded overflow checks | measured, no gain |
| Dropping the unused context argument | measured, no gain in run time, 1–3% slower to compile |
| Pooling values the program can still reach | a later user would overwrite them |
| `match` on an integer tag | measured: a tag fetched by method is 1.7 to 2.4 times slower than the type switch; a stored tag would need a different layout for sum types |
| Comparing compiler types as interned values | it does not appear in the compile profile |
| Arenas in the compiler | measured on `docstore`: turning collection off altogether saves about 2% over the setting it has |
| Smaller syntax nodes and interned types in the compiler | narrowing the 96-byte node would take under 5 MB off what an imported program's compile allocates, for casts at 556 uses; printing types to compare them is 0.04% of allocations |
| Building a file's next tree in the blocks of the last | measured: no faster, peak memory 81 to 96 MB, since each rewriting round lengthens the file |
| Reading the runtime library's types beside the first stage | measured: 3% less time for 10 MB more peak memory |
| Dictionary nodes as one array of entries in place of three slices | one allocation fewer a node, but the search would stride over values; not tried |
| `RemoveOwned` walks the tree twice; `entries` boxes | the first walk is what spares a copy when the key is absent; `entries` serves only the reflective comparison |
| Logic terms are boxed | boxing is how a term holds any shape; the binding trie was the measured cost and is fixed |
| Hand-written Go for more branches, slices and strings | what showed in profiles is done (numbers into builders, one-byte slicing, tag checks); nothing else shows |
| Goroutines in the compiler | measured on `docstore`: the compiler takes 0.5 s and `go build` 1.0 s, of which compiling the one package is 0.76 s on all cores already; the checker is one process asked in order |
| Slabs for tree nodes built by a program (interpreter benchmark) | 131,000 allocations in a 23 ms run that never collects: construction is a small part of it |
| Direct-coded lexers | lexing is about 11% of the grammar benchmark, so a few percent at most |
| Merging the read into a persistent `set` | the path copy is nearly all of it; only the in-place form is merged |
| Compiler: `scope` copies the names in sight, a written type is parsed on each use, text is converted from UTF-16 again | profiled on `docstore`: `scope` 2% of allocation, conversions 5%, the rest under 1% each |
| Compiler: `parts`, `sourceOf`, the second `syntax` pass, `internalName`, `record` lookup, `mayCopyAt`, `readThrough`, `joinSteps`, `totals`, `initialised`, grammar analysis maps | none shows in the CPU or allocation profile of the largest programs |
| Second stage: print, parse and check after each pass that changes something (about 7 ms each on `docstore`) | it is what stops a wrong pass from reaching the program; keeping it |
| `query` reads and parses its database file on every call | a cache keyed by file time and size can serve a stale answer; wrong is worse than slow |
| A socket sets a deadline and a cancel callback for each read and write | not measured; expected small beside the network call, so measure under a load test first |
| `println` and `show` box their arguments; a file write is one system call; output is buffered at 4 KiB | the cost of one printing signature, of a write that is done when it returns, and of output that is seen promptly |
| `NewChannel` makes four objects | one of the four could be folded in; small against what a channel is used for |
| `mergeSorted` allocates for its tasks; `Result` carries value, error and flag side by side | the allocations grow with the logarithm of the length; a narrower `Result` needs another representation |
| The schema decoder reads a nested value once per level of the schema | the depth is the type's, two or three in practice; streaming would change every schema's reader |
| `else` after return, alias copies, immediately called closures, functions too big to inline in generated Go | left to the Go compiler; never measured, so open if a profile shows it |
| `apps/notes` builds a reply by joining a list and then joining it to the body | the program's own code; the compiler does what it says |
| Dropping unused functions of imported modules | tried: compiling `docstore` got slower (120 to 133 ms) since 3 of 139 functions were unused |
