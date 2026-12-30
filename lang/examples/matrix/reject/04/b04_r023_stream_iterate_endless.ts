// expect: this stream may never end: `take` a number of items first
export const main: Main = print(iterate(1, (x) => x).toList().len());
