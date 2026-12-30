type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const rep = (n: Int, x: Un, acc: List<Un>): List<Un> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Un>, d: Un): Un => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ tag: "nil" });
  const b = keep({ tag: "num", n: 3 });
  const c = keep({ tag: "nil" });
  yield* print(show(list<Un>(a, b, c)));
  yield* print(show(rep(3, a, list<Un>())));
  yield* print(rep(20000, b, list<Un>()).len());
  yield* print(show(last_(list<Un>(a, b, c), a)));
  yield* print(show(last_(list<Un>(), b)));
  yield* print(show(rep(2000, c, list<Un>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
