// expect: "Even" already names a newtype or service
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const weak = newtype<Int, "Even">("Even", (n) => n === n);
export const main: Main = print(even.parse(1).map((x) => x.unwrap()).orElse(0), weak.parse(1).map((x) => x.unwrap()).orElse(0));
