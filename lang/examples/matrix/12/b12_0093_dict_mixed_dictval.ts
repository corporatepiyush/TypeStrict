type IntOrText = Int | string;
const keep = (v: Dict<Int, IntOrText>): Dict<Int, IntOrText> => v;
const all = Do(function* () {
  const a = keep(dict<Int, IntOrText>().set(16, "q\"uote").set(15, 0).set(12, "new\nline"));
  const b = keep(dict<Int, IntOrText>().set(19, "x y").set(15, -3));
  const c = keep(dict<Int, IntOrText>());
  const dv = dict<Int, Dict<Int, IntOrText>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Dict<Int, IntOrText>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Dict<Int, IntOrText>>(), (acc, _n, v) => acc.concat(list<Dict<Int, IntOrText>>(v)))));
  return yield* print(dv === dict<Int, Dict<Int, IntOrText>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
