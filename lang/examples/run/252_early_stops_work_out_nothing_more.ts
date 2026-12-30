// A chain that can stop early does not work out the items it does not need, so a trap one of
// them would hit does not happen: with optimization on or off.
const tenth = (i: Int): Int => list(1, 2).at(i);

export const main: Main = print(
  list(0, 1).map((n) => list(10).at(n * 5)).take(1).sum(),
  list(0, 9).map((i) => list(1, 2).at(i)).any((v) => v === 1),
  list(0, 9).map(tenth).find((v) => v > 0).orElse(0),
  list(0, 9).map(tenth).takeWhile((v) => v > 1).len(),
  list(0, 1).flatMap((i) => list(i, i + 1)).map((i) => list(7, 8).at(i)).take(2).sum(),
  list(1, 2).filter((n) => n > 0).map((n) => 10 / (n === 2 ? 1 : 1)).take(0).len(),
  range(0, 1000000000).map((n) => n * 2).find((n) => n > 10).orElse(0),
);
