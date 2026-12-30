// expect: only data can be shown
const s = <T>(x: T): string => show(x);
export const main: Main = print(s((n: Int): Int => n), s(untrustedOf(utf8("raw"))), s(list(print(1))));
