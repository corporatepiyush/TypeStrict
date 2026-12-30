// expect: one literal is required
const a = vec<[Int, Int] | [Int]>(1);
const b = vec<[Int, Int] | [Int]>(1, 2);
export const main: Main = print(b.check(1).map((i) => a.get(i).show()).orElse("-"));
