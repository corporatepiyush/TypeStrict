// expect: these two vectors may have different lengths; `.sameLength(other)` checks
export const f = (a: List<Int>, b: List<Int>): Int =>
  withVec(a, (x) => withVec(b, (y) => x.zip(y).toList().len()));
