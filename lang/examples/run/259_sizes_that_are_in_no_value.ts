const first = <N extends number>(v: Vec<Int, N>): Int => v.check(0).map((j) => v.get(j)).orElse(-1);
export const main: Main = print(withVec(list(7, 8), (v) => first(v)));
