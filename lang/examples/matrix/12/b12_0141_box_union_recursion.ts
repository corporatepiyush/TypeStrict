type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
type Box<T> = { v: T; n: Int };
const keep = (v: Box<Un>): Box<Un> => v;
const rep = (n: Int, x: Box<Un>, acc: List<Box<Un>>): List<Box<Un>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Box<Un>>, d: Box<Un>): Box<Un> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ v: { tag: "nil" }, n: 2 });
  const b = keep({ v: { tag: "num", n: 0 }, n: 1 });
  const c = keep({ v: { tag: "str", s: "<a&b>" }, n: 3 });
  yield* print(show(list<Box<Un>>(a, b, c)));
  yield* print(show(rep(3, a, list<Box<Un>>())));
  yield* print(rep(20000, b, list<Box<Un>>()).len());
  yield* print(show(last_(list<Box<Un>>(a, b, c), a)));
  yield* print(show(last_(list<Box<Un>>(), b)));
  yield* print(show(rep(2000, c, list<Box<Un>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
