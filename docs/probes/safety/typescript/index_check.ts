// A run-time bounds check does not give the compiler a proof.
function at(xs: number[], i: number): number {
  if (i >= 0 && i < xs.length) return xs[i];
  return 0;
}
export { at };
