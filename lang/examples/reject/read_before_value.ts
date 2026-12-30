// expect: has no value yet
const f = (): Int => later;
const early = f();
const later = 7;
export const main: Main = print(early.show());
