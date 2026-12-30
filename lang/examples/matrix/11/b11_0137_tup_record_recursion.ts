type Flat = { n: Int; s: string };
const keep = (v: [Flat, Int]): [Flat, Int] => v;
const rep = (n: Int, x: [Flat, Int], acc: List<[Flat, Int]>): List<[Flat, Int]> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<[Flat, Int]>, d: [Flat, Int]): [Flat, Int] => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep([{ n: 3, s: "" }, 2]);
  const b = keep([{ n: -1, s: "bee" }, 0]);
  const c = keep([{ n: 2, s: "9" }, 0]);
  yield* print(show(list<[Flat, Int]>(a, b, c)));
  yield* print(show(rep(3, a, list<[Flat, Int]>())));
  yield* print(rep(20000, b, list<[Flat, Int]>()).len());
  yield* print(show(last_(list<[Flat, Int]>(a, b, c), a)));
  yield* print(show(last_(list<[Flat, Int]>(), b)));
  yield* print(show(rep(2000, c, list<[Flat, Int]>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
