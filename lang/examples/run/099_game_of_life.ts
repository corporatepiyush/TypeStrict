const size = 8;
const wrap = (v: Int): Int => (v + size) % 8;
const alive = (board: List<boolean>, x: Int, y: Int): boolean => board.get(wrap(y) * size + wrap(x)).orElse(false);
const offsets = list(-1, 0, 1);
const neighbours = (board: List<boolean>, x: Int, y: Int): Int => offsets.fold(0, (acc, dy) =>
  offsets.fold(acc, (n, dx) => !(dx === 0 && dy === 0) && alive(board, x + dx, y + dy) ? n + 1 : n));
const step = (board: List<boolean>): List<boolean> => range(0, 64).map((i) => {
  const x = i % 8;
  const y = i / 8;
  const n = neighbours(board, x, y);
  return n === 3 || n === 2 && alive(board, x, y);
});
const glider = range(0, 64).map((i) => i === 1 || i === 10 || i === 16 || i === 17 || i === 18);
const final = range(0, 32).fold(glider, (b, g) => step(b));
const show = (board: List<boolean>): string => join(range(0, 64).filter((i) => board.get(i).orElse(false)).map((i) => i.show()), ",");
export const main: Main = print(show(glider), "->", show(final));
