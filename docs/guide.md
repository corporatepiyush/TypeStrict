# TypeStrict in one page: which construct answers which question

Each block below is a whole program; `go run ./tools/dev guide` checks that every one compiles. Every method and
function of the library, with its signature, is in [reference.md](reference.md).

## What shape is the data?

Records, tagged unions, and `match`. `_` takes the cases not named; `match(v)` with no arms
starts a chain of nested patterns and guards. A number written as what an arm gives is of the
kind written for the whole value (`const n: Natural = match(...)`), and an `Int` where none is.

```ts
type Shape = { tag: "circle"; r: Int } | { tag: "rect"; w: Int; h: Int } | { tag: "dot" };
const area = (s: Shape): Int => match(s, { circle: (c) => 3 * c.r * c.r, rect: (r) => r.w * r.h, _: () => 0 });
const note = (s: Shape): string => match(s)
  .case({ tag: "circle", r: 0 }, (_) => "empty")
  .when({ tag: "rect" }, (r) => r.w === r.h, (_) => "square")
  .else((_) => "other");
export const main: Main = `${area({ tag: "dot" })} ${note({ tag: "rect", w: 2, h: 2 })}`;
```

A record may hold itself, `type Node = { next: Option<Node>; v: Int }`, as a union may. A tuple,
`const p: [Int, string] = [1, "a"]`, is read by position, `p[0]`; lists are read with `get`.
Unions may be of values (`1 | 2 | 3`, `Int | string`) or of records told apart by any field.

`===` compares any data, all the way down. Values never change: `{ ...base, x: 1 }`, `xs.set(i, v)`
and `dict.set(k, v)` give new ones (updated in place when nothing else can see the old one).
An index a list does not have changes nothing (`set`, `update`, `swap`, `removeAt`), and `insertAt`
puts the item at the nearer end; read with `get`, which says `Option`, where it matters.

A tuple is taken apart by name, matched by position, and read from JSON as an array. A union may be
told apart by a text, boolean or number field, and one union may be made from another.

```ts
type Point = [Int, Int];
type Reply = { ok: true; value: Int } | { ok: false; why: string };
type Shape = { tag: "dot" } | { tag: "line"; n: Int };
type Drawn = Shape | { tag: "none" };
const where = (p: Point): string => match(p).case([0, 0], (_) => "origin").case([0, anything], (_) => "axis").else((_) => "off");
const second = (p: Point): Int => { const [, y] = p; return y; };
const read = (r: Reply): string => r.ok ? r.value.show() : r.why;
export const main: Main = print(where([0, 5]), second([1, 2]), read({ ok: false, why: "no" }), show(list<Drawn>({ tag: "none" }, { tag: "dot" })));
```

A generic function may be passed wherever a function is wanted. A type parameter has the operators
of its bound, `<T extends Int>`; an unbounded one is compared through an `Eq<T>` or ordered through
an `Ord<T>` handed to it.

```ts
const rev = <T>(xs: List<T>): List<T> => xs.reverse();
const below = <T extends Int>(a: T, b: T): boolean => a < b;
export const main: Main = print(show(list(list(1, 2)).map(rev)), below(1, 2));
```

Some rules hold everywhere. A name holds letters, digits, `$` and single underscores. A declaration that
is never used is refused. Only data is compared, ordered or shown: nothing holding a function, a
handle or a secret; a generic function that does one of these to its `T` takes only data for it. A type is declared at the top level. A `field` path is one expression of field
names and tuple positions, `(x) => x.a.b[0]`. There is no `Omit`, `Record` or `Partial`: write the
record. A value a million links deep is compared and shown; recursion of your own that deep, not in
last position, stops the program.

A field deep inside is replaced by its path; a `field` is followed at once by `.set` or `.update`.

```ts
type Order = { buyer: { city: string }; total: Int };
const moved = (o: Order): Order => field(o, (x) => x.buyer.city).set("Pune");
const charged = (o: Order): Order => field(o, (x) => x.total).update((t) => t + 1);
export const main: Main = print(show(charged(moved({ buyer: { city: "Goa" }, total: 1 }))));
```

## Numbers

Write them plainly: `3` is an `Int`, `0.5` a `number`. `+ - * / < <= > >=` work on both;
they do not mix. `%` is for integers; a float's remainder is `a - (a / b).trunc() * b`. Integer overflow stops the program (inside a server's request or connection, only that one); `/` needs a divisor that cannot be zero.
Sizes (`Byte`, `Int32`, `Integer<"u64">`), ranges (`Between<1, 64>`) and `NonZero` are types.

```ts
const each = (total: Int, people: Between<1, 64>): Int => total / people;
const share = (total: Int, people: Int): Option<Int> => people.nonZero().map((n) => total / n);
export const main: Main = `${each(100, 4)} ${share(100, 0).orElse(-1)} ${2.5 * 4.0 < 11.0}`;
```

## What is written, and what order things have

`print` writes text, numbers and booleans as they are, with a space between arguments; `show(x)`
writes any data as the language would. A whole `number` has no point (`2.0` is written `2`); a
float may be written `+Inf`, `NaN` or `1e+21`. Inside `show`, text is quoted and escaped; a record
is `{ b: 1, a: 2 }` with its fields as declared, a case of a union starts with the field that tells
it apart, a tuple or list is `[1, 2]`, a dictionary `{"a": 2}`, bytes `bytes(6869)`.

`sorted`, `unique` and dictionaries order data by itself: records field by field as declared,
cases in the order the union declares them, `none` before `some`, `err` before `ok`, `false`
before `true`, lists item by item then by length, text by its bytes; in a mixed union, numbers
come before text.

`/` on integers drops the fraction, toward zero, and `%` takes the sign of the left side.
`round` takes halves away from zero. `histogram` stops the program unless its low end is below its high end. A constant written without a point is a `number` where one
is expected.

`schema<T>().encode` writes a record's keys in alphabetical order; `decode` reads a `null` as
`none`, and a `DecodeError` names the whole path of what was wrong, `a.b` or `d[1].c`. A top-level
function states its parameter types and its result type. A literal seed that is a pair needs its
type said, `iterate<[Int, Int]>([0, 1], ...)`: written bare, it is read as a list.

## Is this value known to be good?

Give it a type only a check can produce. There is one way to make each kind:

| The value | Make it with |
|---|---|
| passes a test | `newtype<Int, "Even">("Even", (n) => ...)`: `.parse` gives `Option<Refined<Int, "Even">>` |
| is opaque outside its module | `newtype<string, "UserId">("UserId")`: export functions, not the newtype |
| comes from outside (JSON) | `schema<T>().decode(input)`: written from the type, runs the checks of its fields |
| is one piece of text | `regex("(?<year>\\d{4})")`: named groups are typed fields |
| is structured text | a `lexer` for the words, a grammar for the structure |

A regex group is an `Int` only where it is written as digits alone, `\d+` or `[0-9]+`; any other
pattern, such as `[0-2]?\d`, gives text.

```ts
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
type Job = { workers: Between<1, 64>; name: string };
const jobs = schema<Job>();
const date = regex("(?<year>\\d{4})-(?<month>\\d\\d)");
export const main: Main = print(
  even.parse(4).map((e) => e.unwrap()).orElse(0),
  jobs.encode({ workers: between<1, 64>(2).orElse(1), name: "n" }),
  date.parse("2026-12").map((d) => d.year + d.month).orElse(0),
);
```

A lexer takes the longest match, the first rule on a tie (keywords before names). A grammar is
refused while compiling if any input could be read two ways, if it recurses to its left, or if
it repeats something empty; accepted, it parses in linear time and says what it expected.

```ts
const L = lexer({ number: "\\d+", plus: "\\+", open: "\\(", close: "\\)", space: skip(" +") });
const sum: Grammar<Int> = recursive((sum) => chainLeft(
  choice(L.token("number").map((t) => t.text.parseInt().orElse(0)), enclosed(L.token("open"), sum, L.token("close"))),
  L.token("plus").map((_) => (a: Int, b: Int): Int => a + b),
));
export const main: Main = print(match(sum.parse("1 + (2 + 3)"), { ok: (v) => `${v.value}`, err: (e) => e.error.found }));
```

Text is counted in characters. `replace` replaces every occurrence. `slice(from, to)` clamps both
ends to the text, so a negative start is 0 and not counted from the end.

A chain that can stop early (`take`, `takeWhile`, `find`, `any`, `all`) does not work out the items
it does not need, so a trap one of them would have hit does not happen.

## May it be absent, fail, or act?

| It may | Type |
|---|---|
| be absent | `Option<T>`: `some`, `none()`, `.map`, `.orElse` |
| fail | `Result<T, E>`: `ok`, `err` |
| act on the world | `IO<T, E, Effects>`: errors and effects are inferred and shown in the type |
| be a step of a transaction on shared cells | `STM<T>`, run by `atomically` |

`Do(function* () { ... })` sequences any of the four; `yield*` names a step's result. A `yield*` stands where it is sure to run
once, so not in a branch of `?:`; a step whose value is not wanted is `ignore(yield* e)`. Which kind a
block is, its steps say. `main` must have no error left (`.recover`) or be a plain value.

```ts
type Missing = { tag: "missing" };
const find = (n: Int): Result<Int, Missing> => n > 0 ? ok(n) : err({ tag: "missing" });
const both_ = (a: Int, b: Int): Result<Int, Missing> => Do(function* () {
  const x = yield* find(a);
  const y = yield* find(b);
  return x + y;
});
const count = Do(function* () {
  const cell = yield* atomically(ref(0));
  yield* atomically(cell.update((n) => n + 1));
  return yield* atomically(cell.read());
});
export const main: Main = Do(function* () {
  const n = yield* count;
  return yield* print(match(both_(n, 2), { ok: (v) => `${v.value}`, err: () => "missing" }));
});
```

`Result` stops at the first failure. `validate` takes a record of results and gives either the
record of their values or the list of every error, in the order written.

```ts
type Bad = { tag: "empty" } | { tag: "young" };
const named = (s: string): Result<string, Bad> => s === "" ? err({ tag: "empty" }) : ok(s);
const grown = (n: Int): Result<Int, Bad> => n >= 18 ? ok(n) : err({ tag: "young" });
export const main: Main = print(match(validate({ name: named(""), age: grown(3) }), {
  ok: (v) => v.value.name,
  err: (e) => show(e.error),
}));
```

## Your own monads

A kind names a type constructor of the program's own, and the one `Monad` of the kind says how
its steps follow each other. `Do(monad, function* (bind) { ... })` then writes them in order, a step
being `const x = yield* bind(value)`. Code over `<F extends Kind>(m: Monad<F>, ...)` works for it as
for `optionMonad` and `listMonad`.

```ts
type State<A> = { readonly run: (s: Int) => { readonly value: A; readonly next: Int } };
interface StateKind extends OwnKind { readonly out: State<this["arg"]> }
const states: Monad<StateKind> = {
  map: (m, f) => ({ run: (s) => { const r = m.run(s); return { value: f(r.value), next: r.next }; } }),
  pure: (value) => ({ run: (s) => ({ value, next: s }) }),
  andThen: (m, f) => ({ run: (s) => { const r = m.run(s); return f(r.value).run(r.next); } }),
};
const tick: State<Int> = { run: (s) => ({ value: s, next: s + 1 }) };
const two: State<Int> = Do(states, function* (bind) {
  const a = yield* bind(tick);
  const b = yield* bind(tick);
  return a + b;
});
export const main: Main = print(two.run(5).value);
```

A kind has one dictionary, as a type has one instance in Haskell. Its functions are written in
it as arrows. A kind with `map` alone declares a `Functor`.

## Many things at once

| You want | Use |
|---|---|
| one per item of a list, in order | `forEach(items, f)` |
| one per item, at the same time | `parallel(items, f)` |
| two at once | `both(a, b)` |
| several, by name | `together({ user: a, orders: b })` gives `{ user, orders }` |
| tasks you manage | `scoped((s) => ... s.fork(work) ... .join())`: none outlives the scope |
| to pass values between tasks | `channel<T>(size)`, `select` |
| shared state | `ref` and `atomically`; `retry` waits for a change |
| a time limit | `timeout(millis, work)` |

A forked task's error goes to whoever `join`s it. If nobody does, the scope writes it to standard
error when it ends; handle it in the task (`.recover`, `.attempt`) where that is not wanted.

## What more can a type promise?

These are asked for: leave the type out and nothing is promised.

| You want | Write | The compiler then |
|---|---|---|
| a function that always finishes | result `Total<R>` | refuses it unless something gets smaller in every recursive call: a part of a matched value, or `n - 1` after `n <= 0`; it may not call a recursive function that is not `Total`, nor hand one to a function. A function received as a parameter is taken to finish, as Idris takes it |
| a value used exactly once | `Once<T>`, made by `once(x)`, read by `.take()` | counts the uses on every path |
| lengths and sides that fit | `Vec<T, N>`, `vec(a, b)`, `withVec`; `Grid<R, C>`, `gridOf<2, 3>(2, 3, f)` | refuses a zip or product that does not fit |
| a number known to be good | `NonZero`, `Natural`, `Between<1, 7>`, `Finite` | accepts only constants that qualify or values a check gave |

```ts
type Tree = { tag: "leaf" } | { tag: "node"; l: Tree; r: Tree };
const size = (t: Tree): Total<Int> => match(t, { leaf: () => 0, node: (n) => 1 + size(n.l) + size(n.r) });
const sum = (n: Int, acc: Int): Total<Int> => n <= 0 ? acc : sum(n - 1, acc + n);
const read = (t: Once<string>): string => t.take();
export const main: Main = print(size({ tag: "leaf" }), sum(10, 0), read(once("ticket")), vec(1, 2).zip(vec(3, 4)).toList().len());
```

## Does it always hold? What goes here?

`counterexample(property)` tries a property on values made up from the parameter's type, checked
types included: `none()` means it held every time, otherwise a value it failed for. The same
program tries the same values. `hole<T>()` marks code not yet written: compiling stops and says
what type is wanted there and which names are in reach.

```ts
const twice = (xs: List<Int>): boolean => xs.reverse().reverse() === xs;
export const main: Main = print(show(counterexample(twice)), show(counterexample((n: Int) => n < 10)));
```

## Many values?

`List<T>` for a sequence, `Dict<K, V>` for keys in order (`dict(intOrd)`, `dict(textOrd)`, or
your own `Ord`). Chains of `map`, `filter` and `fold` are one loop, named steps included;
`range(a, b)` that is only walked is never built. Over numbers, `sum`, `minimum`, `maximum`,
`mean`, `sorted`, `runningSum`, `zipWith` and `histogram` run as compute kernels. `Stream` is
only for endless sequences (`countFrom`, `iterate`). `Grid<R, C>` is a matrix of floats with its
shape in its type; `Vec<T, N>` a list with its length in its type.

```ts
const xs = range(0, 1000).map((i) => i % 7);
const squares = xs.map((x) => x * x);
export const main: Main = print(xs.sum(), squares.maximum().orElse(0), xs.sorted().take(3).sum(), countFrom(0).map((n) => n * 2).take(3).toList().sum());
```

Recursion is the loop: a call in last position uses no stack.

## The outside world

Files: `reading(path, use)`, `writing`, `appending`, `foldLines`; paths cannot leave the
directory the program runs in. Sockets: `withListener`, `listening`, `connecting`. HTTP:
`serve(port, handler)`, `router(route("GET", "/users/:id", f), ...)`, `get`, `post`,
`withServer`. Also `now`, `sleep`, `environment`, `readLine`, `randomBelow`, and
`programArguments()`, the words after the program's name. Data from outside is `Untrusted`
until a schema has read it; arguments and `environmentText` are text as it is.

A server listens to this machine alone. Whoever runs it can open it to others, as a container
needs: `LANG_LISTEN=0.0.0.0`.

A trap says where it came from: the program's functions on the way, each with its file and
the line it starts on.

## Does it still work?

A test is a value the file exports under a name of its own: a label and a check. `langc test
file.ts` runs those of that file, not of the files it imports, in the order written, says which
failed with both values, and ends with status 1 if any did. Each runs apart, so a trap, too deep a
recursion or a deadlock fails that test alone. `testing` takes an effect, for a check that has to
do something; an error it ends with fails it, and it provides the services it uses, as `main` does.

```ts
import { test, expect, truth, every } from "std/testing";

const area = (side: Int): Int => side * side;

export const squares = test("a square has the area of its side", () => expect(area(3), 9));
export const small = test("and a small one a small area", () => every(truth(area(1) === 1), truth(area(0) === 0)));
```

## Libraries

Imported by name: `std/time` (instants, zones, civil dates), `std/units` (quantities with
dimensions), `std/secrets` (values that cannot be printed), `std/sql` (SQL checked while
compiling, over tables in a JSON file), `std/logic` (unification and Datalog), `std/testing`.

```ts
import { secret } from "std/secrets";
import { instantAt } from "std/time";
export const main: Main = print(secret("token").matches("token"), instantAt(0).iso());
```

## In an editor

[`TypeStrict.d.ts`](../TypeStrict.d.ts) is the whole library for TypeScript; how to use it is at
its top. An editor then types a `regex`'s named groups (`date.parse(s)` has `year: Int`), and
marks a pattern or lexer rule the compiler would refuse, a `Do` block with no `return`, and a
range that does not fit. The compiler checks more.

## Not here

No `null`, `undefined`, `any`, `as`, `let`, `var`, `if`, `switch`, `function`, `throw`, `try`,
loops, classes, exceptions, arrays or list indexing, and no other JavaScript built-in. Writing one
gets an error that says what to write instead:

| Instead of | Write |
|---|---|
| `if` | `condition ? a : b`, `match`, or `match(v).case(...)` |
| `switch` | `match` on a union with a `tag` |
| `function f(x) {}` | `const f = (x: Int): Int => ...` |
| `throw`, `try` | return a `Result`, or `fail(error)` and `.recover` in an `IO` |
| a loop | `map`, `filter`, `fold`, `forEach`, or recursion |
