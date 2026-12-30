const c = newtype<[Int, Int], "Pair">("Pair", ([a, b]) => a < b);
const back = (v: Refined<[Int, Int], "Pair">): [Int, Int] => v.unwrap();
export const main: Main = Do(function* () {
  yield* print(show(c.parse([1, 2])));
  yield* print(show(c.parse([1, 2]).map(back)));
  yield* print(show(c.parse([2, 1])));
  yield* print(show(c.parse([2, 1]).map(back)));
  yield* print(show(c.parse([0, 0])));
  yield* print(show(c.parse([0, 0]).map(back)));
  yield* print(show(somes(list(c.parse([1, 2]), c.parse([2, 1]), c.parse([0, 0]))).map(back)));
  return yield* print(c.parse([1, 2]) === c.parse([1, 2]));
});
