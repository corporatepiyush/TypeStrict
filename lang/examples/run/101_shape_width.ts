type A = { x: Int };
type B = { x: Int; y: Int };
const getX = (a: A): Int => a.x;
const b: B = { x: 1, y: 2 };
export const main: Main = print(getX(b).show());
