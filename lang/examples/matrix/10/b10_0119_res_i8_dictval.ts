const keep = (v: Result<Integer<"i8">, string>): Result<Integer<"i8">, string> => v;
const all = Do(function* () {
  const a = keep(ok<Integer<"i8">, string>(127));
  const b = keep(ok<Integer<"i8">, string>(8));
  const c = keep(ok<Integer<"i8">, string>(-128));
  const dv = dict<Int, Result<Integer<"i8">, string>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Result<Integer<"i8">, string>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Result<Integer<"i8">, string>>(), (acc, _n, v) => acc.concat(list<Result<Integer<"i8">, string>>(v)))));
  return yield* print(dv === dict<Int, Result<Integer<"i8">, string>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
