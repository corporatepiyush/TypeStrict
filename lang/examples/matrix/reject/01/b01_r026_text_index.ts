// expect: there is no index operator
const f = (s: string): string => s[0];
export const main: Main = print(f("abc"));
