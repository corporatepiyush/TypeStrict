// Unions of values that have no tag: matched against constants, compared and shown.
type V = Int | string;
type W = 1 | "a";
type R = { v: V; n: Int };

const name_ = (v: V): string => match(v).case(1, (_) => "one").case("x", (_) => "ex").else((_) => "other");
const field_ = (r: R): string => match(r).case({ v: 1 }, (_) => "one").case({ v: "x" }, (_) => "ex").else((_) => "other");
const word = (w: W): string => match(w).case(1, (_) => "one").case("a", (_) => "A").end();
const isOne = (v: V): boolean => v === 1;

export const main: Main = print(
  name_(1), name_("x"), name_(2),
  field_({ v: 1, n: 0 }), field_({ v: "x", n: 0 }), field_({ v: 2, n: 0 }),
  word(1), word("a"),
  isOne(1), isOne("a"),
  show(list<V>(1, "x")),
);
