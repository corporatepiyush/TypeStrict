// expect: holds a function that cannot be checked
type Box = { readonly f: (n: Int) => Int };
const bad = (b: Box, n: Int): Total<Int> => n <= 0 ? 0 : b.f(n) + bad(b, n - 1);
export const main: Main = print(bad({ f: (x) => x }, 3).show());
