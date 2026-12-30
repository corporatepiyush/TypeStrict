// expect: optional values do not exist
const f = (a?: Int): Int => 1;
export const main: Main = print(f());
