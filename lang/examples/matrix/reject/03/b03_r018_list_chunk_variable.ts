// expect: expected `Positive`, but this is `Int`
const f = (n: Int): List<List<Int>> => list(1).chunk(n);
export const main: Main = print(show(f(2)));
