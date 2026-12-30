// expect: the range is empty
export const main: Main = print(between<5, 1>(3).orElse(1));
