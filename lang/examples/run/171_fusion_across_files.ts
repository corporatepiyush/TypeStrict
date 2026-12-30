import { Sale, north, revenues } from "./lib/stats";
const limit = 100;
const sales = range(0, 1000000).map((i): Sale => ({ region: i % 3 === i % 7 ? "north" : "south", units: i % 10, price: 3 }));
const big = (xs: List<Sale>): Int => revenues(xs).filter((r) => r < limit).sum();
export const main: Main = Do(function* () {
  const t = big(sales);
  const n = north(sales).len();
  const c = revenues(sales).count((r) => r < 10);
  const s = revenues(sales).map((r) => r + 1).sum();
  const xs = north(sales).map((q) => q.units).filter((u) => u < 3);
  yield* print(t.show(), n.show(), c.show(), s.show(), xs.len().show());
  return unit;
});
