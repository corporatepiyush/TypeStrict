// expect: invalid escape sequence: `\1`
const r = regex("(?<a>x)\\1");
export const main: Main = print(show(r.parse("a")));
