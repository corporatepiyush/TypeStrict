// A* over a grid with walls (JetStream's ai-astar), with a binary heap in an array.
const side = 500;
const cellsInGrid: Natural = 250000;
const next = (seed: Int): Int => (seed * 1103515245 + 12345) % 2147483648;
type Walls = { walls: List<boolean>; seed: Int };
const scatter = (w: Walls, i: Int): Walls => {
  const seed = next(w.seed);
  const blocked = seed.shiftRight(16) % 100 < 28;
  return i < 250000 ? scatter({ walls: w.walls.set(i, blocked), seed: seed }, i + 1) : w;
};

// the heap holds `cost * 2^20 + cell`, smallest first
const up = (heap: List<Int>, i: Int): List<Int> => {
  const parent = (i - 1).shiftRight(1).max(0);
  return i <= 0 || heap.at(parent) <= heap.at(i) ? heap : up(heap.swap(i, parent), parent);
};
const down = (heap: List<Int>, i: Int): List<Int> => {
  const size = heap.len();
  const left = i * 2 + 1;
  const right = left + 1;
  const small = left < size && heap.at(left) < heap.at(i) ? left : i;
  const least = right < size && heap.at(right) < heap.at(small) ? right : small;
  return least === i ? heap : down(heap.swap(i, least), least);
};
const insert = (heap: List<Int>, value: Int): List<Int> => {
  const grown = heap.append(value);
  return up(grown, grown.len() - 1);
};
const removeFirst = (heap: List<Int>): List<Int> => {
  const last = heap.at(heap.len() - 1);
  const shorter = heap.dropLast();
  return shorter.len() === 0 ? shorter : down(shorter.set(0, last), 0);
};

const scaled = 1048576;
const estimate = (cell: Int): Int => {
  const x = cell % 500;
  const y = cell / 500;
  return (499) - x + ((499) - y);
};
type Search = { heap: List<Int>; cost: List<Int>; done: List<boolean>; expanded: Int };
const visit = (s: Search, walls: List<boolean>, cell: Int, reach: Int, ok_: boolean): Search => {
  const open = ok_ && !walls.at(cell) && !s.done.at(cell) && reach < s.cost.at(cell);
  return open
    ? { heap: insert(s.heap, (reach + estimate(cell)) * scaled + cell), cost: s.cost.set(cell, reach), done: s.done, expanded: s.expanded }
    : s;
};
const run = (s: Search, walls: List<boolean>): Search => {
  const empty = s.heap.len() === 0;
  const cell = empty ? 249999 : s.heap.at(0) % 1048576;
  return empty || cell === 249999 ? s : run(expand(s, walls, cell), walls);
};
const expand = (s: Search, walls: List<boolean>, cell: Int): Search => {
  const rest = removeFirst(s.heap);
  const x = cell % 500;
  const y = cell / 500;
  const reach = s.cost.at(cell) + 1;
  const seen = s.done.at(cell);
  const base: Search = { heap: rest, cost: s.cost, done: s.done.set(cell, true), expanded: seen ? s.expanded : s.expanded + 1 };
  const a = visit(base, walls, (cell - 1).max(0), reach, !seen && x > 0);
  const b = visit(a, walls, (cell + 1).min(249999), reach, !seen && x < 499);
  const c = visit(b, walls, (cell - side).max(0), reach, !seen && y > 0);
  return visit(c, walls, (cell + side).min(249999), reach, !seen && y < 499);
};

const solve = (seed: Int): string => {
  const made = scatter({ walls: filled(cellsInGrid, false), seed: seed }, 0);
  const walls = made.walls.set(0, false).set(249999, false);
  const found = run({ heap: list<Int>().append(estimate(0) * scaled), cost: filled(cellsInGrid, 1000000000).set(0, 0), done: filled(cellsInGrid, false), expanded: 0 }, walls);
  return `${found.cost.at(249999).show()} ${found.expanded.show()}`;
};
export const main: Main = print(solve(1), solve(7), solve(11));
