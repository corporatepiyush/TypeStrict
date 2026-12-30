// expect: may never end
export const main: Main = print(countFrom(0).takeWhile((n) => n < 5).toList().len().show());
