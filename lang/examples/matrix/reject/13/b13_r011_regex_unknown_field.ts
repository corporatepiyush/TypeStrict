// expect: `{ a: string
const r = regex("(?<a>x)");
export const main: Main = print(r.parse("x").map((v) => v.b).orElse(""));
