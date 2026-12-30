// expect: which is missing
const p = regex("\\Q(?<a>x)");
export const main: Main = print(p.parse("x").map((d) => d.a).orElse("none"));
