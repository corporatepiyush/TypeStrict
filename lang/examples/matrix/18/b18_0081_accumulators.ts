const fill = (n: Int, acc: List<Int>): List<Int> => n === 0 ? acc : fill(n - 1, acc.append(n));
const keepBoth = (n: Int, acc: List<Int>, snaps: List<List<Int>>): List<List<Int>> => n === 0 ? snaps : keepBoth(n - 1, acc.append(n), snaps.append(acc));
const bumpAll = (i: Int, acc: List<Int>): List<Int> => i >= acc.len() ? acc : bumpAll(i + 1, acc.update(i, (x) => x + 1000));
const count = (n: Int, d: Dict<Int, Int>): Dict<Int, Int> => n === 0 ? d : count(n - 1, d.set(n % 7, d.get(n % 7).orElse(0) + 1));
export const main: Main = Do(function* () {
const base = fill(1000, list());
  yield* print(fill(100000, list()).len());
  yield* print(fill(100000, list()).sum());
  yield* print(show(keepBoth(4, list(), list())));
  yield* print(bumpAll(0, base).sum());
  yield* print(base.sum());
  return yield* print(show(count(70, dict<Int, Int>()).get(3)));
});
