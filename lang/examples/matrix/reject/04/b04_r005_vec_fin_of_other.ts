// expect: expected `Fin<3>`, but this is `Fin<2>` (inside them, `3` is not `2`)
const f = (i: Int): Int => vec(1, 2).check(i).map((j) => vec(1, 2, 3).get(j)).orElse(0);
export const main: Main = print(f(0));
