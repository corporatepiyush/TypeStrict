type Box<T> = { v: T; n: Int };
const keep = (v: Box<Integer<"i8">>): Box<Integer<"i8">> => v;
const all = Do(function* () {
  const a = keep({ v: -3, n: 3 });
  const b = keep({ v: -128, n: 1 });
  const c = keep({ v: -3, n: 3 });
  const vv = vec(a, b, c);
  yield* print(show(list<Box<Integer<"i8">>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Box<Integer<"i8">>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
