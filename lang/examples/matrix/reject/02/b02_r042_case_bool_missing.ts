// expect: a case is not handled: false
const f = (b: boolean): Int => match(b).case(true, (_) => 1).end();
export const main: Main = print(f(true));
