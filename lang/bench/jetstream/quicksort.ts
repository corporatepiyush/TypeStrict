// Quicksort and heapsort over a million integers in a list.
const next = (seed: Int): Int => (seed * 1103515245 + 12345) % 2147483648;
const fill = (a: List<Int>, i: Int, seed: Int): List<Int> =>
  i < a.len() ? fill(a.set(i, next(seed)), i + 1, next(seed)) : a;

type Cut = { items: List<Int>; at: Int };
const partition = (a: List<Int>, i: Int, store: Int, high: Int, pivot: Int): Cut => {
  const smaller = i < high && a.at(i) < pivot;
  return i < high
    ? partition(smaller ? a.swap(i, store) : a, i + 1, smaller ? store + 1 : store, high, pivot)
    : { items: a.swap(store, high), at: store };
};
const quicksort = (a: List<Int>, low: Int, high: Int): List<Int> => {
  const middle = (low + high).shiftRight(1).max(0);
  return high <= low ? a : sortAround(partitionFrom(a.swap(middle, high), low, high), low, high);
};
const partitionFrom = (a: List<Int>, low: Int, high: Int): Cut => partition(a, low, low, high, a.at(high));
const sortAround = (cut: Cut, low: Int, high: Int): List<Int> =>
  quicksort(quicksort(cut.items, low, cut.at - 1), cut.at + 1, high);

const sift = (a: List<Int>, i: Int, size: Int): List<Int> => {
  const left = i * 2 + 1;
  const right = left + 1;
  const big = left < size && a.at(i) < a.at(left) ? left : i;
  const top = right < size && a.at(big) < a.at(right) ? right : big;
  return top === i ? a : sift(a.swap(i, top), top, size);
};
const heapify = (a: List<Int>, i: Int): List<Int> => i < 0 ? a : heapify(sift(a, i, a.len()), i - 1);
const drain = (a: List<Int>, end: Int): List<Int> => end <= 0 ? a : drain(sift(a.swap(0, end), 0, end), end - 1);
const heapsort = (a: List<Int>): List<Int> => {
  const size = a.len();
  return drain(heapify(a, size.shiftRight(1)), size - 1);
};

const check = (a: List<Int>): string => `${a.at(0).show()} ${a.at(500000).show()} ${a.at(999999).show()}`;
const run = (): string => {
  const random = fill(filled(1000000, 0), 0, 42);
  const copy = random;
  return `${check(quicksort(random, 0, 999999))} | ${check(heapsort(copy))}`;
};
export const main: Main = run();
