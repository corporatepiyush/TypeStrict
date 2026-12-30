// A grid of floats has its shape in its type, so a product of the wrong shapes is refused.
const a = gridOf(2, 3, (i, j) => (i * 3 + j + 1).toFloat());
const b = gridOf(3, 2, (i, j) => (i * 2 + j + 7).toFloat());
const c = a.mul(b);
const show = (cells: List<number>): string => join(cells.map((x) => text(x)), " ");
export const main: Main = print(show(c.cells()), c.sum(), show(a.transposed().cells()), show(c.plus(c).cells()));
