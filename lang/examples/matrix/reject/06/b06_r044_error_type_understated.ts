// expect: expected `IO<Int>`, but this is `IO<Int, Bad, never>` (inside them, `Bad` is not `never`)
type Bad = { tag: "bad" };
const risky = (n: Int): IO<Int, Bad, never> => n > 0 ? pure(n) : fail({ tag: "bad" });
const f = (): IO<Int> => risky(1);
export const main: Main = f().andThen((x) => print(x));
