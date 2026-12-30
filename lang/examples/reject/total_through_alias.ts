// expect: written only as the result
type T<R> = Total<R>;
const loop = (n: Int): T<Int> => loop(n);
export const main: Main = print(text(true));
export const f = (): Int => loop(1);
