// expect: missing closing ]: `[a-z`
const r = regex("[a-z");
export const main: Main = print(show(r.parse("a")));
