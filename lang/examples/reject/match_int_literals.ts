// expect: a case is not handled
const f = (n: Int): string => match(n).case(0, (_) => "a").case(1, (_) => "b").end();
export const main: Main = print(f(1));
