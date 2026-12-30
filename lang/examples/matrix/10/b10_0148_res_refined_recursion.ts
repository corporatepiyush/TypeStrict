const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Result<Refined<Int, "Even">, string>): Result<Refined<Int, "Even">, string> => v;
const rep = (n: Int, x: Result<Refined<Int, "Even">, string>, acc: List<Result<Refined<Int, "Even">, string>>): List<Result<Refined<Int, "Even">, string>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Result<Refined<Int, "Even">, string>>, d: Result<Refined<Int, "Even">, string>): Result<Refined<Int, "Even">, string> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(ok<Refined<Int, "Even">, string>(mkEven(-6)));
  const b = keep(ok<Refined<Int, "Even">, string>(mkEven(-8)));
  const c = keep(ok<Refined<Int, "Even">, string>(mkEven(-2)));
  yield* print(show(list<Result<Refined<Int, "Even">, string>>(a, b, c)));
  yield* print(show(rep(3, a, list<Result<Refined<Int, "Even">, string>>())));
  yield* print(rep(20000, b, list<Result<Refined<Int, "Even">, string>>()).len());
  yield* print(show(last_(list<Result<Refined<Int, "Even">, string>>(a, b, c), a)));
  yield* print(show(last_(list<Result<Refined<Int, "Even">, string>>(), b)));
  yield* print(show(rep(2000, c, list<Result<Refined<Int, "Even">, string>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
