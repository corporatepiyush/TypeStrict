// expect: "A" already names a newtype or service; a second definition could forge it
const a = newtype<Int, "A">("A", (n) => n > 0);
const b = newtype<Int, "A">("A", (n) => true);
export const main: Main = print(a.parse(1).map(() => "a").orElse(""), b.parse(1).map(() => "b").orElse(""));
