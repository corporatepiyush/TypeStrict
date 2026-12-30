const keep = (v: Integer<"u64">): Integer<"u64"> => v;
const all = Do(function* () {
  const a = keep(18446744073709551615);
  const b = keep(0);
  const c = keep(9223372036854775808);
  const dv = dict<Int, Integer<"u64">>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Integer<"u64">>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Integer<"u64">>(), (acc, _n, v) => acc.concat(list<Integer<"u64">>(v)))));
  return yield* print(dv === dict<Int, Integer<"u64">>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
