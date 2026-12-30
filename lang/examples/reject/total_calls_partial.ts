// expect: which is recursive and does not
const spin = (n: Int): Int => spin(n);
export const f = (n: Int): Total<Int> => spin(n);
