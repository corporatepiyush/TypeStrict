const bump = (l: List<Int>): List<Int> => l.set(0, l.get(0).orElse(0) + 1);
const put = (d: Dict<Int, Int>): Dict<Int, Int> => d.set(1, d.get(1).orElse(0) + 1);
export const main: Main = Do(function* () {
const xs = list(1, 2, 3);
const ys = xs.append(0);
const d = dict<Int, Int>().set(1, 5);
  yield* print(`${show(bump(xs))} ${show(xs)} ${show(bump(bump(xs)))} ${show(xs)}`);
  yield* print(`${show(put(d))} ${show(d)} ${show(put(put(d)))} ${show(d)}`);
  yield* print(`${show(xs.append(4))} ${show(xs.append(5))} ${show(xs)}`);
  yield* print(`${show(ys.append(1))} ${show(ys.append(2))} ${show(ys)}`);
  return yield* print(show(list(xs, xs.reverse(), xs.set(2, 0), xs.swap(0, 2), xs.sorted(), xs)));
});
