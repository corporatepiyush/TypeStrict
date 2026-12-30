// Seeded points in a square, shared by the spatial structures.
export type Point = { x: Int; y: Int; id: Int };
export const side = 100000;
const step_ = (s: Int): Int => (s * 1103515245 + 12345) % 2147483648;
export const point = (i: Int): Point => {
  const a = step_(i * 2 + 1);
  const b = step_(step_(a));
  return { x: step_(a).shiftRight(8) % 100000, y: b.shiftRight(8) % 100000, id: i };
};
export const squared = (a: Point, x: Int, y: Int): Int => {
  const dx = a.x - x;
  const dy = a.y - y;
  return dx * dx + dy * dy;
};
