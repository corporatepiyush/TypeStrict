const keep = (v: Option<Integer<"u64">>): Option<Integer<"u64">> => v;
const all = Do(function* () {
  const a = keep(some<Integer<"u64">>(18446744073709551615));
  const b = keep(none<Integer<"u64">>());
  const c = keep(none<Integer<"u64">>());
  const vv = vec(a, b, c);
  yield* print(show(list<Option<Integer<"u64">>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Option<Integer<"u64">>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
