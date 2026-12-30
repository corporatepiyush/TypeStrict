// expect: `delete` does not exist: values never change
const f = (d: Dict<Int, Int>): boolean => delete d[0];
export const main: Main = print(f(dict<Int, Int>()));
