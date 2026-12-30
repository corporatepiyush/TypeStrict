// expect: this is an effect, not a value of type `Int`: return the `IO`, or name its result with `yield*` inside `Do`
const f = (n: Int): Int => print(n);
export const main: Main = print(f(1));
