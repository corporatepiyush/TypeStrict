const keep = (v: [Integer<"i8">, Int]): [Integer<"i8">, Int] => v;
const rep = (n: Int, x: [Integer<"i8">, Int], acc: List<[Integer<"i8">, Int]>): List<[Integer<"i8">, Int]> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<[Integer<"i8">, Int]>, d: [Integer<"i8">, Int]): [Integer<"i8">, Int] => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep([127, 3]);
  const b = keep([4, 2]);
  const c = keep([-128, 2]);
  yield* print(show(list<[Integer<"i8">, Int]>(a, b, c)));
  yield* print(show(rep(3, a, list<[Integer<"i8">, Int]>())));
  yield* print(rep(20000, b, list<[Integer<"i8">, Int]>()).len());
  yield* print(show(last_(list<[Integer<"i8">, Int]>(a, b, c), a)));
  yield* print(show(last_(list<[Integer<"i8">, Int]>(), b)));
  yield* print(show(rep(2000, c, list<[Integer<"i8">, Int]>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
