type TgBetween = { tag: "full"; v: Between<0, 9> } | { tag: "empty" };
const keep = (v: TgBetween): TgBetween => v;
const all = Do(function* () {
  const a = keep({ tag: "full", v: 2 });
  const b = keep({ tag: "full", v: 9 });
  const c = keep({ tag: "full", v: 6 });
  const vv = vec(a, b, c);
  yield* print(show(list<TgBetween>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<TgBetween>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
