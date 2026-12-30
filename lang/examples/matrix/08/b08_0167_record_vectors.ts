type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const all = Do(function* () {
  const a = keep({ n: -2, s: "back\\slash" });
  const b = keep({ n: -2, s: "new\nline" });
  const c = keep({ n: 2, s: "q\"uote" });
  const vv = vec(a, b, c);
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Flat>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
