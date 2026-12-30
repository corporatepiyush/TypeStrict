const keep = (v: [Int, string]): [Int, string] => v;
const all = Do(function* () {
  const a = keep([3, "<a&b>"]);
  const b = keep([1, "<a&b>"]);
  const c = keep([-2, "é😀"]);
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(show(counterexample((v: [Int, string]) => v === v)));
  yield* print(show(counterexample((v: [Int, string]) => list<[Int, string]>(v).len() === 1)));
  yield* print(counterexample((v: [Int, string]) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
