// expect: may never end
export const main: Main = print(iterate(1, (n) => n + n).map((n) => n.show()).toList().len().show());
