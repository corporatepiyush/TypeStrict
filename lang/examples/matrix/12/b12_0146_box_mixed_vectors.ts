type IntOrText = Int | string;
type Box<T> = { v: T; n: Int };
const keep = (v: Box<IntOrText>): Box<IntOrText> => v;
const all = Do(function* () {
  const a = keep({ v: 0, n: 0 });
  const b = keep({ v: 1, n: 0 });
  const c = keep({ v: "9", n: 1 });
  const vv = vec(a, b, c);
  yield* print(show(list<Box<IntOrText>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Box<IntOrText>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
