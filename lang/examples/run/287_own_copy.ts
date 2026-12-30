// A loop writes to its own copy of a list it was given: the caller's list is as it was. The
// calls are made from a loop, so each makes that copy when, and only if, it first writes.
const flips = (p: List<Int>, done: Int): Int => {
  const first = p.at(0);
  return first === 0 ? done : flips(p.take(first + 1).reverse().concat(p.drop(first + 1)), done + 1);
};
const doubled = (p: List<Int>, i: Int): Int => i === 5 ? p.at(0) + p.at(4) : doubled(p.set(i, p.at(i) * 2), i + 1);
// the next value is read beside the write: it must be the one from before
const summed = (p: List<Int>, i: Int, total: Int): Int => i === 5 ? total : summed(p.set(i, 100), i + 1, total + p.at(i));
// the list is given back: with nothing written it is the caller's own, so no update is in place
const nines = (p: List<Int>, i: Int, n: Int): List<Int> => i === n ? p : nines(p.set(i, 9), i + 1, n);
const often = (deck: List<Int>, n: Int, total: Int): Int =>
  n === 0 ? total * 1000 + deck.at(0) * 100 + deck.at(2)
    : often(deck, n - 1, total + flips(deck, 0) + doubled(deck, 0) + summed(deck, 0, 0) + nines(deck, 0, 2).at(1) + nines(deck, 0, 0).set(2, 7).at(2));
export const main: Main = print(often(list(3, 1, 4, 2, 0), 3, 0));
