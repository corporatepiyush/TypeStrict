// expect: is read as a list, not a tuple
export const main: Main = print(show(iterate([0, 1], ([a, b]) => [b, a + b]).take(3).toList()));
