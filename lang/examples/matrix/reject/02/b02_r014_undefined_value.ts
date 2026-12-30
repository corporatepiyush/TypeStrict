// expect: `undefined` does not exist
const f = (o: Option<Int>): Int => o.orElse(1);
export const main: Main = print(f(undefined));
