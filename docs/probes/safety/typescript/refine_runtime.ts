// Control for refine_literal: a run-time number passes the same type-level check.
type Positive<N extends number> = `${N}` extends `-${string}` | "0" ? never : N;
function listen<N extends number>(p: N & Positive<N>) { console.log("listening on", p); }
const fromNetwork: number = Number("-1");
listen(fromNetwork);
export {};
