const sum = (l: List<Int>, acc: Int): Int => match(view(l), { nil: () => acc, cons: (c) => sum(c.tail, acc + c.head) });
const rev = (l: List<Int>, acc: List<Int>): List<Int> => match(view(l), { nil: () => acc, cons: (c) => rev(c.tail, list(c.head).concat(acc)) });
export const main: Main = Do(function* () {
const xs = range(0, 2000).map((j) => (j * 7) % 11);
  yield* print(sum(xs, 0));
  yield* print(rev(xs, list()) === xs.reverse());
  return yield* print(rev(xs, list()).len());
});
