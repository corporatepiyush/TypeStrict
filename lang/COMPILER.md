# TypeStrict: what the compiler must do

The requirements every change to the compiler is held to.

## The highest requirement

Go is only a tool. Not everything has to map to a Go type; Go is used to extend and conform to the
language's type system, however complex the types are. More allocation, more types generated at
compile time, more generics, boxing and `unsafe` are all acceptable; their cost is dealt with later.
Refusing a program because Go has no shape for it is a defect.

## Shape

- Written in Go, targeting Go 1.27. One program after the parser: it writes Go, and the optimisations work on Go's own syntax tree and types, which is the typed intermediate form.
- Optimisation is where the effort goes. There may be many passes over the intermediate form, repeated until they stop finding anything, and many distinct techniques.
- Share the work in this order: TypeScript types first, then the compiler, then native Go behind a TypeScript interface.
- Use goroutines, in parsing and elsewhere, only where the work is big enough to gain from it. Measure the phase before and after; a phase that does not get faster stays sequential.

## Meaning

- No mutable values in the language. Updating in place is the compiler's choice, made only where it cannot be seen.
- The same for "parse, don't validate": a value is checked once, at the boundary, and its type carries the fact.
- All mutation for network and disk IO is done by the compiler and runtime, in a controlled way.
- A step of a do-block is `yield* e`; a bare `yield` is refused, so that plain `tsc` types every step.
- A whole number is written plainly and takes its type from its place; there are no `int(1)`-style constructors.
- Before adding or removing a feature, trace what depends on it: soundness of every rule that met it, messages, conversions, docs and tests.
- Data-oriented layout where it pays, in the compiler and in what it writes. Measure first (`bench/LAYOUT_AND_LIBRARIES.md`).
- Libraries are benchmarked before they are added, or their idea is used in our own kernels.
- Every type and function carries a one-line comment: the technical reason and what it is for. A family of identical methods shares one.
- Questions of language design are settled by what Haskell and its extensions, or Idris, do, under these rules: nothing fails silently, wrapping only when asked for, what could fail says `Option`.
- Strict types only: no `any`, `null`, `undefined`, procedural syntax. What is not supported is refused.
- Security is checked, not assumed: the generated code imports only what it may.

## Generated code

- Every generated function takes the context first.
- Chains of operations on integers, strings and other data are inlined into one expression or loop.
- Generated code may mutate where nothing can tell: a list or dictionary another name, task or later run of the same `IO` can see is copied first. `examples/run/188`–`190` attack this, and `go run ./tools/dev run --race` runs everything under Go's race detector.
- Naming an intermediate step costs nothing: a list read once by the next statement joins its loop, and a walked range is never built.
- Find optimisation patterns across the whole program, large code bases and module boundaries included.
- Make the best use of Go's standard library; replace a part of it where that is faster.
- Compute kernels are written in Go and exposed directly.

## Errors

- Every refusal says what is wrong, where, and what to write instead.

## Evidence

- Profile generated programs with Go's own tools: time, allocations, escapes, inlining, bounds checks, the binary.
- Read all the profiles together before changing the compiler for speed (`go run ./tools/dev profile` writes a summary under `bench/profiles/`).
- A change made for speed is kept only if measurement shows a gain (`docs/development.md`).
- Every feature gets a program that asserts its output, and the random aliasing test (`go run ./tools/dev fuzz`) runs for any change to ownership.
- The language is made robust and fast before more of Go's APIs are exposed.
