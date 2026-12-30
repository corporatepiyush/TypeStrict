const keep = (v: Result<Int, Integer<"u64">>): Result<Int, Integer<"u64">> => v;
const all = Do(function* () {
  const a = keep(err<Integer<"u64">, Int>(3));
  const b = keep(err<Integer<"u64">, Int>(0));
  const c = keep(err<Integer<"u64">, Int>(3));
  const dv = dict<Int, Result<Int, Integer<"u64">>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Result<Int, Integer<"u64">>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Result<Int, Integer<"u64">>>(), (acc, _n, v) => acc.concat(list<Result<Int, Integer<"u64">>>(v)))));
  return yield* print(dv === dict<Int, Result<Int, Integer<"u64">>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
