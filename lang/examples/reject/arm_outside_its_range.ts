// expect: 11 is outside 1 to 10
const o: Option<Int> = some(1);
const v: Between<1, 10> = match(o, { some: (_): Between<1, 10> => 11, none: (): Between<1, 10> => 1 });
export const main: Main = print(v);
