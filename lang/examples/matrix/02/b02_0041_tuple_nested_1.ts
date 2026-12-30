type N = [[Int, Int], [Int, [Int, string]]];
const pick = (n: N): Int => { const [[a, b], [c, [d]]] = n; return a * 1000 + b * 100 + c * 10 + d; };
export const main: Main = Do(function* () {
const n: N = [[1, 2], [3, [3, "n"]]];
  yield* print(show(n));
  yield* print(pick(n));
  yield* print(n[1][1][0]);
  return yield* print(n[1][1][1]);
});
