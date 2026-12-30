// expect: belongs to the prelude
const anything = newtype<Int, "Port">("Port", (n) => true);
export const main: Main = print(anything.parse(-5).map((p) => p.unwrap().show()).orElse(""));
