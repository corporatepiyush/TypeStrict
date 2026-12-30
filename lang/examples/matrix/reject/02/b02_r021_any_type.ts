// expect: `any` does not exist
const f = (a: any): Int => 1;
export const main: Main = print(f(1));
