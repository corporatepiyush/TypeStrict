type Flat = { n: Int; s: string };
const keep = (v: List<Flat>): List<Flat> => v;
const rep = (n: Int, x: List<Flat>, acc: List<List<Flat>>): List<List<Flat>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<List<Flat>>, d: List<Flat>): List<Flat> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(list<Flat>());
  const b = keep(list<Flat>({ n: 1, s: "9" }, { n: 1, s: "日本" }));
  const c = keep(list<Flat>());
  yield* print(show(list<List<Flat>>(a, b, c)));
  yield* print(show(rep(3, a, list<List<Flat>>())));
  yield* print(rep(20000, b, list<List<Flat>>()).len());
  yield* print(show(last_(list<List<Flat>>(a, b, c), a)));
  yield* print(show(last_(list<List<Flat>>(), b)));
  yield* print(show(rep(2000, c, list<List<Flat>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
