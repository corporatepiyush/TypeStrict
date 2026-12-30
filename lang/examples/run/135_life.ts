// Conway's game of life on a small torus, printed for a few generations.
const size = 6;
const wrap = (n: Int): Int => (n + size) % 6;
const alive = (board: List<boolean>, x: Int, y: Int): boolean => board.get(wrap(y) * size + wrap(x)).orElse(false);
const offsets = list(-1, 0, 1);
const neighbours = (board: List<boolean>, x: Int, y: Int): Int =>
  offsets.fold(0, (acc, dy) => offsets.fold(acc, (n, dx) =>
    (dx === 0 && dy === 0) || !alive(board, x + dx, y + dy) ? n : n + 1));
const next = (board: List<boolean>): List<boolean> =>
  range(0, 36).map((i) => {
    const x = i % 6;
    const y = i / 6;
    const n = neighbours(board, x, y);
    return n === 3 || (n === 2 && alive(board, x, y));
  });
const draw = (board: List<boolean>): string =>
  join(board.chunk(6).map((row) => join(row.map((c) => c ? "#" : "."), "")), "\n");
const glider = range(0, 36).map((i) => list(1, 8, 12, 13, 14).any((k) => k === i));
const generations = (board: List<boolean>, left: Int): IO<Unit, never, "console"> =>
  left <= 0 ? pure(unit) : print(draw(board) + "\n--").andThen(() => generations(next(board), left - 1));
export const main: Main = generations(glider, 4);
