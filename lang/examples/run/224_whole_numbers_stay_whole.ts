// A whole number is an integer wherever no `number` is asked for, inside `print` too.
const id = <T>(x: T): T => x;
export const main: Main = print(
  7 / 2, id(7 / 2), show(list(7 / 2)), 9007199254740992 + 1,
  list(1, 2, 3).fold(0, (a, x) => a * 10 + x), 2.5 + 1.0,
);
