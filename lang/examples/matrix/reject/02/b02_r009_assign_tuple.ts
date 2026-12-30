// expect: assignment does not exist: values never change
const f = (t: [Int, Int]): Int => { t[0] = 5; return t[0]; };
export const main: Main = print(f([1, 2]));
