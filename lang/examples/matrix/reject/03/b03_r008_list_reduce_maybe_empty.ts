// expect: only a `NonEmptyList` has `reduce`
export const main: Main = print(list(1).reduce((a, b) => a + b));
