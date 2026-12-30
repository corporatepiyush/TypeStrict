// The size of a narrow integer and the bounds of a range are checked when the value is read
// from outside. Cases told apart by a number are read by that number.
type Box<T> = { v: T };
type R = { b: Byte; f: Int32 };
type N = { n: 0; a: Int } | { n: 1 };
const whole = schema<R>();
const plain = schema<Box<Int>>();
const ranged = schema<Box<Box<Between<1, 5>>>>();
const told = schema<N>();
const read = <A>(s: Schema<A>, text: string): string =>
  match(s.decode(untrustedOf(utf8(text))), { ok: (v) => s.encode(v.value), err: (_) => "no" });
const good = `{"b":255,"f":-5}`;
export const main: Main = print(
  read(whole, good),
  read(whole, good.replace(`255`, `256`)),
  read(whole, good.replace(`-5`, `3000000000`)),
  read(plain, `{"v":9}`),
  read(ranged, `{"v":{"v":9}}`),
  read(told, `{"n":0,"a":4}`),
  read(told, `{"n":1}`),
  read(told, `{"n":2}`),
);
