// expect: expected `Natural`, but this is `Int`
const f = (n: Int): IO<Unit, never, "clock"> => sleep(n);
export const main: Main = f(1);
