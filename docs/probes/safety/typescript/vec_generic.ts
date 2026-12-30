// Run-time lengths told apart by a callback-scoped type parameter.
declare const len: unique symbol;
type Vec<N> = { readonly xs: number[]; readonly [len]: (n: N) => N };
function withVec<R>(xs: number[], k: <N>(v: Vec<N>) => R): R { return k({ xs } as Vec<unknown>); }
function zip<N>(a: Vec<N>, b: Vec<NoInfer<N>>) { return a.xs.map((x, i) => [x, b.xs[i]]); }
withVec([1, 2], <N,>(a: Vec<N>) => withVec([1, 2, 3], <M,>(b: Vec<M>) => zip(a, b)));
export {};
