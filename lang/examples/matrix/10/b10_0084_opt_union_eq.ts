const held_ = <T>(x: T): T => x;
type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Option<Un>): Option<Un> => v;
const all = Do(function* () {
  const a = keep(none<Un>());
  const b = keep(some<Un>({ tag: "nil" }));
  const c = keep(some<Un>({ tag: "nil" }));
  yield* print(show(list<Option<Un>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(none<Un>()));
  yield* print(list<Option<Un>>(a, b) === list<Option<Un>>(a, c));
  yield* print(some<Option<Un>>(a) === some<Option<Un>>(b));
  yield* print(some<Option<Un>>(c) === none<Option<Un>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
