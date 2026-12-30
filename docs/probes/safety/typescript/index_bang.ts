// The one-character way around noUncheckedIndexedAccess.
const xs: number[] = [1];
const y: number = xs[5]!;
console.log("y =", y);
export {};
