// expect: has no `day`
const p = regex("(?<year>\\d+)");
export const main: Main = print(p.parse("1").map((d) => d.day).orElse(0));
