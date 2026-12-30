// expect: this stream may never end: `take` a number of items first
export const main: Main = print(show(countFrom(0).takeWhile((x) => x < 5).toList()));
