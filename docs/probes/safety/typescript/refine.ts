// Refinement by brand + guard: the compiler trusts the guard's body.
type Port = number & { readonly __port: true };
function isPort(n: number): n is Port { return true; }
const n = -1;
if (isPort(n)) console.log("port =", n);
export {};
