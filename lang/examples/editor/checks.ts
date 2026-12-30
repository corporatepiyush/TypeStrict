// What plain `tsc`, and so an editor, works out from types alone. Not compiled: `tsc` checks it
// with every other program, and a `@ts-expect-error` that no longer fails is itself an error.

type Same<A, B> = (<T>() => T extends A ? 1 : 2) extends (<T>() => T extends B ? 1 : 2) ? true : false;
export const is = <T extends true>(): Unit => unit;
type F<R> = R extends Regex<infer T> ? T : never;
const date = regex("(?<year>\\d{4})-(?<month>\\d\\d)");
const mail = regex("(?<name>[\\w.]+)@(?<host>\\w+)\\.(?<domain>\\w+)");
const version = regex("v(?<major>\\d+)\\.(?<minor>-?\\d+)");
const option = regex("--(?<name>[a-z]+)(=(?<value>.*))?");
const log = regex("(?<method>GET|POST) (?<millis>[0-9]+)ms( (?<tail>\\d))?|(?<other>x)");
const odd = regex("a{,3}[]a-z]+\\Q(*\\E");
export const t = list(
  is<Same<F<typeof date>, { readonly year: Int; readonly month: Int }>>(),
  is<Same<F<typeof mail>, { readonly name: string; readonly host: string; readonly domain: string }>>(),
  is<Same<F<typeof version>, { readonly major: Int; readonly minor: string }>>(),
  is<Same<F<typeof option>, { readonly name: string; readonly value: Option<string> }>>(),
  is<Same<F<typeof log>, { readonly method: Option<string>; readonly millis: Option<Int>; readonly tail: Option<Int>; readonly other: Option<string> }>>(),
  is<Same<F<typeof odd>, {}>>(),
);
export const wide = (a: Between<1, 60>, b: Between<1, 60>): Between<2, 120> => a.plus(b);
export const kept = (a: Between<0, 100>): Between<0, 200> => a.within<0, 200>();
export const inIO = <T>(io: IO<T, never>): IO<T, never> => Do(function* () { const x = yield* io; return x; });
export const inResult = <T, E>(r: Result<T, E>): Result<T, E> => Do(function* () { const x = yield* r; return x; });
export const inOption = <T>(o: Option<T>): Option<T> => Do(function* () { const x = yield* o; return x; });
export const inSTM = <T>(s: STM<T>): STM<T> => Do(function* () { const x = yield* s; return x; });
export const cases = (s: { tag: "a" } | { tag: "b" }): string => match(s, { a: () => "a", _: () => "z" });

// ---- refused ----
// @ts-expect-error
export const b0 = regex("(?<year>\\d+)").parse("1").map((d) => d.day);
// @ts-expect-error
export const b1 = regex("(a)\\1");
// @ts-expect-error
export const b2 = regex("\\Q(?<a>x)");
// @ts-expect-error
export const b3 = regex("(?<a>x)+");
// @ts-expect-error
export const b4 = regex("((?<a>x),)*");
// @ts-expect-error
export const b5 = regex("a(?=b)");
// @ts-expect-error
export const b6 = regex("(a");
// @ts-expect-error
export const b7 = regex("(?<a>x)(?<a>y)");
// @ts-expect-error
export const b8 = regex("*a");
// @ts-expect-error
export const b9 = regex("[a");
// @ts-expect-error
export const b10 = lexer({ n: "^a" });
// @ts-expect-error
export const b11 = lexer({ n: "a+?" });
// @ts-expect-error
export const b12 = lexer({ n: "a", s: skip(" *") });
// @ts-expect-error
export const b13 = lexer({ n: "a|" });
// @ts-expect-error
export const b14 = (s: string) => regex(s);
// @ts-expect-error
export const b15 = (s: { tag: "a" } | { tag: "b" }) => match(s, { c: () => 1, _: () => 2 });
// @ts-expect-error
export const b16 = (a: Between<1, 60>): Between<2, 119> => a.plus(a);
// @ts-expect-error
export const b17 = (a: Between<0, 100>): Between<0, 99> => a.within<0, 99>();
// @ts-expect-error: a block ends with `return`
export const w: IO<Int> = Do(function* () { yield* print("a"); });
// @ts-expect-error: a step is `yield*`
export const y: IO<Unit, never, "console"> = Do(function* () { yield print("a"); return unit; });
// @ts-expect-error: an absent step among effects
export const o: IO<Unit, never, "console"> = Do(function* () { const n = yield* some(1); yield* print(n.show()); return unit; });
