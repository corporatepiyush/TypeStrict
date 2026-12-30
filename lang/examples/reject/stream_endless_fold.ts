// expect: may never end
export const main: Main = print(countFrom(0).fold(0, (a, n) => a + n).show());
