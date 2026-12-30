type Word = "zz" | "aa" | "mm";
const keep = (v: [Word, Int]): [Word, Int] => v;
const all = Do(function* () {
  const a = keep(["aa", 2]);
  const b = keep(["mm", 2]);
  const c = keep(["zz", 3]);
  yield* print(show(list<[Word, Int]>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<[Word, Int]>(a, b, c)));
  yield* print(show(some<[Word, Int]>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
