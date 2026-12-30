const held_ = <T>(x: T): T => x;
const keep = (v: Dict<Int, [Int, string]>): Dict<Int, [Int, string]> => v;
const all = Do(function* () {
  const a = keep(dict<Int, [Int, string]>().set(9, [0, ""]).set(-4, [2, "10"]));
  const b = keep(dict<Int, [Int, string]>().set(16, [-1, "tab\t!"]).set(6, [-1, "10"]).set(3, [3, "tab\t!"]));
  const c = keep(dict<Int, [Int, string]>().set(18, [2, "new\nline"]));
  yield* print(show(list<Dict<Int, [Int, string]>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(dict<Int, [Int, string]>().set(9, [0, ""]).set(-4, [2, "10"])));
  yield* print(list<Dict<Int, [Int, string]>>(a, b) === list<Dict<Int, [Int, string]>>(a, c));
  yield* print(some<Dict<Int, [Int, string]>>(a) === some<Dict<Int, [Int, string]>>(b));
  yield* print(some<Dict<Int, [Int, string]>>(c) === none<Dict<Int, [Int, string]>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
