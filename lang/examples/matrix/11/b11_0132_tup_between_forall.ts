const keep = (v: [Between<0, 9>, Int]): [Between<0, 9>, Int] => v;
const all = Do(function* () {
  const a = keep([2, 1]);
  const b = keep([3, 3]);
  const c = keep([9, 2]);
  yield* print(show(list<[Between<0, 9>, Int]>(a, b, c)));
  yield* print(show(counterexample((v: [Between<0, 9>, Int]) => v === v)));
  yield* print(show(counterexample((v: [Between<0, 9>, Int]) => list<[Between<0, 9>, Int]>(v).len() === 1)));
  yield* print(counterexample((v: [Between<0, 9>, Int]) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
