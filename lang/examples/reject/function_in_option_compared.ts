// expect: these cannot be compared
const f = (n: Int): Int => n + 1;
const a: Option<(n: Int) => Int> = some(f);
export const main: Main = print(a === a);
