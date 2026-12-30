// One run-time check, written as a guard, then the call type-checks. The guard is trusted.
declare const len: unique symbol;
type Vec<N> = { readonly xs: number[]; readonly [len]: (n: N) => N };
function withVec<R>(xs: number[], k: <N>(v: Vec<N>) => R): R { return k({ xs } as Vec<unknown>); }
function zip<N>(a: Vec<N>, b: Vec<NoInfer<N>>) { return a.xs.map((x, i) => [x, b.xs[i]]); }
function sameLength<N, M>(a: Vec<N>, b: Vec<M>): b is Vec<M> & Vec<N> { return a.xs.length === b.xs.length; }
withVec([1, 2], <N,>(a: Vec<N>) => withVec([3, 4], <M,>(b: Vec<M>) => {
  if (sameLength(a, b)) console.log("zipped", JSON.stringify(zip(a, b)));
}));
export {};
