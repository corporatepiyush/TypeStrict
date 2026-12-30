// A branded number, and the cast that walks around it.
type Positive = number & { readonly __brand: "Positive" };
const bad = 0 as Positive;
console.log("positive =", bad);
export {};
