const steps = (n: Int, count: Int): Int =>
  n === 1 ? count : steps(n % 2 === 0 ? n / 2 : n * 3 + 1, count + 1);
type Best = { n: Int; length: Int };
const best = range(1, 100000).fold<Best>({ n: 1, length: 0 }, (b, n) => {
  const length = steps(n, 0);
  return b.length < length ? { n: n, length: length } : b;
});
export const main: Main = print(best.n.show(), best.length.show());
