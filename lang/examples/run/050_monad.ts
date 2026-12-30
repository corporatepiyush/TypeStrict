const doubled = optionMonad.andThen(some(4), (n) => some(n + n));
const pairs = listMonad.andThen(list("a", "b"), (s) => list(s + "1", s + "2"));
export const main: Main = print(doubled.map((v) => v.show()).orElse("none"), join(pairs, " "), join(listMonad.map(list(1, 2), (n) => (n * 10).show()), " "));
