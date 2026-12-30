// expect: `outcome` is declared and never used; remove it, or `ignore(...)` its value
const outcome = err<string>("disk full");
export const main: Main = print("x");
