const keep = (v: [[Int, string], Int]): [[Int, string], Int] => v;
const all = Do(function* () {
  const a = keep([[-1, "tab\t!"], 1]);
  const b = keep([[2, "new\nline"], 2]);
  const c = keep([[-1, "tab\t!"], 1]);
  yield* print(show(list<[[Int, string], Int]>(a, b, c)));
  yield* print(show(counterexample((v: [[Int, string], Int]) => v === v)));
  yield* print(show(counterexample((v: [[Int, string], Int]) => list<[[Int, string], Int]>(v).len() === 1)));
  yield* print(counterexample((v: [[Int, string], Int]) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
