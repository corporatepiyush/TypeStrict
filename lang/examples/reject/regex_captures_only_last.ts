// expect: is inside a repetition
const p = regex("(?<a>x)+");
export const main: Main = print(p.parse("x").map((_) => 1).orElse(0));
