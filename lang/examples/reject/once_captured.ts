// expect: cannot capture
export const f = (t: Once<Int>): List<Int> => list(1).map((x) => x + t.take());
