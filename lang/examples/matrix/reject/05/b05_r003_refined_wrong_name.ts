// expect: expected `(value: Refined<Int, "Odd">) => Int`, but this is `(e: Refined<Int, "Even">) => Int` (inside them, `"Even"` is not `"Odd"`)
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const odd = newtype<Int, "Odd">("Odd", (n) => n % 2 !== 0);
const f = (e: Refined<Int, "Even">): Int => e.unwrap();
export const main: Main = print(odd.parse(3).map(f).orElse(0), even.parse(2).map(f).orElse(0));
