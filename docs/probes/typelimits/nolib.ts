const a: Uppercase<"ab"> = "AB";
const k1: unique symbol = Symbol();
const k2: unique symbol = Symbol();
// @ts-expect-error two keys never match
const bad: typeof k1 = k2;
export { a, bad };
