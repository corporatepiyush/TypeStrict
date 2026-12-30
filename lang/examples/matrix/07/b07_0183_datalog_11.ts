import { fixpoint, joinOn } from "std/logic";
type Edge = [Int, Int];
const paths = (edges: List<Edge>): List<Edge> => fixpoint(derive<Edge>(), edges, (_all, fresh) => joinOn(intOrd, fresh, edges, (a) => a[1], (b) => b[0], (a, b): Edge => [a[0], b[1]]));
export const main: Main = Do(function* () {
const edges = list<Edge>([3, 0], [6, 6], [3, 0], [4, 7], [8, 4], [5, 3]);
  yield* print(show(paths(edges)));
  yield* print(paths(edges).len());
  yield* print(paths(paths(edges)) === paths(edges));
  yield* print(joinOn(intOrd, edges, edges, (a) => a[1], (b) => b[0], (a, b) => a[0] * 100 + b[1]).len());
  return yield* print(show(joinOn(intOrd, edges, edges, (a) => a[1], (b) => b[0], (a, b) => a[0] * 100 + b[1]).sorted()));
});
