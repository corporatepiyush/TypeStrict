// expect: a case is not handled: "y"
type D = "x" | "y";
const f = (d: D): Int => match(d).case("x", (_) => 1).end();
export const main: Main = print(f("y"));
