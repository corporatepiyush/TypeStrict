// expect: the length must be one known number
const a = vec<Int[]>(1);
const b = vec<Int[]>(1, 2);
export const main: Main = print(b.check(1).map((i) => a.get(i).show()).orElse("-"));
