// expect: cannot see that
export const f = (n: Int): Total<Int> => n === 0 ? 1 : f(n - 1);
