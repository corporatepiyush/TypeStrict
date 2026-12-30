type IntOrText = Int | string;
const keep = (v: Result<IntOrText, string>): Result<IntOrText, string> => v;
const all = Do(function* () {
  const a = keep(ok<IntOrText, string>(-1));
  const b = keep(ok<IntOrText, string>("日本"));
  const c = keep(ok<IntOrText, string>(-1));
  const dv = dict<Int, Result<IntOrText, string>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Result<IntOrText, string>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Result<IntOrText, string>>(), (acc, _n, v) => acc.concat(list<Result<IntOrText, string>>(v)))));
  return yield* print(dv === dict<Int, Result<IntOrText, string>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
