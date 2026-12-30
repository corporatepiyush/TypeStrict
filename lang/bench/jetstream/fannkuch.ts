// Fannkuch: every permutation of nine, each flipped until the first item is one. Short lists,
// reversed and rotated again and again.
const size = 9;
const flips = (p: List<Int>, done: Int): Int => {
  const first = p.at(0);
  return first === 0 ? done : flips(p.take(first + 1).reverse().concat(p.drop(first + 1)), done + 1);
};
// the next permutation, counting in the factorial base
const rotate = (p: List<Int>, i: Int): List<Int> => p.take(i).drop(1).concat(list(p.at(0))).concat(p.drop(i));
type State = { p: List<Int>; count: List<Int>; r: Int; most: Int; sum: Int; turn: Int; over: boolean };
const raise = (s: State, r: Int): State => r === 1 ? { ...s, r: r } : raise({ ...s, count: s.count.set(r - 1, r) }, r - 1);
const rotated = (s: State, r: Int): State => {
  const p = rotate(s.p, r + 1);
  const count = s.count.set(r, s.count.at(r) - 1);
  return count.at(r) > 0 ? { ...s, p: p, count: count, r: r } : advance({ ...s, p: p, count: count }, r + 1);
};
const advance = (s: State, r: Int): State => r === size ? { ...s, over: true } : rotated(s, r);
const run = (s: State): State => {
  const ready = raise(s, s.r);
  const n = flips(ready.p, 0);
  const sum = ready.turn % 2 === 0 ? ready.sum + n : ready.sum - n;
  const next = advance({ ...ready, most: ready.most.max(n), sum: sum, turn: ready.turn + 1 }, 1);
  return next.over ? next : run(next);
};
const answer = run({ p: range(0, size), count: range(0, size), r: size, most: 0, sum: 0, turn: 0, over: false });
export const main: Main = print(answer.sum, answer.most);
