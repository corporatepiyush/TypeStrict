type Box<T> = { v: T; n: Int };
const keep = (v: Box<boolean>): Box<boolean> => v;
const all = Do(function* () {
  const a = keep({ v: false, n: 1 });
  const b = keep({ v: false, n: 0 });
  const c = keep({ v: false, n: 1 });
  const vv = vec(a, b, c);
  yield* print(show(list<Box<boolean>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Box<boolean>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
