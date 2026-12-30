// expect: a regular expression is written as a literal
const source = "a+";
const p = regex(source);
export const main: Main = print(p.parse("a").map((_) => 1).orElse(0));
