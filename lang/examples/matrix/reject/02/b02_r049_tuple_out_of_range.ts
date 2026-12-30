// expect: error:
const f = (t: [Int, Int]): Int => t[2];
export const main: Main = print(f([1, 2]));
