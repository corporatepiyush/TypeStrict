// expect: 65 is outside 1 to 64
const f = (w: Between<1, 64>): Int => w;
export const main: Main = print(f(65));
