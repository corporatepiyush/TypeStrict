// expect: a case is not handled: [false, false]
const f = (p: [boolean, boolean]): Int => match(p).case([true, anything], (_) => 1).case([false, true], (_) => 2).end();
export const main: Main = print(f([true, true]));
