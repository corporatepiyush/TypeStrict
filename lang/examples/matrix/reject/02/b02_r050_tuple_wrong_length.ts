// expect: expected `[Int, Int]`, but this is `[Int, Int, Int]`
const f = (t: [Int, Int]): Int => t[0];
export const main: Main = print(f([1, 2, 3]));
