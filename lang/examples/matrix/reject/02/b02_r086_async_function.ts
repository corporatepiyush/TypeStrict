// expect: `async` does not exist
const f = async (x: Int): Int => x;
export const main: Main = print(f(1));
