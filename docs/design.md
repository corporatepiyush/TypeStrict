# Design: TypeScript to Go, ahead of time

Date: 2026-12-26. **Decided:** the source language is TypeScript itself. The transpiler is written in Go.

Tags: **P** = run here (`probes/`). **D** = docs or project pages. **B** = my expectation, not yet tested.

## Decided

It is a **new language**: a strict subset of TypeScript's syntax, with its own types and behaviour. It is not TypeScript, Node or Go. The library in `../lang/prelude/` replaces TypeScript's; see `../lang/README.md`. Whatever `tsc` cannot enforce, the transpiler does.

The sections below are the feasibility research the design rests on. Node appears in them only as something to compare with; it is not the reference.

## 1. Using TypeScript's own checker from Go

| Finding | Tag |
|---|---|
| A Go program started `tsc --api --async` and got diagnostics, types and the syntax tree | P |
| Types arrive as structure: union members, properties, literal values | P |
| The tree is binary; a decoder for what the slice needs is one small file (`slice/ast.go`) | P |
| Types of a type-level result arrive resolved (the SQL engine's rows: `name: string`, `age: number`) | P |
| Source positions count UTF-16 units; treating them as bytes broke on the first emoji | P |
| About 33 µs per type query, measured on a three-line file only | P |
| The compiler has no public Go package: everything is under `internal/` | D |
| A maintainer said a public Go API is planned (July 2026), with no firm date | D |
| Nothing read so far promises that the wire protocol is stable | D |

The other routes into the checker are forking the TypeScript repository, so `internal/` is importable (B), or `go:linkname` shims as some tools do (search summary). Both break on upgrades in their own way.

The slice and the comparisons with Node below assume Node behaviour, with `number` as `float64`; D1 is still open.

## 2. A working slice

`probes/slice/` compiles a discriminated union, a function over it and `console.log` to Go. The output matches Node (P).

- `type Shape = {tag:"circle"; …} | {tag:"square"; …}` becomes a sealed interface and one struct per member.
- For `s.r`, the emitter asks the checker for the **narrowed** type of `s` at that spot, which names the struct to assert.
- A program with type errors, or with `any`, `as` or `!`, is refused.
- Shortcuts: the field name `tag` is hard-coded, and every function returns `number`.
- Anything else stops the compiler. It does not yet cover generics, arrays, closures, classes, exceptions, modules or `async`.

Pipeline: `tsc --api` → decode → subset and safety passes (ours) → intermediate form → Go syntax tree → `go build`.

## 3. Behaving like JavaScript

The same cases in Node and in Go (P, `probes/tsapi/semantics/`, `probes/slice/checks/numbers/`):

| Case | Node | Obvious Go | Careful Go |
|---|---|---|---|
| `7/2` | 3.5 | 3 | same |
| `2**53 + 1` | 9007199254740992 | ...993 | same |
| int32 maximum + 1 | 2147483648 | negative | same |
| length of an emoji | 2 | 4 | same, counting UTF-16 |
| `[10,9,1].sort()` | [1,10,9] | [1,9,10] | same, comparing as text |
| object assigned twice | shared | copied | same, with pointers |
| promise, then next line | next line first | unordered | same, with a task queue |
| object key order | 1,2,b,a | random | not written: needs an ordered map |
| printing `1/0` | Infinity | `+Inf` | not written: needs JavaScript number formatting |

## 4. Closing TypeScript's holes

`safety.md` lists where TypeScript's guarantees give way. Under Node, a lying type yields `undefined` and the program carries on. Go's fixed layouts cannot do that, so every hole must be rejected, or turned into a check in the emitted code.

| Hole (probe under `probes/safety/typescript/`) | Plan | Tag |
|---|---|---|
| `any`, `as`, `!` | reject the syntax. `as const` needs an exception | P (rejected in the slice) |
| `JSON.parse` returns `any` | redeclare **both** forms to return `unknown`; redeclaring one leaves the reviver form returning `any` (`slice/checks/json/`) | P |
| `any` arriving from other declarations | reject values of type `any` | B |
| Switch without `never` (`sum_plain`) | require every union member to be handled | B |
| Array covariance (`variance`) | immutable arrays (D2) | B |
| Optional-property widening (`row_hole`) | our own assignability check | B |
| Guards that lie (`refine`) | ban hand-written guards, or verify their bodies | B |
| `typeof` inside generics (`parametric`) | reject on type parameters | B |
| I/O in "pure" functions, transactions (`effect`, `stm`) | effect analysis of our own | B |
| Aliases after close (`linear_method_alias`) | linearity analysis of our own | B |
| Endless recursion (`totality`) | termination check, opt-in | B |
| Outside data (`boundary`) | generate decoders from types: reject missing, unknown and duplicate fields | B |

These analyses are the real work. TypeScript supplies parsing and types; the guarantees beyond them are ours to build.

## 5. Trusted code and calls into Go

All of this section is B: none of it is built or tested.

- **The strict rules refuse the SQL engine.** Its run-time half uses `as` four times and `!` five times (P). Libraries like it need a place where unchecked code is allowed: a module marked trusted, listed in the build, and reviewed by hand.
- **Go packages** appear as TypeScript declaration files generated from Go signatures, so a declaration cannot drift from the real function. `(T, error)` becomes a result type and nil becomes `T | undefined`.
- **Goroutines and channels** are declared the same way, as library types the transpiler knows. Whether `async` maps onto them depends on D1.
- **Code behind the boundary** is not checked by our rules. Values crossing it are.

## 6. Type-level programs

The checker hands over resolved types. For the SQL engine's `rows` it reported `name: string` and `age: number` (P, `slice/checks/sqlrow/`), so the transpiler need not re-run type-level code. Generic functions whose types depend on literal arguments will need one Go copy per use (B).

## 7. Next milestone

Arrays, records, generics, closures and modules; exhaustive switches; a generated JSON decoder. Each feature lands with a test that compares Go output with Node.

## Prior art

No TypeScript-to-Go compiler turned up. [tsn](https://github.com/typenoon/tsn) compiles a TypeScript subset through C, and [ts-aot](https://ts-aot.dev/) through LLVM (search summaries, not examined).

## Sources

- https://devblogs.microsoft.com/typescript/announcing-typescript-7-1/ (read in part)
- https://github.com/microsoft/typescript-go/discussions/481
- https://pkg.go.dev/github.com/microsoft/TypeScript/tsc
