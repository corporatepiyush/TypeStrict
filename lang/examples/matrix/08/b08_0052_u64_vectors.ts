const keep = (v: Integer<"u64">): Integer<"u64"> => v;
const all = Do(function* () {
  const a = keep(26);
  const b = keep(18446744073709551615);
  const c = keep(0);
  const vv = vec(a, b, c);
  yield* print(show(list<Integer<"u64">>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Integer<"u64">>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
