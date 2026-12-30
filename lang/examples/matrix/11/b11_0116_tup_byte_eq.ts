const held_ = <T>(x: T): T => x;
const keep = (v: [Byte, Int]): [Byte, Int] => v;
const all = Do(function* () {
  const a = keep([255, 3]);
  const b = keep([0, 2]);
  const c = keep([127, 3]);
  yield* print(show(list<[Byte, Int]>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep([255, 3]));
  yield* print(list<[Byte, Int]>(a, b) === list<[Byte, Int]>(a, c));
  yield* print(some<[Byte, Int]>(a) === some<[Byte, Int]>(b));
  yield* print(some<[Byte, Int]>(c) === none<[Byte, Int]>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
