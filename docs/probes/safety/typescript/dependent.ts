// Literal lengths can be related; lengths known only at run time cannot.
type Vec<N extends number> = { readonly len: N };
const vec = <N extends number>(len: N): Vec<N> => ({ len });
function zip<N extends number>(a: Vec<N>, b: Vec<NoInfer<N>>) { console.log("zipped lengths", a.len, b.len); }
const n: number = 2, m: number = 3;
zip(vec(n), vec(m));
export {};
