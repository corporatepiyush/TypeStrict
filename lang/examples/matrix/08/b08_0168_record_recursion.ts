type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const rep = (n: Int, x: Flat, acc: List<Flat>): List<Flat> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Flat>, d: Flat): Flat => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ n: 1, s: "9" });
  const b = keep({ n: 1, s: "tab\t!" });
  const c = keep({ n: -1, s: "é😀" });
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(show(rep(3, a, list<Flat>())));
  yield* print(rep(20000, b, list<Flat>()).len());
  yield* print(show(last_(list<Flat>(a, b, c), a)));
  yield* print(show(last_(list<Flat>(), b)));
  yield* print(show(rep(2000, c, list<Flat>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
