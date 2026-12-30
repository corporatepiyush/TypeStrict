const twice = <T>(f: (x: T) => T, x: T): T => f(f(x));
const pair = <A, B>(a: A, b: B): { first: A; second: B } => ({ first: a, second: b });
export const main: Main = print(twice((n: Int) => n + 1, 1).show(), pair("x", true).first);
