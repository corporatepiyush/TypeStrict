const held_ = <T>(x: T): T => x;
type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const all = Do(function* () {
  const a = keep({ tag: "str", s: "<a&b>" });
  const b = keep({ tag: "str", s: "back\\slash" });
  const c = keep({ tag: "str", s: "<a&b>" });
  yield* print(show(list<Un>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ tag: "str", s: "<a&b>" }));
  yield* print(list<Un>(a, b) === list<Un>(a, c));
  yield* print(some<Un>(a) === some<Un>(b));
  yield* print(some<Un>(c) === none<Un>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
