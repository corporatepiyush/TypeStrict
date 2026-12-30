const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const halve = (n: Refined<Int, "Even">): Int => n.unwrap() / 2;
export const main: Main = print(join(list(1, 2, 3, 4).map((n) => even.parse(n).map(halve).map((h) => h.show()).orElse("odd")), ","));
