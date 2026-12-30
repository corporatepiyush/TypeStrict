# The optimisation that is expected

The aim: a program written declaratively runs like the Go a careful person would write by hand.
The compiler is where the effort goes; it must have many tricks.

## In the code it writes

- Chains of higher-order functions (`map`, `filter`, `fold`, `find` and the rest) are as fast as,
  or close to, a hand-written loop, by fusion or any other means.
- Values never change in the language, yet updates happen in place wherever no one can tell,
  through records at any depth and across module boundaries.
- A record in a list updated in place is read through a pointer, and only the fields that change
  are written (`bench/jetstream/nbody.ts`: 0.23 s to 0.07 s).
- Every function takes the context first. Operations on numbers, text and other data that follow
  one another are inlined into one expression or loop.
- Go's compiler is simple: it does little with branches, slices and strings. Where that costs,
  write the code out.
- Judge the output by what it does: allocations, escapes, inlining, bounds checks and the binary,
  not only the source.
- Bulk work over data goes to compute kernels written in Go, chosen by the compiler.

## In the compiler and the runtime

- Passes over Go's syntax tree and types, as many as find something, looking for patterns across
  a whole program however large.
- Data-oriented design in the parser, the compiler, the runtime and the generated code: layout,
  hot and cold paths, locality, batching, tables. The list is in
  [data-oriented.md](data-oriented.md).
- Memory: do not allocate; else reuse a dead value; else keep it on the stack; else pool it, by
  size class. Slabs and arenas for things with one lifetime, and our own data structures where a
  standard one costs.
- Parsers, lexers and regular expressions as fast as the research knows how.
- The standard library used at its best, and a part of it replaced where ours is faster. A
  community library is benchmarked before it is added, or its idea is taken.
- Goroutines wherever the work is large enough to pay for them, and nowhere else: measure the
  phase before and after.

## Order of precedence

Speed never restricts what the types can express ([the highest requirement](development.md)): make
it work, by boxing if need be, then measure and specialise. To go faster, the runtime and the
compiler's output may use anything Go has, `unsafe` included, where a test and a measurement
hold it.

## The rule of evidence

1. Profile all the examples, the data structures, the benchmarks and the compiler, and read the
   results together before choosing. Do not fix one program at a time.
2. Make one change. Measure before and after, on an otherwise idle machine, best of several runs,
   and report both numbers. Bytes allocated vary least from run to run.
3. Look for what got worse, not only what got better: slowdowns of our own have passed every test.
4. Keep it only if the gain is measured. What was tried and did not pay, and what has not been
   tried, is in [`issues.md`](../issues.md).

## What it is tried on

16 workloads after JetStream, 46 data structures, the benchmarks in `lang/bench` with their
JavaScript twins, programs that read and write JSON and XML, a document query engine in memory
and on file, an HTTP server, and a PostgreSQL client written from the socket up.
