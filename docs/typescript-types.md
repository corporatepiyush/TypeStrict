# TypeScript's type system: what can be built, and how far

A reference for designing the language. Date: 2026-12-26. Checker: TypeScript **7.1.2** (the Go implementation), `--strict`.

**Every `ts` block below is compiled** by `go run ./check types` (from `docs/probes`). A line under `// @ts-expect-error` is one the checker refuses. `Equal<A, B>` and `Expect<T>` are test helpers supplied by that command. Claims marked *(read)* or *(search summary)* come from other people's work and were not run here.

Contents: [1 Basic](#1-basic-types) · [2 Composite](#2-composite-types) · [3 Operators](#3-type-operators) · [4 Computation](#4-computation-in-types) · [5 Safety patterns](#5-safety-patterns) · [6 Limits](#6-limits-measured) · [7 What types cannot do](#7-what-types-cannot-do) · [8 For our language](#8-for-our-language) · [9 Sources](#9-projects-and-sources)

## 1. Basic types

| Type | Meaning |
|---|---|
| `string number boolean bigint symbol` | primitives |
| `"a"`, `42`, `true`, `10n` | literal types: exactly that value |
| `unique symbol` | a type no other value has |
| `never` | no values; what is left after every case is handled |
| `unknown` | any value, unusable until narrowed |
| `any` | switches checking off |
| `void`, `undefined`, `null` | absence |
| `object`, `{}` | non-primitive; "anything but null and undefined" |

```ts
const method: "GET" | "POST" = "GET";
const id: unique symbol = Symbol();
const other: unique symbol = Symbol();
// @ts-expect-error two unique symbols never match
const same: typeof id = other;
const u: unknown = 1;
// @ts-expect-error unknown must be narrowed first
u.toFixed();
if (typeof u === "number") u.toFixed();
```

## 2. Composite types

### Objects

```ts
type User = {
  readonly id: number;
  name: string;
  nick?: string;                          // optional
  [header: `x-${string}`]: string;        // index signature over a key pattern
};
const u: User = { id: 1, name: "ada", "x-team": "core" };
// @ts-expect-error readonly
u.id = 2;
// @ts-expect-error excess property in a literal
const v: { a: number } = { a: 1, b: 2 };
```

### Tuples

```ts
type Point = [x: number, y?: number, ...tags: string[]];     // labelled, optional, rest
type Concat<A extends unknown[], B extends unknown[]> = [...A, ...B];
type Head<T> = T extends [infer H, ...unknown[]] ? H : never;
type Last<T> = T extends [...unknown[], infer L] ? L : never;
type _1 = Expect<Equal<Concat<[1, 2], [3]>, [1, 2, 3]>>;
type _2 = Expect<Equal<[Head<[1, 2, 3]>, Last<[1, 2, 3]>], [1, 3]>>;
const p: Point = [1];
// @ts-expect-error no element at index 1 of a one-element tuple
const q: string = (["a"] as [string])[1];
```

### Unions, discriminated unions, intersections

```ts
type Shape = { kind: "circle"; r: number } | { kind: "square"; side: number };
function area(s: Shape): number {
  switch (s.kind) {
    case "circle": return 3 * s.r * s.r;
    case "square": return s.side * s.side;
  }
}
type Both = { a: 1 } & { b: 2 };
const both: Both = { a: 1, b: 2 };
type Clash = { t: "a" } & { t: "b" };
type _1 = Expect<Equal<Clash, never>>;        // conflicting tags collapse
```

### Functions

```ts
declare function read(path: string): string;
declare function oneOf<const T extends readonly string[]>(xs: T): T[number];   // keep literals
const m = oneOf(["a", "b"]);
type _1 = Expect<Equal<typeof m, "a" | "b">>;

declare function same<T extends string>(a: T, b: NoInfer<T>): void;           // only `a` decides T
// @ts-expect-error "b" is not "a"
same("a", "b");

declare function len(x: string): number;                                     // overloads
declare function len(x: unknown[]): number;

function isText(x: unknown): x is string { return typeof x === "string"; }    // predicate
function mustText(x: unknown): asserts x is string { if (!isText(x)) throw new Error(); }
```

### Classes, interfaces, variance

```ts
class Positive {
  readonly #n: number;                                  // private at compile and run time
  private constructor(n: number) { this.#n = n; }
  static make(n: number) { return n > 0 ? new Positive(n) : undefined; }
  get value() { return this.#n; }
}
// @ts-expect-error the constructor is private
new Positive(-1);

interface Source<out T> { get: () => T }               // covariant
interface Sink<in T> { put: (x: T) => void }           // contravariant
interface Cell<in out T> { get: () => T; put: (x: T) => void }  // invariant
declare const cell: Cell<"a">;
// @ts-expect-error invariant
const wide: Cell<string> = cell;

interface Loose { put(x: "a"): void }                  // METHOD syntax
declare const loose: Loose;
const unsound: { put(x: string): void } = loose;       // accepted: methods are bivariant
```

Declaration merging (two `interface` blocks with one name combine) lets a later file add members or overloads to an earlier type.

## 3. Type operators

### `keyof`, `typeof`, indexed access

```ts
const config = { port: 80, host: "a" } as const;
type Config = typeof config;
type Key = keyof Config;
type Port = Config["port"];
type _1 = Expect<Equal<Key, "port" | "host">>;
type _2 = Expect<Equal<Port, 80>>;
```

### Mapped types

```ts
type Getters<T> = { [K in keyof T as `get${Capitalize<K & string>}`]: () => T[K] };   // rename keys
type Mutable<T> = { -readonly [K in keyof T]-?: T[K] };                              // remove modifiers
type OnlyType<T, V> = { [K in keyof T as T[K] extends V ? K : never]: T[K] };        // filter keys
type _1 = Expect<Equal<Getters<{ name: string }>, { getName: () => string }>>;
type _2 = Expect<Equal<Mutable<{ readonly a?: 1 }>, { a: 1 }>>;
type _3 = Expect<Equal<OnlyType<{ a: 1; b: "x" }, number>, { a: 1 }>>;
```

### Conditional types, `infer`, distributivity

```ts
type Each<T> = T extends unknown ? T[] : never;          // distributes over a union
type Whole<T> = [T] extends [unknown] ? T[] : never;     // brackets stop it
type _1 = Expect<Equal<Each<1 | 2>, 1[] | 2[]>>;
type _2 = Expect<Equal<Whole<1 | 2>, (1 | 2)[]>>;
type ToNumber<S> = S extends `${infer N extends number}` ? N : never;   // constrained infer
type _3 = Expect<Equal<ToNumber<"42">, 42>>;
type Return<F> = F extends (...a: never[]) => infer R ? R : never;
type _4 = Expect<Equal<Return<() => boolean>, boolean>>;
```

### Template literal types

```ts
type Side = "top" | "bottom";
type Css = `margin-${Side}` | `padding-${Side}`;
type _1 = Expect<Equal<Css, "margin-top" | "margin-bottom" | "padding-top" | "padding-bottom">>;
type _2 = Expect<Equal<[Uppercase<"ab">, Capitalize<"ab">], ["AB", "Ab"]>>;
type Split<S extends string, D extends string> = S extends `${infer H}${D}${infer T}` ? [H, ...Split<T, D>] : [S];
type _3 = Expect<Equal<Split<"a.b.c", ".">, ["a", "b", "c"]>>;
```

### Recursive types

```ts
type Json = null | boolean | number | string | Json[] | { [k: string]: Json };
type DeepReadonly<T> = T extends object ? { readonly [K in keyof T]: DeepReadonly<T[K]> } : T;
type Paths<T> = T extends object ? { [K in keyof T & string]: K | `${K}.${Paths<T[K]>}` }[keyof T & string] : never;
type _1 = Expect<Equal<Paths<{ a: { b: 1; c: 2 }; d: 3 }>, "a" | "a.b" | "a.c" | "d">>;
```

## 4. Computation in types

The type checker is a small functional language: conditional types are `if`, `infer` is pattern matching, recursion is looping, tuples and strings are data.

### Arithmetic with tuple lengths (small numbers)

```ts
type Tup<N extends number, A extends 0[] = []> = A["length"] extends N ? A : Tup<N, [...A, 0]>;
type Add<A extends number, B extends number> = [...Tup<A>, ...Tup<B>]["length"];
type Sub<A extends number, B extends number> = Tup<A> extends [...Tup<B>, ...infer R] ? R["length"] : never;
type Mul<A extends number, B extends number, R extends 0[] = [], I extends 0[] = []> =
  I["length"] extends B ? R["length"] : Mul<A, B, [...R, ...Tup<A>], [...I, 0]>;
type _ = Expect<Equal<[Add<30, 12>, Sub<50, 8>, Mul<6, 7>], [42, 42, 42]>>;
```

### Arithmetic on digit strings (any size)

```ts
type Digit = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9";
type N = { "0": []; "1": [0]; "2": [0,0]; "3": [0,0,0]; "4": [0,0,0,0]; "5": [0,0,0,0,0];
  "6": [0,0,0,0,0,0]; "7": [0,0,0,0,0,0,0]; "8": [0,0,0,0,0,0,0,0]; "9": [0,0,0,0,0,0,0,0,0] };
type Rev<S extends string, A extends string = ""> = S extends `${infer H}${infer T}` ? Rev<T, `${H}${A}`> : A;
type Split<S extends number> = `${S}` extends `1${infer U extends Digit}` ? [1, U] : [0, `${S}`];
type AddRev<A extends string, B extends string, C extends 0 | 1 = 0, Out extends string = ""> =
  A extends `${infer AH extends Digit}${infer AT}`
    ? B extends `${infer BH extends Digit}${infer BT}`
      ? Split<[...N[AH], ...N[BH], ...(C extends 1 ? [0] : [])]["length"] & number> extends [infer C2 extends 0 | 1, infer D extends string]
        ? AddRev<AT, BT, C2, `${D}${Out}`> : never
      : AddRev<A, "0", C, Out>
    : B extends "" ? (C extends 1 ? `1${Out}` : Out) : AddRev<"0", B, C, Out>;
type BigAdd<A extends string, B extends string> = AddRev<Rev<A>, Rev<B>>;
type _ = Expect<Equal<BigAdd<"999999999999999999999", "1">, "1000000000000000000000">>;
```

### A JSON parser

```ts
type Ws = " " | "\n" | "\t";
type Trim<S> = S extends `${Ws}${infer R}` ? Trim<R> : S;
type Flat<T> = { [K in keyof T]: T[K] };
type Num<S, A extends string = ""> =
  S extends `${infer C extends "0"|"1"|"2"|"3"|"4"|"5"|"6"|"7"|"8"|"9"}${infer R}` ? Num<R, `${A}${C}`>
  : A extends `${infer V extends number}` ? [V, S] : never;
type Value<S> =
  Trim<S> extends `"${infer V}"${infer R}` ? [V, R]
  : Trim<S> extends `true${infer R}` ? [true, R]
  : Trim<S> extends `false${infer R}` ? [false, R]
  : Trim<S> extends `null${infer R}` ? [null, R]
  : Trim<S> extends `[${infer R}` ? List<Trim<R>>
  : Trim<S> extends `{${infer R}` ? Obj<Trim<R>>
  : Num<Trim<S>>;
type List<S, A extends unknown[] = []> =
  S extends `]${infer R}` ? [A, R]
  : Value<S> extends [infer V, infer R]
    ? Trim<R> extends `,${infer R2}` ? List<Trim<R2>, [...A, V]> : Trim<R> extends `]${infer R3}` ? [[...A, V], R3] : never
    : never;
type Obj<S, A = {}> =
  S extends `}${infer R}` ? [Flat<A>, R]
  : S extends `"${infer K}"${infer R}`
    ? Trim<R> extends `:${infer R2}`
      ? Value<R2> extends [infer V, infer R3]
        ? Trim<R3> extends `,${infer R4}` ? Obj<Trim<R4>, A & { [P in K]: V }>
        : Trim<R3> extends `}${infer R5}` ? [Flat<A & { [P in K]: V }>, R5] : never
        : never
      : never
    : never;
type Parse<S> = Value<S> extends [infer V, infer R] ? (Trim<R> extends "" ? V : never) : never;
type _ = Expect<Equal<Parse<'{"a": [1, true, "x"], "b": null}'>, { a: [1, true, "x"]; b: null }>>;
```

### An interpreter

```ts
type Tup<N extends number, A extends 0[] = []> = A["length"] extends N ? A : Tup<N, [...A, 0]>;
type Step<T, S extends number[]> =
  T extends `${infer V extends number}` ? [...S, V]
  : S extends [...infer Rest extends number[], infer A extends number, infer B extends number]
    ? T extends "+" ? [...Rest, [...Tup<A>, ...Tup<B>]["length"] & number]
    : T extends "max" ? [...Rest, Tup<A> extends [...Tup<B>, ...unknown[]] ? A : B]
    : never : never;
type Run<P extends string, S extends number[] = []> =
  P extends `${infer T} ${infer Rest}` ? Run<Rest, Step<T, S>> : Step<P, S> extends [infer R] ? R : never;
type _ = Expect<Equal<Run<"3 4 + 10 max 2 +">, 12>>;       // a stack language, run by the checker
```

### Sorting

```ts
type Tup<N extends number, A extends 0[] = []> = A["length"] extends N ? A : Tup<N, [...A, 0]>;
type Le<A extends number, B extends number> = Tup<B> extends [...Tup<A>, ...unknown[]] ? true : false;
type Insert<X extends number, S extends number[]> =
  S extends [infer H extends number, ...infer R extends number[]]
    ? Le<X, H> extends true ? [X, ...S] : [H, ...Insert<X, R>] : [X];
type Sort<A extends number[]> =
  A extends [infer H extends number, ...infer R extends number[]] ? Insert<H, Sort<R>> : [];
type _ = Expect<Equal<Sort<[5, 2, 9, 1]>, [1, 2, 5, 9]>>;
```

### Working with unions

```ts
type IsNever<T> = [T] extends [never] ? true : false;
type IsAny<T> = 0 extends 1 & T ? true : false;
type ToIntersection<U> = (U extends unknown ? (x: U) => 0 : never) extends (x: infer I) => 0 ? I : never;
type LastOf<U> = ToIntersection<U extends unknown ? () => U : never> extends () => infer L ? L : never;
type ToTuple<U> = IsNever<U> extends true ? [] : [...ToTuple<Exclude<U, LastOf<U>>>, LastOf<U>];
type IsUnion<T> = [T] extends [ToIntersection<T>] ? false : true;
type _1 = Expect<Equal<ToTuple<"a" | "b">["length"], 2>>;   // order is not guaranteed
type _2 = Expect<Equal<[IsAny<any>, IsNever<never>, IsUnion<1 | 2>, IsUnion<1>], [true, true, true, false]>>;
```

### Higher-kinded types (type functions as values)

This is the encoding HOTScript uses: an interface reads its argument through `this`.

```ts
interface Fn { readonly arg: unknown; readonly out: unknown }
type Apply<F extends Fn, A> = (F & { readonly arg: A })["out"];
interface Box<T> { value: T }
interface Boxed extends Fn { readonly out: Box<this["arg"]> }   // `this` cannot sit inside `{ ... }`
interface Upper extends Fn { readonly out: Uppercase<this["arg"] & string> }
type Map<F extends Fn, T extends unknown[]> = { [K in keyof T]: Apply<F, T[K]> };
type _1 = Expect<Equal<Map<Upper, ["a", "b"]>, ["A", "B"]>>;
type _2 = Expect<Equal<Apply<Boxed, 1>, Box<1>>>;
```

## 5. Safety patterns

### 5.1 Your own compile errors

Returning `never` gives the useless message "not assignable to never". An intersection with a named error type prints your text.

```ts
interface CompileError<M extends string> { readonly compileError: M }
type LenCmp<A extends string, B extends string> =
  A extends `${string}${infer AR}` ? (B extends `${string}${infer BR}` ? LenCmp<AR, BR> : "gt") : B extends "" ? "eq" : "lt";
type DigitGt<A extends string, B extends string> = "0123456789" extends `${string}${B}${string}${A}${string}` ? true : false;
type LexGt<A extends string, B extends string> =
  A extends `${infer AH}${infer AT}` ? (B extends `${infer BH}${infer BT}` ? (AH extends BH ? LexGt<AT, BT> : DigitGt<AH, BH>) : false) : false;
type Gt<A extends string, B extends string> =
  LenCmp<A, B> extends "gt" ? true : LenCmp<A, B> extends "lt" ? false : LexGt<A, B>;
type Int8<N extends number> =
  number extends N ? CompileError<"int8 needs a literal">
  : `${N}` extends `-${infer D}` ? (Gt<D, "128"> extends true ? CompileError<"below -128"> : unknown)
  : Gt<`${N}`, "127"> extends true ? CompileError<"above 127"> : unknown;
declare function int8<N extends number>(n: N & Int8<N>): void;
int8(127);
int8(-128);
// @ts-expect-error above 127
int8(128);
// @ts-expect-error below -128
int8(-129);
declare const n: number;
// @ts-expect-error not a literal
int8(n);
```

### 5.2 Names that cannot collide: `unique symbol` as a brand

```ts
declare const brand: unique symbol;
interface Refined<K extends symbol> { readonly [brand]: (k: K) => K; readonly value: number }
declare function refinement<K extends symbol>(key: K, holds: (n: number) => boolean): (n: number) => Refined<K> | undefined;
const adultKey: unique symbol = Symbol();
const evenKey: unique symbol = Symbol();
const adult = refinement(adultKey, (n) => n >= 18);
const even = refinement(evenKey, (n) => n % 2 === 0);
declare function serve(a: Refined<typeof adultKey>): void;
// @ts-expect-error an "even" number is not an "adult"
serve(even(4)!);
```

If a module exports `adult` but not `adultKey`, no other module can define a weaker check under the same type. Module privacy does that, not the symbol alone.

### 5.3 Unit algebra

Exponents are computed, so `m/s × s` reduces to `m`.

```ts
type Next = { "-3": -2; "-2": -1; "-1": 0; "0": 1; "1": 2; "2": 3 };
type Prev = { "-2": -3; "-1": -2; "0": -1; "1": 0; "2": 1; "3": 2 };
type Neg = { "-3": 3; "-2": 2; "-1": 1; "0": 0; "1": -1; "2": -2; "3": -3 };
type At<T, K> = K extends keyof T ? T[K] : never;
type Plus<A extends number, B extends number> =
  B extends 0 ? A : `${B}` extends `-${string}` ? Plus<At<Prev, `${A}`>, At<Next, `${B}`>> : Plus<At<Next, `${A}`>, At<Prev, `${B}`>>;
type Exp<D, K> = K extends keyof D ? D[K] & number : 0;
type Times<A, B> = { [K in keyof A | keyof B as Plus<Exp<A, K>, Exp<B, K>> extends 0 ? never : K]: Plus<Exp<A, K>, Exp<B, K>> };
type Inverse<A> = { [K in keyof A]: At<Neg, `${A[K] & number}`> };
interface Q<D> {
  readonly dim: (d: D) => D;
  plus(other: Q<D>): Q<D>;
  times<E>(other: Q<E>): Q<Times<D, E>>;
  per<E>(other: Q<E>): Q<Times<D, Inverse<E>>>;
}
declare const metres: Q<{ m: 1 }>;
declare const seconds: Q<{ s: 1 }>;
const speed = metres.per(seconds);
const back: Q<{ m: 1 }> = speed.times(seconds);
// @ts-expect-error speed is not a length
metres.plus(speed);
```

### 5.4 Protocols and linear-style rules, tracked in the type

The permission to use a resource lives in the **program's type**, not in the handle.

```ts
interface CompileError<M extends string> { readonly compileError: M }
type ToI<U> = (U extends unknown ? (x: U) => 0 : never) extends (x: infer I) => 0 ? I : never;
type One<K extends string> =
  string extends K ? CompileError<"the name must be a literal">
  : [K] extends [ToI<K>] ? unknown : CompileError<"one name at a time">;
interface Files<Open extends string> {
  readonly state: (open: Open) => Open;                 // invariant
  open<K extends string>(name: K & One<K> & (K extends Open ? CompileError<"already open"> : unknown)): Files<Open | K>;
  read<K extends Open>(name: K): Files<Open>;
  close<K extends Open>(name: K & One<K>): Files<Exclude<Open, K>>;
}
declare const start: Files<never>;
declare function run(program: Files<never>): void;       // nothing may be left open

run(start.open("a").read("a").close("a"));
// @ts-expect-error read after close
start.open("a").close("a").read("a");
// @ts-expect-error closed twice
start.open("a").close("a").close("a");
// @ts-expect-error left open
run(start.open("a"));
declare const either: "a" | "b";
// @ts-expect-error closing "one of two" must not count as closing both
start.open("a").open("b").close(either);
declare const dynamic: string;
// @ts-expect-error a run-time name would unlock everything
start.open(dynamic);
```

Reusing an earlier value (`const a = start.open("f"); a.close("f"); a.read("f")`) is accepted, and is harmless **here**: `a` only describes a program, and nothing runs until `run`. It is not harmless for objects that act when a method is called. The last two refusals are needed; without them the rule is unsound.

### 5.5 Session types: both ends of a conversation

```ts
type Send<T, N> = { send: T; next: N };
type Recv<T, N> = { recv: T; next: N };
type Dual<P> = P extends Send<infer T, infer N> ? Recv<T, Dual<N>> : P extends Recv<infer T, infer N> ? Send<T, Dual<N>> : "end";
type Chan<P> =
  P extends Send<infer T, infer N> ? { send: (value: T) => Chan<N> }
  : P extends Recv<infer T, infer N> ? { recv: () => [T, Chan<N>] }
  : { close: () => "closed" };
type Client = Send<string, Recv<number, "end">>;
declare const client: Chan<Client>;
declare const server: Chan<Dual<Client>>;
const [length] = client.send("hello").recv();
const [text, reply] = server.recv();
reply.send(text.length).close();
// @ts-expect-error the server must receive first
server.send(1);
```

### 5.6 Values that cannot leave a scope

A type parameter invented for the callback cannot appear in its result.

```ts
declare const scope: unique symbol;
interface File<S> { readonly [scope]: (s: S) => S; readonly read: () => string }
declare function withFile<A>(use: <S>(file: File<S>) => A): A;
const text: string = withFile((f) => f.read());
// @ts-expect-error the handle would escape
withFile((f) => f).read();
```

### 5.7 Every combination handled

```ts
type Light = "red" | "amber" | "green";
type Table = { [K in `${Light}>${Light}`]: boolean };
// @ts-expect-error eight of the nine transitions are missing
const t: Table = { "red>green": true };
```

### 5.8 Typed mini-languages: routes, format strings, SQL

```ts
type Params<S> = S extends `${string}:${infer P}/${infer R}` ? P | Params<`/${R}`> : S extends `${string}:${infer P}` ? P : never;
declare function route<S extends string>(path: S, handle: (p: Record<Params<S>, string>) => void): void;
route("/users/:id/posts/:post", (p) => {
  p.id; p.post;
  // @ts-expect-error no such parameter
  p.nope;
});

type Args<F> = F extends `${string}%${infer K}${infer R}` ? (K extends "s" ? [string, ...Args<R>] : K extends "d" ? [number, ...Args<R>] : Args<R>) : [];
declare function format<F extends string>(f: F, ...args: Args<F>): string;
format("%s is %d", "ada", 36);
// @ts-expect-error the second argument must be a number
format("%s is %d", "ada", "36");
```

SQL works the same way, including evaluating a query over literal data so the result **rows** are a type: see `probes/safety/typescript/sql/`.

## 6. Limits (measured)

`go run ./check typelimits <tsc>` from `probes/`, TypeScript 7.1.2. A limit depends on the shape of the type; these are for the simplest shapes.

| What | Largest that works | Beyond it |
|---|---|---|
| Recursion that is **not** in tail position | 48 levels | `TS5114` "appear infinitely circular" |
| Tail-recursive conditional type | 999 steps | `TS2589` "excessively deep" |
| Tuple length | 9,999 | `TS2799` |
| Template literal union | 99,856 members (316×316) works | 100,489 fails, `TS2590` |
| Recursion through an object property | 5,000 levels tried, no error | lazy: only expanded when looked at |
| Distributed union | 60,000 members tried, no error | |
| Work in one statement | 47.6 million instantiations tried, no error, 67 s | time and memory |

The old TypeScript pull requests describe depth limits of 100 and 1,000 *(read)*. The 5,000,000 instantiation cap often quoted did not appear in the shape tested.

### Going past them

- **Tail position with an accumulator:** 48 levels becomes 999.
- **Take several items per step:** `${infer A}${infer B}...${infer Rest}`.
- **Restart the counter (trampoline):** a bounded inner loop returns a continuation, an outer tail loop resumes it.

```ts
type X10<S extends string> = `${S}${S}${S}${S}${S}${S}${S}${S}${S}${S}`;
type Long = X10<X10<X10<"aaaaa">>>;                      // 5,000 characters
type Chunk<S extends string, N extends 0[], I extends 0[] = []> =
  I["length"] extends 500 ? { more: S; n: N }
  : S extends `a${infer R}` ? Chunk<R, [...N, 0], [...I, 0]> : { done: N["length"] };
type Drive<X> = X extends { more: infer S extends string; n: infer N extends 0[] } ? Drive<Chunk<S, N>> : X extends { done: infer D } ? D : never;
type _ = Expect<Equal<Drive<Chunk<Long, []>>, 5000>>;    // five times the tail limit
```

- **Divide and conquer:** split the input in halves, so depth grows with its logarithm.
- **Lookup tables** instead of counting, as for digits above.
- **Mapped types over tuples** do a whole row set in one step, which is how ts-sql runs `WHERE` *(read)*.

## 7. What types cannot do

```ts
declare const brand: unique symbol;
type Positive = number & { readonly [brand]: true };
const forged = -1 as Positive;                           // 1. a cast overrides any proof
const loose: any = "x";
const n: number = loose;                                 // 2. any passes everything
function spin(k: number): number { return spin(k); }     // 3. no termination check
const pure: (x: number) => number = (x) => { console.log(x); return x; };   // 4. bodies may do anything
class Animal { a = 1 }
class Dog extends Animal { bark() {} }
const dogs: Dog[] = [];
const animals: Animal[] = dogs;                          // 5. mutable arrays are covariant
declare const input: string;
type Upper = Uppercase<typeof input>;                    // 6. run-time values are just `string`
type _ = Expect<Equal<Upper, Uppercase<string>>>;
```

Also: two names for one mutable object are not tracked, and there is no soundness goal *(read: TypeScript Design Goals, non-goal 3)*.

## 8. For our language

With `noLib`, `any`, casts and mutation banned by our checker, several holes in section 7 are closed, and features compose into guarantees that no single feature gives. What the prelude now does, and what it took:

### 8.1 Do-notation from generators

`yield*` collects the yielded types of every step into one union, so errors and effects are inferred. A conditional type splits the union again. This works with no standard library once `Symbol.iterator`, `Iterator` and `Generator` are declared.

```ts
interface Step<E> { readonly fails: () => E }
interface Task<A, E> { [Symbol.iterator](): Generator<Step<E>, A, unknown> }
type Errors<Y> = Y extends Step<infer E> ? E : never;
declare function block<Y extends Step<unknown>, A>(body: () => Generator<Y, A, unknown>): Task<A, Errors<Y>>;
declare const read: Task<string, "missing">;
declare const parse: (s: string) => Task<number, "bad">;
const both = block(function* () {
  const text = yield* read;
  return yield* parse(text);
});
type _ = Expect<Equal<typeof both, Task<number, "missing" | "bad">>>;
```

### 8.2 "Nothing escapes" without region types

A generic callback `<S>(handle: H<S>) => R` (section 5.6) only stops the handle when `R` is inferred from somewhere else; when the result is a program that *used* the handle, inference absorbs or loses `S`. What works: the handle is usable only through effects, so require the result to be plain data. The walk must split unions **before** its cycle test, and compare visited types by identity (an invariant box), not by assignability.

```ts
interface Same<in out T> { readonly same: (t: T) => T }
interface Work<A> { run(): A }
type Leak<T, Seen = never> = T extends unknown ? One<T, Seen> : never;
type One<T, Seen> =
  Same<T> extends Seen ? never
  : T extends string | number ? never
  : T extends Work<unknown> ? true
  : T extends (...a: never) => infer R ? Leak<R, Seen | Same<T>>
  : {} extends T ? true
  : keyof T extends infer K ? K extends keyof T ? Leak<T[K], Seen | Same<T>> : never : never;
type Tree = { readonly leaf: string } | { readonly left: Tree; readonly right: Tree };
type _1 = Expect<Equal<Leak<Tree>, never>>;
type _2 = Expect<Equal<Leak<{ later: () => Work<string> }>, true>>;
type _3 = Expect<Equal<Leak<{}>, true>>;          // `{}` could be hiding anything
```

An opaque library type that holds a closure (a route and its handler) must be listed as a leak; marking it "holds nothing" was a hole.

### 8.3 Refusing a call with a message, when the type is inferred from another argument

Intersect the check with an argument that is *not* the source of inference, hold inference off it with `NoInfer`, and treat "not inferred yet" as fine: the checker tests the other arguments once before it has typed the callback.

```ts
interface CompileError<M extends string> { readonly compileError: M }
type Plain<A> = unknown extends A ? unknown : A extends Function ? CompileError<"a function cannot leave"> : unknown;
declare function scope<A>(name: string & Plain<NoInfer<A>>, use: (n: number) => A): A;
scope("ok", (n) => n + 1);
// @ts-expect-error a function cannot leave
scope("no", (n) => () => n);
```

### 8.4 A fact that becomes other facts

A conditional type inside an intersection turns a range into the existing proofs, so nothing else needs to know about ranges. (`prelude/numbers.d.ts` compares the bounds as digit strings, so any size works.)

```ts
declare const nonZero: unique symbol;
type NonZero = number & { readonly [nonZero]: true };
type Between<Lo extends number, Hi extends number> =
  number & { readonly range?: [Lo, Hi] } & (`${Lo}` extends `-${string}` | "0" ? unknown : NonZero);
declare function divide(a: number, b: NonZero): number;
declare const workers: Between<1, 64>;
declare const maybe: Between<0, 64>;
divide(10, workers);
// @ts-expect-error zero is in range
divide(10, maybe);
```

### 8.5 Exhaustiveness over nested patterns

Keep the *values not yet handled* as a type and subtract each pattern from it. Subtracting a record pattern gives one remainder per field: the same record with that field narrowed to what the field's pattern missed. It needs no cycle test, because it recurses only as deep as the pattern. The remainder is itself the example to show in the error. (`prelude/choose.d.ts`)

```ts
type Rest<T, P> = T extends unknown
  ? P extends string | number | boolean ? (T extends P ? never : T)
  : false extends { [K in keyof P]: K extends keyof T ? [Hit<T[K], P[K]>] extends [never] ? false : true : false }[keyof P] ? T
  : { [K in keyof P]: K extends keyof T ? [Rest<T[K], P[K]>] extends [never] ? never : { [J in keyof T]: J extends K ? Rest<T[K], P[K]> : T[J] } : never }[keyof P]
  : never;
type Hit<T, P> = T extends P ? T : P extends T ? P : never;
type Pair = { x: boolean; y: boolean };
type Left = Rest<Rest<Pair, { x: true }>, { y: true }>;
type _ = Expect<Equal<Left, { x: false; y: false }>>;
```

Do not derive the *pattern* type from the value type: on recursive data it expands forever.

### 8.6 Two traps that silently switch a check off

**An empty `interface Function {}`** (needed under `noLib`) makes every object assignable to it, and anything assignable to `Function` may be called, giving `any`. Give it a member.

```ts
interface Lockbox { readonly [key: string]: never }
declare const n: { readonly value: 1 };
// @ts-expect-error not callable, because the real `Function` has members
n();
```

**`NoInfer` around a type argument stops a union from being split.** `Leak<NoInfer<A>>` saw only the members a union's cases share, so tagged unions, `Option` and `Result` passed the walk. Put `NoInfer` around the whole check: `NoInfer<Confined<A, E>>`.

Not yet used: protocols and linear rules tracked in an indexed state type (5.4, 5.5); private `unique symbol` keys for refinements (5.2).

## 9. Projects and sources

| Project | What it computes in types | How it was checked |
|---|---|---|
| [ts-sql](https://github.com/codemix/ts-sql) | SQL over a database that is a type: SELECT, inner JOIN, INSERT, UPDATE, DELETE. Numbers are a 0–256 lookup table; failures are silent `never` | read: parser, evaluator, AST |
| [HOTScript](https://github.com/gvergnaud/hotscript) | higher-order functions over types | read: core |
| [ArkType](https://github.com/arktypeio/arktype) | parses validator strings such as `"number > 0"`, with string error types | read: string parser |
| [meta-typing](https://github.com/ronami/meta-typing) | sorting, N-Queens, maze solving | read: in part |
| [type-fest](https://github.com/sindresorhus/type-fest) | exact equality, integer ranges (−998 to 999), deep utilities | read: in part |
| [type-challenges](https://github.com/type-challenges/type-challenges) | graded puzzles up to JSON and query-string parsing | read: in part |
| [DOOM in types](https://socket.dev/blog/typescript-types-running-doom) | a WebAssembly interpreter in types; first frame after 12 days, 177 TB of types, with a patched compiler | search summary |

- https://github.com/microsoft/TypeScript/pull/45025 and https://github.com/microsoft/TypeScript/pull/45711 (depth limits)
- https://github.com/microsoft/TypeScript/wiki/TypeScript-Design-Goals

To rerun, from `docs/probes`: `go run ./check types`, `go run ./check typelimits <tsc> --slow`, and `typelimits/nolib.ts` with `--noLib`.

## 9. Where `tsc` lets a program through, and what closes it

Each of these was a program our library accepted and should not have. All have a refusal test in `lang/examples/reject/`.

| Looseness | What got through | Closed by |
|---|---|---|
| A method's parameters are checked both ways, even under `strictFunctionTypes` | a `Service` needing `NonZero` passed off as one taking `Int`, then given zero | `in out` on the interface (or a function-typed property) |
| Inside a generic function, `(F & { arg: A })["out"]` is compared through its constraint | `Apply<F, Int>` returned as `Apply<F, NonZero>` | a conditional type per kind, which is deferred and compared by `A` |
| An explicit type argument may be a union or a wide type | `vec<[Int, Int] \| [Int]>`, `vec<Int[]>`: a length that proved nothing | refuse unless the length is one literal |
| A check intersected with a rest parameter is also used when inference fails | "length unknown" reported instead of "rows differ" | `NoInfer`, or move the check to the result type |
| An alias of a marker type loses the name | `type T<R> = Total<R>` silently unchecked | the compiler allows `Total` only where it checks it |

Two signature shapes that came out of the session types:

- `value: NoInfer<T>` when the protocol, not the value at hand, decides the type.
- `<R, A = R>(result: R & NoInfer<A>)` when the expected type should decide and the value only if nothing else does. It keeps a literal such as `{ tag: "c" }` a member of its union.

