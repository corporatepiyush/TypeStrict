// expect: `Int` has no `length`
const r = regex("(?<a>\\d+)");
export const main: Main = print(r.parse("1").map((v) => v.a.length()).orElse(0));
