const keep = (v: Result<[Int, string], string>): Result<[Int, string], string> => v;
const all = Do(function* () {
  const a = keep(err<string, [Int, string]>("bee"));
  const b = keep(ok<[Int, string], string>([-1, "q\"uote"]));
  const c = keep(ok<[Int, string], string>([1, "q\"uote"]));
  const dv = dict<Int, Result<[Int, string], string>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Result<[Int, string], string>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Result<[Int, string], string>>(), (acc, _n, v) => acc.concat(list<Result<[Int, string], string>>(v)))));
  return yield* print(dv === dict<Int, Result<[Int, string], string>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
