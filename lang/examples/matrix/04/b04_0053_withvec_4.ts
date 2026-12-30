export const main: Main = Do(function* () {
const xs = list<Int>(5, 5, -5, -2);
  yield* print(withVec(xs, (v) => v.check(0).map((j) => v.get(j)).orElse(-100)));
  yield* print(withVec(xs, (v) => v.check(3).map((j) => v.get(j)).orElse(-100)));
  yield* print(withVec(xs, (v) => v.zip(v.map((x) => x + 1)).map((q) => q.first * q.second).toList().sum()));
  return yield* print(show(withVec(xs, (v) => v.toList().reverse())));
});
