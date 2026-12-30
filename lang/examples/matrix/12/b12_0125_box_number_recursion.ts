type Box<T> = { v: T; n: Int };
const keep = (v: Box<number>): Box<number> => v;
const rep = (n: Int, x: Box<number>, acc: List<Box<number>>): List<Box<number>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Box<number>>, d: Box<number>): Box<number> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ v: 0.0, n: 1 });
  const b = keep({ v: 0.0, n: 0 });
  const c = keep({ v: 0.0, n: 1 });
  yield* print(show(list<Box<number>>(a, b, c)));
  yield* print(show(rep(3, a, list<Box<number>>())));
  yield* print(rep(20000, b, list<Box<number>>()).len());
  yield* print(show(last_(list<Box<number>>(a, b, c), a)));
  yield* print(show(last_(list<Box<number>>(), b)));
  yield* print(show(rep(2000, c, list<Box<number>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
