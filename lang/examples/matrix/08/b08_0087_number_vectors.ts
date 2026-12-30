const keep = (v: number): number => v;
const all = Do(function* () {
  const a = keep(1234567.5);
  const b = keep(0.125);
  const c = keep(1000000000000000000000.000000);
  const vv = vec(a, b, c);
  yield* print(show(list<number>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<number>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
