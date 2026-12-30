// expect: a filter on an endless stream says how many items in a row it may reject: `filter(keep,
const f = (n: Int): Total<Int> => countFrom(0).filter((x) => x < 0).take(1).fold(n, (a, x) => a + x);
export const main: Main = print(f(1).show());
