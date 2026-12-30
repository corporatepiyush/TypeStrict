const held_ = <T>(x: T): T => x;
type IntOrText = Int | string;
const keep = (v: IntOrText): IntOrText => v;
const all = Do(function* () {
  const a = keep(1);
  const b = keep(0);
  const c = keep(1);
  yield* print(show(list<IntOrText>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(1));
  yield* print(list<IntOrText>(a, b) === list<IntOrText>(a, c));
  yield* print(some<IntOrText>(a) === some<IntOrText>(b));
  yield* print(some<IntOrText>(c) === none<IntOrText>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
