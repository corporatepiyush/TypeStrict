// expect: expected `Positive`, but this is `Int`
const f = (n: Int): IO<Int, never, "random"> => randomBelow(n);
export const main: Main = f(1).andThen((x) => print(x));
