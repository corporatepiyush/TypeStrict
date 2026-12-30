const keep = (v: [Integer<"u64">, Int]): [Integer<"u64">, Int] => v;
const rep = (n: Int, x: [Integer<"u64">, Int], acc: List<[Integer<"u64">, Int]>): List<[Integer<"u64">, Int]> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<[Integer<"u64">, Int]>, d: [Integer<"u64">, Int]): [Integer<"u64">, Int] => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep([0, 2]);
  const b = keep([74, 0]);
  const c = keep([18446744073709551615, 2]);
  yield* print(show(list<[Integer<"u64">, Int]>(a, b, c)));
  yield* print(show(rep(3, a, list<[Integer<"u64">, Int]>())));
  yield* print(rep(20000, b, list<[Integer<"u64">, Int]>()).len());
  yield* print(show(last_(list<[Integer<"u64">, Int]>(a, b, c), a)));
  yield* print(show(last_(list<[Integer<"u64">, Int]>(), b)));
  yield* print(show(rep(2000, c, list<[Integer<"u64">, Int]>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
