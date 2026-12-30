const W: Between<8, 8> = 8;
const H: Between<8, 8> = 8;
type Board = List<boolean>;
const at = (b: Board, x: Int, y: Int): boolean => b.get(((y + H) % H) * W + ((x + W) % W)).orElse(false);
const around = (b: Board, x: Int, y: Int): Int => list(-1, 0, 1).flatMap((dy) => list(-1, 0, 1).map((dx) => dx === 0 && dy === 0 ? 0 : at(b, x + dx, y + dy) ? 1 : 0)).sum();
const step = (b: Board): Board => range(0, W * H).map((i) => {
  const n = around(b, i % W, i / W);
  return n === 3 || n === 2 && at(b, i % W, i / W);
});
const draw = (b: Board): string => join(range(0, H).map((y) => join(range(0, W).map((x) => at(b, x, y) ? "#" : "."), "")), "/");
const all = Do(function* () {
  const boards = stream(list(0, 1, 2, 3)).scan(list<boolean>(false, true, true, false, true, true, false, true, false, true, false, true, false, true, false, false, true, false, false, false, true, true, false, false, false, true, true, false, false, true, false, false, true, false, true, false, true, true, false, false, false, true, true, false, true, false, false, false, false, false, false, false, false, false, true, false, false, true, true, false, false, true, true, false), (b, i) => i === 0 ? b : step(b)).toList();
  return yield* print(join(boards.map(draw), "\n"));
});
export const main: Main = all;
