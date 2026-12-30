// expect: the range is empty
export const main: Main = print(between<10, 1>(5).map((n) => n.show()).orElse("-"));
