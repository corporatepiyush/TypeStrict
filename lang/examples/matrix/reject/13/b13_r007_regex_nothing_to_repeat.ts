// expect: missing argument to repetition operator: `*`
const r = regex("*a");
export const main: Main = print(show(r.parse("a")));
