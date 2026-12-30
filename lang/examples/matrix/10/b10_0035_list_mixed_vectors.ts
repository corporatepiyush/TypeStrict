type IntOrText = Int | string;
const keep = (v: List<IntOrText>): List<IntOrText> => v;
const all = Do(function* () {
  const a = keep(list<IntOrText>(2));
  const b = keep(list<IntOrText>(-1));
  const c = keep(list<IntOrText>(2));
  const vv = vec(a, b, c);
  yield* print(show(list<List<IntOrText>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<List<IntOrText>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
