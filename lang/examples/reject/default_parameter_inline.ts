// expect: a parameter has no default value
export const main: Main = print(list(1).map((x = 2) => x).len().show());
