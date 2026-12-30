// expect: integers of different sizes do not mix: `Integer<"u64">` where `Int` is needed
const g = (n: Int): Int => n;
const f = (b: Integer<"u64">): Int => g(b);
export const main: Main = print(f(1));
