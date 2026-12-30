const held_ = <T>(x: T): T => x;
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: [Refined<Int, "Even">, Int]): [Refined<Int, "Even">, Int] => v;
const all = Do(function* () {
  const a = keep([mkEven(2), 3]);
  const b = keep([mkEven(8), 2]);
  const c = keep([mkEven(2), 3]);
  yield* print(show(list<[Refined<Int, "Even">, Int]>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep([mkEven(2), 3]));
  yield* print(list<[Refined<Int, "Even">, Int]>(a, b) === list<[Refined<Int, "Even">, Int]>(a, c));
  yield* print(some<[Refined<Int, "Even">, Int]>(a) === some<[Refined<Int, "Even">, Int]>(b));
  yield* print(some<[Refined<Int, "Even">, Int]>(c) === none<[Refined<Int, "Even">, Int]>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
