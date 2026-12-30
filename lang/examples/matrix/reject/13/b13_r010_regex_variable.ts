// expect: a regular expression is written as a literal, `regex("...")`, so that it can be checked
const f = (p: string): boolean => match(regex(p).parse("a"), { some: () => true, none: () => false });
export const main: Main = print(f("a"));
