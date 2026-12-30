// A sum traps only when the total does not fit, however the adding is split or ordered.
const big = (): Int => 9000000000000000000;
const xs = list(big(), big(), 0 - big());
const same = (n: Int): Int => n;
const signed = (i: Int): Int => i % 2 === 0 ? big() : 0 - big();
export const main: Main = print(
  xs.sum().show(),
  xs.map(same).sum().show(),
  range(0, 100000).map(signed).sum().show(),
  range(0, 100).sum().show(),
);
