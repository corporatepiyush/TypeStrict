// What a marked type promises is checked when the value is read from outside, and a property
// over a marked type is tried only with values the mark allows.
type Box<T> = { v: T };
type R = { a: NonZero; c: Natural; d: NonEmptyList<Int>; e: Positive };
const whole = schema<R>();
const plain = schema<Box<Int>>();
const marked = schema<Box<NonZero>>();
const many = schema<NonEmptyList<NonZero>>();
const read = <A>(s: Schema<A>, text: string): string =>
  match(s.decode(untrustedOf(utf8(text))), { ok: (v) => s.encode(v.value), err: (_) => "no" });
const good = `{"a":1,"c":0,"d":[1],"e":1}`;
const found = counterexample((n: NonZero) => 100 / n !== 0);
export const main: Main = print(
  read(whole, good),
  read(whole, good.replace(`"a":1`, `"a":0`)),
  read(whole, good.replace(`"c":0`, `"c":-1`)),
  read(whole, good.replace(`[1]`, `[]`)),
  read(whole, good.replace(`"e":1`, `"e":0`)),
  read(plain, `{"v":0}`),
  read(marked, `{"v":0}`),
  read(many, `[0]`),
  match(found, { some: (s) => (s.value > 100 || s.value < -100 ? "false beyond a hundred" : "?"), none: () => "held" }),
);
