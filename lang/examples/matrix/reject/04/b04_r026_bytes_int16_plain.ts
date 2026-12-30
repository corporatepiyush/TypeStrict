// expect: integers of different sizes do not mix: `Int` where `Integer<"i16">` is needed
const f = (n: Int): Int => int16be(n).length();
export const main: Main = print(f(1));
