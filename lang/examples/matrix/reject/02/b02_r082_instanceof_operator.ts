// expect: `instanceof` does not exist
const f = (x: List<Int>): boolean => x instanceof List;
export const main: Main = print(f(list(1)));
