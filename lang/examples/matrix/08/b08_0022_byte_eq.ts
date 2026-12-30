const held_ = <T>(x: T): T => x;
const keep = (v: Byte): Byte => v;
const all = Do(function* () {
  const a = keep(232);
  const b = keep(0);
  const c = keep(1);
  yield* print(show(list<Byte>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(232));
  yield* print(list<Byte>(a, b) === list<Byte>(a, c));
  yield* print(some<Byte>(a) === some<Byte>(b));
  yield* print(some<Byte>(c) === none<Byte>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
