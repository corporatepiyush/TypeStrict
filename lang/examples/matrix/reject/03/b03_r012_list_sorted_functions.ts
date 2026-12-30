// expect: a `List<(x: Int) => Int>` has no order of its own
export const main: Main = print(list((x: Int): Int => x).sorted().len());
