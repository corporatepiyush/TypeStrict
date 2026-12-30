// expect: is not checked
export const f = (n: Int): Total<Int> => n <= 0 ? 1 : g(n - 1);
const g = (n: Int): Total<Int> => f(n + 1);
