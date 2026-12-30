// expect: a newtype or service needs one literal name
const f = (name: string): Int => newtype<Int, string>(name, (n) => true).parse(1).map((x) => x.unwrap()).orElse(0);
export const main: Main = print(f("a"));
