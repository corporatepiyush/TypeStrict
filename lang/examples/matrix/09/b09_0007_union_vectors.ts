type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const all = Do(function* () {
  const a = keep({ tag: "str", s: "q\"uote" });
  const b = keep({ tag: "nil" });
  const c = keep({ tag: "str", s: "<a&b>" });
  const vv = vec(a, b, c);
  yield* print(show(list<Un>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Un>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
