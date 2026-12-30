const held_ = <T>(x: T): T => x;
const keep = (v: [Int, string]): [Int, string] => v;
const all = Do(function* () {
  const a = keep([-2, "日本"]);
  const b = keep([1, "{}"]);
  const c = keep([-2, "日本"]);
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep([-2, "日本"]));
  yield* print(list<[Int, string]>(a, b) === list<[Int, string]>(a, c));
  yield* print(some<[Int, string]>(a) === some<[Int, string]>(b));
  yield* print(some<[Int, string]>(c) === none<[Int, string]>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
