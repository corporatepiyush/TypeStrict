# What the written Go says about its source

`langc build` writes one Go file. A Go type cannot say that a value never changes, that a function
acts on nothing or that an `Int` lies between 1 and 64, so the compiler writes those as directive
comments, `//ts:...`, above the declarations they are about. A program that reads the file with
`go/parser` (with `parser.ParseComments`) has them without using anything else from this project.

## For the whole file

They stand above `package main`.

| Directive | Meaning |
|---|---|
| `contract N` | the version of this page; a reader refuses one it does not know |
| `promise immutable` | no value changes: a write in the file is to memory no other value can reach |
| `promise pure` | a declaration marked `pure` acts on nothing; its result depends on its arguments alone, though it may stop the program |
| `promise traps` | integer overflow, division by zero and an `at` out of reach stop the program |
| `promise sealed` | an interface with an `is<Name>` method is a union; all its cases are in the file, so a switch over them is complete |
| `promise shared` | goroutines may share any value |
| `declared <source>` | a type of the source that no Go type stands for (a newtype, an alias, a conditional type), so that the signatures below can be read |

## For a declaration

| Directive | On | Meaning |
|---|---|---|
| `from LINE` | any | the line of the source |
| `type <source type>` | function, constant | its full type in the source language: ranges, checked types, units, errors and effects included |
| `pure` | function, constant | neither it nor its value acts: it is not an `IO` or an `STM` |
| `erased A B` | function, union | these type parameters are `any` in Go; the source type says what they are |
| `declared <source>` | type | the declaration as written |
| `sum FIELD value=GoName ...` | union interface | the field that tells the cases apart, and which struct is which case |
| `case Union value` | case struct | which case of which union |
| `boxed: ...` | record | it holds itself, so it is a pointer to a struct not written after it is made |
| `made <what>` | helper | the compiler wrote it for itself; it is pure |

## What a later pass may rely on

A rewrite of the file keeps the program's meaning if it keeps, for every input, the same output,
the same effects in the same order, and a stop wherever there was one. Within that:

- a `pure` call may be moved, shared, repeated or run on another goroutine, as long as a call that
  would have stopped the program still does, and in an order that reports the same trap;
- a value may be copied, shared or held in another layout, since no one can see it change;
- a switch over a sealed interface needs no default.
