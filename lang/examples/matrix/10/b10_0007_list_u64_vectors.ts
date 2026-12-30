const keep = (v: List<Integer<"u64">>): List<Integer<"u64">> => v;
const all = Do(function* () {
  const a = keep(list<Integer<"u64">>());
  const b = keep(list<Integer<"u64">>(25, 18446744073709551615, 0));
  const c = keep(list<Integer<"u64">>(0, 18446744073709551615));
  const vv = vec(a, b, c);
  yield* print(show(list<List<Integer<"u64">>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<List<Integer<"u64">>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
