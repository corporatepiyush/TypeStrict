// expect: expected `Natural`, but this is `Int`
const g = (n: Natural): Int => n;
const f = (n: Int): Int => g(n);
export const main: Main = print(f(3));
