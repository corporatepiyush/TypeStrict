// Control: two different literal lengths are rejected.
type Vec<N extends number> = { readonly len: N };
const vec = <N extends number>(len: N): Vec<N> => ({ len });
function zip<N extends number>(a: Vec<N>, b: Vec<NoInfer<N>>) { console.log(a.len, b.len); }
zip(vec(2), vec(3));
export {};
