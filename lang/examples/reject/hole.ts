// expect: a hole: write a `Int` here
const f = (n: Int): Int => hole<Int>();
export const main: Main = print(f(1));
