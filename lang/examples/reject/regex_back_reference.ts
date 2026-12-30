// expect: invalid escape sequence
const p = regex("(a)\\1");
export const main: Main = print(p.parse("aa").map((_) => 1).orElse(0));
