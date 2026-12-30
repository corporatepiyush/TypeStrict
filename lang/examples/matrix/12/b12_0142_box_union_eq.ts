const held_ = <T>(x: T): T => x;
type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
type Box<T> = { v: T; n: Int };
const keep = (v: Box<Un>): Box<Un> => v;
const all = Do(function* () {
  const a = keep({ v: { tag: "str", s: "bee" }, n: 3 });
  const b = keep({ v: { tag: "num", n: 3 }, n: 2 });
  const c = keep({ v: { tag: "str", s: "bee" }, n: 3 });
  yield* print(show(list<Box<Un>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ v: { tag: "str", s: "bee" }, n: 3 }));
  yield* print(list<Box<Un>>(a, b) === list<Box<Un>>(a, c));
  yield* print(some<Box<Un>>(a) === some<Box<Un>>(b));
  yield* print(some<Box<Un>>(c) === none<Box<Un>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
