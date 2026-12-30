// expect: a type parameter cannot be named `rt`
const same = <rt>(x: rt): rt => x;
export const main: Main = print(same("a"));
