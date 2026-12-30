// expect: expected `IO<Unit>`, but this is `IO<Unit, never, "console">` (inside them, `"console"` is not `never`)
const f = (): IO<Unit, never, never> => print(1);
export const main: Main = f();
