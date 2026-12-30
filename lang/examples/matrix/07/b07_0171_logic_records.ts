import { allOf, anyOf, fresh, same, known, solve, fields, word, num, flag } from "std/logic";
type E = { tag: "add"; l: Int; r: Int } | { tag: "lit"; v: Int };
const es = schema<E>();
const ints = schema<Int>();
const eight: E = { tag: "lit", v: 8 };
export const main: Main = Do(function* () {
  yield* print(show(solve(es, 5, 1000, (e) => fresh<Int>((x) => allOf(same(e, fields<E>({ tag: word("add"), l: x, r: num(2) })), same(x, num(1)))))));
  yield* print(show(solve(ints, 5, 1000, (x) => fresh<E>((e) => allOf(same(e, known(es, eight)), same(e, fields<E>({ tag: word("lit"), v: x })))))));
  yield* print(show(solve(schema<boolean>(), 5, 1000, (b) => anyOf(same(b, flag(true)), same(b, flag(false))))));
  return yield* print(show(solve(ints, 5, 1000, (x) => allOf(same(x, num(1)), same(x, num(2))))));
});
