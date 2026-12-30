const held_ = <T>(x: T): T => x;
const keep = (v: Dict<Int, Integer<"u64">>): Dict<Int, Integer<"u64">> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Integer<"u64">>().set(14, 18446744073709551615).set(13, 47).set(1, 18446744073709551615));
  const b = keep(dict<Int, Integer<"u64">>());
  const c = keep(dict<Int, Integer<"u64">>().set(14, 18446744073709551615).set(13, 47).set(1, 18446744073709551615));
  yield* print(show(list<Dict<Int, Integer<"u64">>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(dict<Int, Integer<"u64">>().set(14, 18446744073709551615).set(13, 47).set(1, 18446744073709551615)));
  yield* print(list<Dict<Int, Integer<"u64">>>(a, b) === list<Dict<Int, Integer<"u64">>>(a, c));
  yield* print(some<Dict<Int, Integer<"u64">>>(a) === some<Dict<Int, Integer<"u64">>>(b));
  yield* print(some<Dict<Int, Integer<"u64">>>(c) === none<Dict<Int, Integer<"u64">>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
