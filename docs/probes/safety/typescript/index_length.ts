// Literal indexes can be proven in type-level code; a run-time number cannot.
type Lt<I extends number, N extends number, C extends unknown[] = []> =
  number extends I ? false : C["length"] extends N ? false : C["length"] extends I ? true : Lt<I, N, [...C, 0]>;
function append<A extends unknown[], B extends unknown[]>(a: [...A], b: [...B]): [...A, ...B] { return [...a, ...b]; }
const three: 3 = append([1, 2], [3]).length;
const yes: Lt<1, 3> = true;
const no: Lt<5, 3> = false;
const runtime: Lt<number, 3> = false;
console.log("type-checked", three);
export { three, yes, no, runtime };
