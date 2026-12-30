// expect: `await` does not exist
const f = (x: Int): Int => await x;
export const main: Main = print(f(1));
