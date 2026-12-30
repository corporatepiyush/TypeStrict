// A list named only to be read once is part of the next loop; one read twice, or inside a
// function, is built once and kept. A range that is only walked is never built.
const run = (n: Int): Int => {
  const xs = range(0, n);
  const doubled = xs.map((x) => x * 2);
  const kept = doubled.filter((x) => x % 3 === 0);
  return kept.sum();
};
const twice = (n: Int): Int => {
  const doubled = range(0, n).map((x) => x * 2);
  return doubled.sum() + doubled.len();
};
const inside = (n: Int): Int => {
  const doubled = range(0, n).map((x) => x * 2);
  return range(0, 3).fold(0, (t, i) => t + doubled.len());
};
export const main: Main = Do(function* () {
  const squares = range(0, 10).map((x) => x * x);
  yield* print(squares.sum().show());
  return yield* print(`${run(1000)} ${twice(10)} ${inside(4)}`);
});
