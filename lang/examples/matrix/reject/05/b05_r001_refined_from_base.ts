// expect: this has not been checked: a checked "Even" is needed, not a plain `Int`
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const f = (e: Refined<Int, "Even">): Int => e.unwrap();
export const main: Main = print(f(2), even.parse(1).map((x) => x.unwrap()).orElse(0));
