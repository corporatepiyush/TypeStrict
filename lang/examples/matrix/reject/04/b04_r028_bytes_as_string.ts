// expect: expected `string`, but this is `Bytes`
const f = (s: Bytes): Int => g(s);
const g = (s: string): Int => s.length();
export const main: Main = print(f(utf8("a")));
