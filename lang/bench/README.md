# Workloads and data structures

Every program here is a test: its output is asserted (`.out`) by `go run ./tools/dev run`, through both compiler stages, and the `.out` came from a JavaScript twin that does not share its code.

| Folder | What |
|---|---|
| `jetstream/` | 20 workloads after JetStream 3.0 and classic benchmark programs, written from their descriptions, not copied from their sources |
| `structures/` | 46 data structures, each driven by a seeded workload |
| `apps/` | larger programs: JSON, XML, a document store in memory and on file |
| `LAYOUT_AND_LIBRARIES.md` | data layouts and libraries that were measured, and what was decided |
| `b*.ts` | micro-benchmarks, run by `go run ./tools/dev measure` |

`go run ./tools/dev profile` and `endtoend` write `profiles/` and `endtoend.md`. They describe one
machine on one day, so they are not kept in the repository.

```sh
go run ./tools/dev bench
```
```sh
go run ./tools/dev inspect
```

`bench` compiles each program (both stages), runs it and its twin, checks the output against `.out` and prints the best of seven timings; `PROFILE=dir` keeps CPU profiles, `--record` rewrites the `.out` files from the JavaScript. `inspect` then reports allocations, garbage collections, and what Go's compiler says about the generated code (escapes, functions it would not inline, bounds checks); `DETAIL=1` lists the sites.

## Reading the ratios

They compare wall-clock time with Node, start-up included, on one machine. For the workloads the twin is the same algorithm in idiomatic JavaScript. For most structures it is a **naive model** (a sorted array, a `Map`), chosen to be obviously right, so there a ratio says little about speed.

The probabilistic sketches assert their guarantees (no false negatives, error within bounds) against exact answers rather than exact estimates. `RStarTree` leaves out the R*-tree's forced reinsertion.
