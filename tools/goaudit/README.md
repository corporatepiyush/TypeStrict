# goaudit

Reads Go programs as typed syntax trees and reports what could be faster or go wrong. It is
its own module, uses only the standard library, and changes nothing.

```bash
go run . -root ../../lang path/to/main.go
```

Whole packages work too: `go run . -root "$(go env GOROOT)/src" strings net/http`. `-check <id>`
reports one check, `-j` sets the goroutines (at most 8), `-stats` prints the time each stage took,
`-graph` prints a structural cross-package call-graph, Tarjan SCC, blast-radius, layout, global-state,
interface-satisfaction, and risk report, `-graph-out <dir>` exports the full partitioned multi-JSON
codebase graph (`index.json`, `packages.json`, `functions.json`, `edges.json`, `types.json`,
`globals.json`, `typestrict.json`), and `-json` emits either findings or `-graph` metrics as JSON.

## How it works

Every program is parsed, type-checked and analysed once, on one goroutine. Then up to eight
goroutines each take a fixed share of the declarations, only read, and print what they find;
their counts are added up when all have finished. Output order therefore varies.

The analysis records parents, uses and writes, builds the call graph, and makes a
control-flow graph of each function, over which passes repeat until nothing changes:
forwards for what may be open, locked, nil or unchecked on some path, backwards for what is
still read later.

Across calls (`calls.go`, `graph.go`): a call is taken to every method that could stand behind an
interface and every function value that can reach the variable called, to build a resolved call
graph with forward/reverse adjacency, static fan-in, multi-source BFS reachability from HTTP
handlers and entrypoints, transitive I/O / SQL / WaitGroup / panic / recover / error-chain facts,
and exact `go/types.Implements` interface satisfaction; and each function gets a summary (what it
closes or keeps of its arguments, which of its own mutexes it takes, whether it can return nil
with no error, what it opens), so that a resource opened or passed on through a helper is still
followed.

There are 302 checks; `-list` prints them. Some (`practices.go`) look for widely repeated advice: finalizers, a collector
switched off, ciphers set up in a loop, a lock held for one addition. `codegraph_checks.go` adds 28 interprocedural concurrency,
handler-reachability, WaitGroup/errgroup, lock-across-I/O/dynamic, `rows.Err`, N+1 SQL, open-redirect, zip-slip, and Go-modernity
checks inspired by `codegraph_go.go` and backed by `go/types` + CFG dataflow. `lessons.go` encodes 12 real bugs and performance
cliffs from TypeStrict's own compiler, Stage-2 refiner, runtime, and 123-program profiling suite (partial struct copies, non-deterministic
map returns, Go evaluation-order hazards between `xs.Items[i]` and `*Owned` calls, misplaced `recover()`, discarded `slices.Delete`
results, `go/ast` generic `IndexExpr`/`IndexListExpr` unwrapping, untyped `Concat`/`Set` method matching, CPU/heap profile ordering,
fat generic effect structs, `iter.Pull` coroutines, one-shot `hmac.New`, and `[]byte(str)` copies into read-only hashes).

**TypeStrict-aware `-graph` & generated-Go auditing (`typestrict.go`, `deepgraph.go`).** When auditing TypeStrict's own packages (`lang/compiler`,
`lang/refine`, `lang/rt`, `lang/tools/dev`) or any TypeStrict-generated Go file (`//ts:contract`), `-graph` / `-graph-out <dir>` automatically appends:
- **Cross-Package Graph & Deep Metrics**: intra-workspace import DAG & cross-package call matrix, Tarjan SCC mutual-recursion cycles, exact reverse transitive blast radius, shortest handler→hazard call chains, unsynchronized mutable globals, struct alignment padding waste & `noscan` eligibility, and unreachable unexported functions.
- **Stage-2 Refinement Pipeline** (`lang/refine`): exact pass execution order extracted from `Source`, helper reachability, AST list mutations, unwired-pass warnings, and per-pass counter keys.
- **Compiler ↔ Refiner ↔ Runtime Contract Diff**: cross-checks every Stage-1 emitted and Stage-2 synthesized `rt.*` symbol against `lang/rt` exports, separating Stage-2 optimization-only kernels and flagging missing runtime symbols.
- **Stage-1 Compiler → Runtime Surface** (`lang/compiler`): per-file complexity and every emitted `rt.*` runtime symbol.
- **Runtime Kernel & Safety Map** (`lang/rt`): subsystem breakdown, `Trap` and `sync.Pool` counts, every audited `unsafe.*` call site, and fat generic struct guards.
- **Tooling Workflow Surface** (`lang/tools/dev`, `tools/goaudit`): CLI subcommands, external subprocess invocations, and file-I/O density.
- **Generated-Go Refinement Scorecard** (`//ts:contract`): parsed `Stage-2 proofs applied`, owned-vs-copying container update ratio, transitive loop-called hotness, ADT type-switches/monads/closures, direct slice vs `List.At` indexing, residual checked `rt.Int` ops, compute kernels used, and top un-refined function hotspots mapped back to `//ts:from` TypeScript lines — backed by 5 `ts` checks (`ts-global-seed-to-mutator`, `ts-checked-int-in-loop`, `ts-unfused-sha256-concat`, `ts-unfused-zipwith-kernel`, `ts-check-in-pure-loop`) gated strictly to TypeStrict-generated Go.

That is how the list grows: a defect that is a pattern of code becomes a check. `-proven` runs the six that have passed on real code.

**The compiler is asked.** Each target is built with `-gcflags=-m=2` and the bounds report, and its
answer replaces guesswork: a literal, closure or boxing it keeps off the heap is not reported, nor a
bounds check it removed or a function it can inline; what it confirms carries its reason, as
`[Go: interface-converted]`. Generic code is left to the tree alone, since the compiler may not
report on it. `-compiler=false` reads source only.

**Judging a check.** `-sample 40` prints that many findings drawn at random (`-seed` chooses which),
each with its code: how often a check is right is counted from these, not estimated.

**Exit status.** 0 nothing found, 1 findings, 2 something could not be audited: an unknown check, a
target that is missing or does not compile. How they do against real fixes is in
[audit-scoreboard.md](../../docs/audit-scoreboard.md). `testdata/cases.go`, `flows.go` and `data.go` hold an example for each
that must fire. The 99 `bug`, `path` and `data` checks also have a correct version they must
stay silent on. The `data` checks (`data.go`) rest on three whole-program facts: which
functions run many times, which fields of a struct each touches through its calls, and how
indexes move in nested loops. They are listed against the practices they look for in
[data-oriented.md](../../docs/data-oriented.md). The `bug` and `path` checks come from staticcheck, go vet, golangci-lint, go-critic, gosec,
"100 Go Mistakes" and Uber's data-race study; the `loop`, `memory`, `dead`, `shape` and
`hazard` groups were written from memory.

A finding is a place to look, not a proven fault. The leak checks follow a second name for what
was opened (`g := f`, assigned once). Three `untrusted-` checks follow what a request says to the
file it chooses, the command it builds and the text of a query, within one function; on the request
handlers of four cloned projects they report nothing, so their precision there is unmeasured.
Not tracked: other aliases, value ranges, function values returned from functions, and anything across packages.

## Allocations that could be one

`-slabs` lists what a loop or a straight run of statements allocates that one block could hold, and
what a turn of a loop allocates through the functions it calls. Branches are followed apart and
the heaviest is taken; a way that ends in a failure is left out; recursion and calls through an
interface or a function value are counted as not followed, since what they allocate is not fixed.

What is on the heap is the compiler's answer, not a pattern in the text. `-profile` orders the list
by what a run allocated, and names the sites it allocated most, slab or not.

A proposal is a place to measure. One block lives as long as its longest-lived part, so things
that die at different times should not share one; a node of a persistent tree is the usual case.

## What to expect of it

On the standard library the largest data checks are `dynamic-call-in-loop`,
`slow-call-in-hot-function` and `allocation-in-hot-function`: places to look, where the source
cannot say whether the cost matters. Much of what the bug checks report there is done on purpose
(`==` on errors, type assertions on errors, contexts kept in structs). Known false alarms:
conditions that imply each other (`nil-on-some-path`), deliberate handling of one error
(`nil-returned-on-failure`), and a closure that calls `cancel`.
