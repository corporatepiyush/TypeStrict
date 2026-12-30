type Flat = { n: Int; s: string };
const keep = (v: Dict<Int, Flat>): Dict<Int, Flat> => v;
const rep = (n: Int, x: Dict<Int, Flat>, acc: List<Dict<Int, Flat>>): List<Dict<Int, Flat>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Dict<Int, Flat>>, d: Dict<Int, Flat>): Dict<Int, Flat> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(dict<Int, Flat>().set(15, { n: 0, s: "10" }).set(9, { n: -3, s: "10" }));
  const b = keep(dict<Int, Flat>());
  const c = keep(dict<Int, Flat>());
  yield* print(show(list<Dict<Int, Flat>>(a, b, c)));
  yield* print(show(rep(3, a, list<Dict<Int, Flat>>())));
  yield* print(rep(20000, b, list<Dict<Int, Flat>>()).len());
  yield* print(show(last_(list<Dict<Int, Flat>>(a, b, c), a)));
  yield* print(show(last_(list<Dict<Int, Flat>>(), b)));
  yield* print(show(rep(2000, c, list<Dict<Int, Flat>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
