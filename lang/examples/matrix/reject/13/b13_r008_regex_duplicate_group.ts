// expect: two groups are named `a`
const r = regex("(?<a>x)(?<a>y)");
export const main: Main = print(show(r.parse("a")));
