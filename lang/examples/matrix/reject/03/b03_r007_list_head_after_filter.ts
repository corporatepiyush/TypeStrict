// expect: only a `NonEmptyList` has `head`
const f = (l: NonEmptyList<Int>): Int => l.filter((x) => x > 0).head();
export const main: Main = print(f(nonEmpty(1)));
