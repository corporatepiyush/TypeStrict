// A union of unlike values is read by the kind of JSON value it is.
type Id = Int | string;
type R = { id: Id; flag: boolean | "unknown"; all: List<Int | string>; small: Between<1, 5> | string };
const one = schema<Id>();
const rec = schema<R>();
const read = <A>(s: Schema<A>, text: string): string =>
  match(s.decode(untrustedOf(utf8(text))), { ok: (v) => s.encode(v.value), err: (_) => "no" });
export const main: Main = print(
  read(one, "7"),
  read(one, `"x"`),
  read(one, "true"),
  read(rec, `{"id":1,"flag":"unknown","all":[1,"a"],"small":3}`),
  read(rec, `{"id":"k","flag":false,"all":[],"small":"big"}`),
  read(rec, `{"id":1,"flag":"maybe","all":[],"small":3}`),
  read(rec, `{"id":1,"flag":true,"all":[],"small":9}`),
);
