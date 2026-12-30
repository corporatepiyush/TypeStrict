const keep = (v: Integer<"i8">): Integer<"i8"> => v;
const all = Do(function* () {
  const a = keep(127);
  const b = keep(0);
  const c = keep(-128);
  const vv = vec(a, b, c);
  yield* print(show(list<Integer<"i8">>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Integer<"i8">>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
