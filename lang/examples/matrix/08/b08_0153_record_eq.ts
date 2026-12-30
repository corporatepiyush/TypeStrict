const held_ = <T>(x: T): T => x;
type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const all = Do(function* () {
  const a = keep({ n: 0, s: "bee" });
  const b = keep({ n: -3, s: "é😀" });
  const c = keep({ n: 2, s: "a" });
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ n: 0, s: "bee" }));
  yield* print(list<Flat>(a, b) === list<Flat>(a, c));
  yield* print(some<Flat>(a) === some<Flat>(b));
  yield* print(some<Flat>(c) === none<Flat>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
