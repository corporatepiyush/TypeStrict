const held_ = <T>(x: T): T => x;
type Flat = { n: Int; s: string };
const keep = (v: List<Flat>): List<Flat> => v;
const all = Do(function* () {
  const a = keep(list<Flat>({ n: -3, s: "日本" }));
  const b = keep(list<Flat>());
  const c = keep(list<Flat>());
  yield* print(show(list<List<Flat>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(list<Flat>({ n: -3, s: "日本" })));
  yield* print(list<List<Flat>>(a, b) === list<List<Flat>>(a, c));
  yield* print(some<List<Flat>>(a) === some<List<Flat>>(b));
  yield* print(some<List<Flat>>(c) === none<List<Flat>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
