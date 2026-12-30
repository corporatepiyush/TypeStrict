# How TypeStrict is developed

How harsh reviews run is in [reviews.md](reviews.md); what speed is expected is in
[optimisation.md](optimisation.md).

## A change, from start to finish

1. **Understand it.** Ask the toolchain and try the thing itself; search where that does not
   settle it ([deciding](#deciding), [ask the toolchain](#ask-the-go-toolchain-do-not-guess)).
2. **Measure first**, where the change is for speed or memory: find where the time or memory
   goes before choosing what to change ([measure](#measure-before-and-after)).
3. **Make it whole.** A gap seen on the way is closed, not listed; what truly cannot be done is
   said, with why, in [`issues.md`](../issues.md).
4. **Prove it**: a program or example that fails without the change, run at every level.
5. **Carry it through**: guide, reference, these documents, tool headers, the auditor.
6. **Check it**: the gate, and the auditor's own tests, which the gate does not run.
7. **Commit** into the one root commit; push only when asked.

Not to be missed:

- CPU and memory, both, before and after.
- What can be seen of a running program. Speed is not bought by dropping traces, symbols or
  profiles without a way to keep them.
- Every example still passes plain `tsc`.
- What each message says to the person who wrote the program.
- That a command did run: silence is not success.

## The highest requirement: Go is only a tool

This comes before every other rule here, speed included.

- The type system is the product. Whatever it can express, the language runs.
- Nothing has to map onto Go's type system. Where Go has no shape for a type, make one: generate
  types at compile time, use more generics, box, erase to `any`, allocate, or use `unsafe`.
- A program refused, or a feature left out, because of Go is a defect of the compiler.
- The cost of boxing and allocation is dealt with in a later phase, by measuring and specialising.
  It is never a reason to restrict the language.

## What is being built

- A third language. TypeScript is only the surface a person writes, Go only the engine: it is not
  TypeScript, Node or Go, and owes them nothing where a simpler or stricter way exists.
- As much safety as can be had while compiling, and guarantees at run time for what comes from
  outside (network, disk). Declarative, with no procedural syntax.
- Nothing is mutable at the language level. Writing in place is the compiler's choice, made only
  where no one can tell. The same for "parse, don't validate": checked once, at the boundary.
- A feature goes in the highest layer that can carry it: TypeScript types, then the compiler,
  then native Go behind a typed interface.
- What the compiler refuses, it explains: what is wrong, where, and what to write instead.

## Deciding

- Language questions are settled by what Haskell and its extensions, or Idris, do. Where it
  matters, try it in `ghc` or `idris2`.
- Research before assuming, the web included, and go deeper and wider than the first answer. A
  claim is tested or sourced before it is made; try the strongest version of an idea before
  saying it cannot be done.
- Advice from the web is a lead, not a fact: much of it predates the Go in use. Check its date,
  then confirm it on the local toolchain, whose source and `go help` are the reference.
- A question posted to a forum or an issue tracker is published: the owner decides that.
- Look from the user's side, a person or a coding agent: with two features for one purpose, how
  would they choose? Overlap is a defect ([choosing.md](choosing.md)).
- Adding or removing a feature means tracing what depends on it: rules, messages, conversions,
  examples (accepted and refused), the guide, the reference and these documents.
- Take care where a change touches IO, concurrency or goroutines: generated code may mutate, but
  never so that what the syntax promises is dented.

## Working

- A change comes with programs that assert what it does: accepted ones with their output, and
  refused ones with their message. The guide and these documents change with it.
- What is left out, or found and not fixed, goes in [`issues.md`](../issues.md) with its reason.
  Nothing is dropped in silence.
- A claim about the language or the compiler is tested before it is written down.
- Every type and function carries a one-line comment: the technical reason and the use.
- Tools and scripts are written in Go (see below), and have one home: `lang/tools/dev`.

## Checking a change

| What | Command (in `lang/`) |
|---|---|
| Accepted and refused programs, the guide, plain `tsc` | `go run ./tools/dev accept` |
| Every example at every optimisation level, same output | `go run ./tools/dev run` |
| The same under the race detector | `go run ./tools/dev run --race` |
| Random programs sharing lists, with and without in-place updates | `go run ./tools/dev fuzz 300 <seed>` |
| Lexer, rewriting, regular expressions, grammars | `go test ./compiler ./rt -run xxx -fuzz <target>` |
| Applications | `go run ./tools/dev apps` |
| The auditor | `go test -race ./...` in `tools/goaudit` |

Also `go vet`, and `go fix -diff` for newer idioms.

`go test ./compiler` also fails when [reference.md](reference.md) or `TypeStrict.d.ts` is behind
`lang/prelude` (write both again with `-run KeepUp -write-reference`; never edit them by hand), or
when plain `tsc` is not told of something the compiler's types declare.

### Every program must pass plain `tsc`

The compiler rewrites a file before its checker sees it, so passing our tests says nothing about
what an editor shows. `tsconfig.json` at the repository root is that second view, given
[`TypeStrict.d.ts`](../TypeStrict.d.ts) and no other library, and
`go run ./tools/dev accept` runs it (on its own, from the root: `lang/node_modules/.bin/tsc -p tsconfig.json`).
It must report nothing, for every example, benchmark, library and application, and for every
new one.

- `lang/prelude/compiler.d.ts` is what only the compiler is given; `lang/prelude/editor/` is
  what `tsc` is given instead. A change to an integer method or a rewritten form changes both.
- What `tsc` can work out from types it should: patterns, lexer rules, ranges, the shape of a
  `Do` block. `lang/examples/editor/checks.ts` holds each, the refused ones under
  `// @ts-expect-error`. A type-level check must not refuse a valid program: try it inside a
  generic function, on a long input, and with TypeScript 5 as well as 7.
- To `tsc` an integer is a `number` with an optional mark. Mixing an integer with a float only
  the compiler reports.
- A step of a `Do` block is `yield*`, so that `tsc` types what it gives.
- `===` against an object literal is refused by `tsc`; name the value first.

## The auditor (`tools/goaudit`)

A separate tool that reads any Go, ours or not, and reports what could be slower or go wrong: the
checks a senior engineer carries in their head.

- The syntax tree is built once; at most 8 goroutines each take a fixed share, only read it, and
  print. No shared variables and no messages between them; counts are added when all are done.
- It walks the tree and the control flow forwards and backwards, as many times as a check needs.
- Checks come from research and from real fixes in large Go projects, not from memory or from
  this project alone.
- Each has an example it fires on and, for bug, path and data checks, correct code it stays silent
  on. Then run it on code it was not made from and read samples by hand: precision is measured,
  and every group of checks has misfired in ways its examples did not show.

## The corpus

`lang/examples/matrix/` holds programs generated in batches by a reviewer that sees only the guide,
the reference and `TypeStrict.d.ts`, each with the output it worked out on its own. Run them with
optimization off and on:

```sh
go run ./tools/dev run --matrix
```

## Keeping up the pace

- While working, run only what the change touches: `go run ./tools/dev run <name>` or `accept`.
- The full gate is for a change about to be committed. It skips what has not changed since it
  passed, and runs one program per core.
- A defect found becomes a program in `lang/examples/` first, and, where it is a pattern of Go
  code, a check in [the auditor](../tools/goaudit/README.md).

## Before every commit

Until the first working release there is one commit, locally and on the remote: a change is
amended into it, after the gate, and the old one is not kept.

`go run ./tools/dev verify` (from `lang/`) runs the checks from the cheapest to the slowest and stops at the first failure;
nothing is committed unless it passes. `--fast` leaves out the corpus. It first refuses a
repository that tracks what a tool or a run made (output, reports, binaries, scripts that are
not Go), and when everything has passed it removes what it built.

```sh
cd lang && go run ./tools/dev verify
```

## Catching it earlier

- A new form comes with programs it must refuse: one for each safety promise it could break
  (a secret, a function, a marked or sealed type reaching it).
- A refusal's message never shows the checker's codes, Go's spellings or the library's own
  names; `dev accept` and the corpus runner check every refused program for them.
- A reviewer's report is re-run on the current build before it is treated as real, since its copy
  of the compiler may be behind.


## Looking for defects

All from `lang/`; each writes its programs into the folder given, so use a scratch one.

| What is tried | Command |
|---|---|
| Every feature wrapped in every other, output checked | `go run ./tools/dev combine <dir>`, then `go run ./tools/dev triage <dir>` |
| Silly and mangled source: no crash, hang, internal name or Go error | `go run ./tools/dev break <dir>` |
| Each constraint broken by each route a value can take | `go run ./tools/dev contradict <dir>` |
| Each shape of monad used each way, output worked out by a model; each rule of theirs broken | `go run ./tools/dev cases <dir> [rounds]` |

A new defect gets a program in `lang/examples/` before it is closed.

The runner skips a program when nothing that could change its result has changed since it passed: after a compiler change, only the programs whose Go differs are built and run. `--all` (with `run` or `verify`) runs everything; a change to the runtime does so by itself.

The programs that open a local port are in `lang/examples/network/`; `--network` runs them too, where a port may be opened. `.github/workflows/gate.yml` does that on every push.

`go run ./tools/dev clean` (from `lang/`) removes `lang/.build`, and with it the record of what passed. Passing builds are thrown away as they go; only failed ones are kept.

## Ask the Go toolchain, do not guess

What a toolchain can say exactly is not inferred from source, by a person or a tool. A claim about
allocation, bounds or inlining comes with the line of output that shows it.

| To know | Ask |
|---|---|
| whether it is on the heap, and why | `go build -o /dev/null -gcflags=-m=2 <pkg>` |
| whether a bounds check is left | `go build -o /dev/null -gcflags=-d=ssa/check_bce <pkg>` |
| why a function is not inlined | the same `-m=2`: `cannot inline ...: cost N exceeds budget` |
| how much a run allocates, and where | `LANG_STATS=1`, or `LANG_MEMPROFILE=<file>` and `go tool pprof -lines` |
| where the time goes | `LANG_CPUPROFILE=<file>`; `go run ./tools/dev profile`, `inspect`, `measure` |
| whether goroutines race | `-race`, as `go run ./tools/dev run --race` does |
| what is wrong that types allow | `go vet`, then `goaudit`, which takes the compiler's account itself |

A command that printed nothing is checked to have run: `go build` of a package named like a
folder stops before it says anything. Small objects share a block, so the profiler may count two
as one.

## Measure before and after

A change made for speed or memory is measured both ways, CPU and memory, before and after, and is
kept only for what the numbers show. A long chain of allocations may be worth a different design;
the measurement decides that too.

- Build the binary of each side first (`go test -c`), then run the two on a machine doing nothing
  else. A background job changes a timing several times over.
- CPU and peak memory: `/usr/bin/time -l` around the run. Allocations: `-benchmem`.
- To rank what allocates, count every allocation (`-memprofilerate=1`). At the default rate one
  sample stands for many, and a site seen once can look large.
- A list from reading source says where to look, not what it costs.
- The profile ranks allocations; `go build -debug-actiongraph` and `-gcflags=-bench=<file>` say
  where a build's time goes, and `LANG_TIMINGS=1` where the compiler's does.

## Tools are for any Go code

A tool may be written from what was learnt here, and still works on any Go code base: small or
large, plain or tuned, with generics or `//line` directives. It assumes no type, folder or name of
this project, and is tried on the standard library.

Its header says how to run it, with every command, flag and exit status; a test fails when one
is missing. A new check is read on code it was not made from before it is trusted.

## Scripts are written in Go

Every tool, runner and generator in this project is written in Go, temporary ones included: no
Python and no shell scripts. A throwaway script is a Go file in a scratch directory, run with
`go run`.
