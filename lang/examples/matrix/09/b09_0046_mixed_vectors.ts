type IntOrText = Int | string;
const keep = (v: IntOrText): IntOrText => v;
const all = Do(function* () {
  const a = keep(0);
  const b = keep(-2);
  const c = keep("back\\slash");
  const vv = vec(a, b, c);
  yield* print(show(list<IntOrText>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<IntOrText>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
