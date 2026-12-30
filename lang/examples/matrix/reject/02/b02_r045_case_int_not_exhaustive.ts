// expect: a case is not handled: Int
const f = (n: Int): Int => match(n).case(0, (_) => 1).end();
export const main: Main = print(f(1));
