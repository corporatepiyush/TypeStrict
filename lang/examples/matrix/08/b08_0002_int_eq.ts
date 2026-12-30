const held_ = <T>(x: T): T => x;
const keep = (v: Int): Int => v;
const all = Do(function* () {
  const a = keep(-3);
  const b = keep(-8);
  const c = keep(2);
  yield* print(show(list<Int>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(-3));
  yield* print(list<Int>(a, b) === list<Int>(a, c));
  yield* print(some<Int>(a) === some<Int>(b));
  yield* print(some<Int>(c) === none<Int>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
