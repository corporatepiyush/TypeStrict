// expect: cannot be stored
export const f = (t: Once<Int>): List<Once<Int>> => list(t);
