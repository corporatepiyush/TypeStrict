type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const all = Do(function* () {
  const a = keep({ tag: "str", s: "new\nline" });
  const b = keep({ tag: "str", s: "q\"uote" });
  const c = keep({ tag: "str", s: "10" });
  yield* print(show(list<Un>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Un>(a, b, c)));
  yield* print(show(some<Un>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
