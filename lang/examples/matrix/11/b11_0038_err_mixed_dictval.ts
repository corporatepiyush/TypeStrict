type IntOrText = Int | string;
const keep = (v: Result<Int, IntOrText>): Result<Int, IntOrText> => v;
const all = Do(function* () {
  const a = keep(err<IntOrText, Int>("tab\t!"));
  const b = keep(err<IntOrText, Int>(2));
  const c = keep(err<IntOrText, Int>("tab\t!"));
  const dv = dict<Int, Result<Int, IntOrText>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Result<Int, IntOrText>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Result<Int, IntOrText>>(), (acc, _n, v) => acc.concat(list<Result<Int, IntOrText>>(v)))));
  return yield* print(dv === dict<Int, Result<Int, IntOrText>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
