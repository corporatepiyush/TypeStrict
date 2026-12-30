const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Dict<Int, Refined<Int, "Even">>): Dict<Int, Refined<Int, "Even">> => v;
const rep = (n: Int, x: Dict<Int, Refined<Int, "Even">>, acc: List<Dict<Int, Refined<Int, "Even">>>): List<Dict<Int, Refined<Int, "Even">>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Dict<Int, Refined<Int, "Even">>>, d: Dict<Int, Refined<Int, "Even">>): Dict<Int, Refined<Int, "Even">> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(dict<Int, Refined<Int, "Even">>().set(15, mkEven(6)).set(1, mkEven(6)).set(-1, mkEven(-6)));
  const b = keep(dict<Int, Refined<Int, "Even">>().set(13, mkEven(8)).set(1, mkEven(4)));
  const c = keep(dict<Int, Refined<Int, "Even">>().set(7, mkEven(8)));
  yield* print(show(list<Dict<Int, Refined<Int, "Even">>>(a, b, c)));
  yield* print(show(rep(3, a, list<Dict<Int, Refined<Int, "Even">>>())));
  yield* print(rep(20000, b, list<Dict<Int, Refined<Int, "Even">>>()).len());
  yield* print(show(last_(list<Dict<Int, Refined<Int, "Even">>>(a, b, c), a)));
  yield* print(show(last_(list<Dict<Int, Refined<Int, "Even">>>(), b)));
  yield* print(show(rep(2000, c, list<Dict<Int, Refined<Int, "Even">>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
