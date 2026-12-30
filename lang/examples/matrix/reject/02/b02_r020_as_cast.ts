// expect: `as` does not exist: it would overrule the checker
const f = (a: Int): string => a as string;
export const main: Main = print(f(1));
