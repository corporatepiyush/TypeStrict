// expect: missing closing ): `(?<a>x`
const r = regex("(?<a>x");
export const main: Main = print(show(r.parse("a")));
