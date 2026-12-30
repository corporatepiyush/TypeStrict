// expect: this stream may never end: `take` a number of items first
export const main: Main = print(countFrom(0).fold(0, (a, b) => a + b));
