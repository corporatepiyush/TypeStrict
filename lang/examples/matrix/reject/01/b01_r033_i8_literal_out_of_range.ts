// expect: 128 does not fit in `Integer<"i8">`
const x: Integer<"i8"> = 128;
export const main: Main = print(x);
