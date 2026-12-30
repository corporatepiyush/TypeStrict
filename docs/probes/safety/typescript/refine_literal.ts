// Type-level check: literals can be rejected, run-time numbers cannot.
type Positive<N extends number> = `${N}` extends `-${string}` | "0" ? never : N;
declare function listen<N extends number>(p: N & Positive<N>): void;
listen(8080);
listen(-1);
listen(0);
declare const fromNetwork: number;
listen(fromNetwork);
export {};
