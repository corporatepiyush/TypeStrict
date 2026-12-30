// expect: invalid named capture: `(?<=a)b`
const r = regex("(?<=a)b");
export const main: Main = print(show(r.parse("a")));
