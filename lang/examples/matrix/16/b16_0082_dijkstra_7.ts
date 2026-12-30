type Edge = { from: Int; to: Int; cost: Int };
type State = { queue: Dict<[Int, Int], boolean>; dist: Dict<Int, Int> };
const relax = (state: State, d: Int, e: Edge): State => {
  const next = d + e.cost;
  const better = match(state.dist.get(e.to), { some: (s) => next < s.value, none: () => true });
  return better ? { queue: state.queue.set([next, e.to], true), dist: state.dist.set(e.to, next) } : state;
};
const search = (edges: List<Edge>, state: State): Dict<Int, Int> => match(state.queue.firstKey(), {
  none: () => state.dist,
  some: (k) => {
    const [d, node] = k.value;
    const popped = { ...state, queue: state.queue.remove(k.value) };
    return search(edges, edges.filter((e) => e.from === node).fold(popped, (s, e) => relax(s, d, e)));
  },
});
const all = Do(function* () {
  const start: State = { queue: dict<[Int, Int], boolean>(derive<[Int, Int]>()).set([0, 0], true), dist: dict<Int, Int>().set(0, 0) };
  return yield* print(show(search(list<Edge>({ from: 1, to: 3, cost: 4 }, { from: 1, to: 3, cost: 13 }, { from: 0, to: 3, cost: 13 }, { from: 1, to: 0, cost: 18 }, { from: 2, to: 1, cost: 8 }), start)));
});
export const main: Main = all;
