type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Option<Un>): Option<Un> => v;
const rep = (n: Int, x: Option<Un>, acc: List<Option<Un>>): List<Option<Un>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Option<Un>>, d: Option<Un>): Option<Un> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(some<Un>({ tag: "nil" }));
  const b = keep(none<Un>());
  const c = keep(some<Un>({ tag: "nil" }));
  yield* print(show(list<Option<Un>>(a, b, c)));
  yield* print(show(rep(3, a, list<Option<Un>>())));
  yield* print(rep(20000, b, list<Option<Un>>()).len());
  yield* print(show(last_(list<Option<Un>>(a, b, c), a)));
  yield* print(show(last_(list<Option<Un>>(), b)));
  yield* print(show(rep(2000, c, list<Option<Un>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
