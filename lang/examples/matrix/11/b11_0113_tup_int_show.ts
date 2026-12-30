const keep = (v: [Int, Int]): [Int, Int] => v;
const all = Do(function* () {
  const a = keep([-1, 2]);
  const b = keep([8, 3]);
  const c = keep([-1, 2]);
  yield* print(show(list<[Int, Int]>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<[Int, Int]>(a, b, c)));
  yield* print(show(some<[Int, Int]>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
