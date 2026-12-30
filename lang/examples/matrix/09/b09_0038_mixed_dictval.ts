type IntOrText = Int | string;
const keep = (v: IntOrText): IntOrText => v;
const all = Do(function* () {
  const a = keep("9");
  const b = keep(1);
  const c = keep("9");
  const dv = dict<Int, IntOrText>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<IntOrText>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<IntOrText>(), (acc, _n, v) => acc.concat(list<IntOrText>(v)))));
  return yield* print(dv === dict<Int, IntOrText>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
