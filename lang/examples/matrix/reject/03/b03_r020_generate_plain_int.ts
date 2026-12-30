// expect: expected `Natural`, but this is `Int`
const f = (n: Int): Int => generate(n, (i) => i).len();
export const main: Main = print(f(2));
