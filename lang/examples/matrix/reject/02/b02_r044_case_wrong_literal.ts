// expect: this case can never match: it is covered above, or is not a shape of the value
type D = "x" | "y";
const f = (d: D): Int => match(d).case("z", (_) => 1).else((_) => 0);
export const main: Main = print(f("y"));
