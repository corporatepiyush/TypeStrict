// A generic function inspects and invents values, breaking parametricity.
function id<T>(x: T): T {
  if (typeof x === "number") return (x + 1) as T;
  return x;
}
console.log("id(1) =", id(1));
export {};
