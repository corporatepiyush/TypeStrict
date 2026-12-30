const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Refined<Int, "Even">): Refined<Int, "Even"> => v;
const rep = (n: Int, x: Refined<Int, "Even">, acc: List<Refined<Int, "Even">>): List<Refined<Int, "Even">> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Refined<Int, "Even">>, d: Refined<Int, "Even">): Refined<Int, "Even"> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(mkEven(-4));
  const b = keep(mkEven(8));
  const c = keep(mkEven(8));
  yield* print(show(list<Refined<Int, "Even">>(a, b, c)));
  yield* print(show(rep(3, a, list<Refined<Int, "Even">>())));
  yield* print(rep(20000, b, list<Refined<Int, "Even">>()).len());
  yield* print(show(last_(list<Refined<Int, "Even">>(a, b, c), a)));
  yield* print(show(last_(list<Refined<Int, "Even">>(), b)));
  yield* print(show(rep(2000, c, list<Refined<Int, "Even">>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
