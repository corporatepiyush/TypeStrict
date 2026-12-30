// expect: every branch must use
export const f = (b: boolean, t: Once<Int>): Int => b ? t.take() : 0;
