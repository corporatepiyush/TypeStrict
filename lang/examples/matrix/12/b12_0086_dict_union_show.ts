type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Dict<Int, Un>): Dict<Int, Un> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Un>().set(18, { tag: "num", n: 2 }).set(1, { tag: "nil" }).set(0, { tag: "num", n: -2 }));
  const b = keep(dict<Int, Un>().set(14, { tag: "num", n: -3 }).set(7, { tag: "num", n: 1 }));
  const c = keep(dict<Int, Un>().set(18, { tag: "num", n: 2 }).set(1, { tag: "nil" }).set(0, { tag: "num", n: -2 }));
  yield* print(show(list<Dict<Int, Un>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Dict<Int, Un>>(a, b, c)));
  yield* print(show(some<Dict<Int, Un>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
