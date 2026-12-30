// expect: exactly once
export const f = (t: Once<Int>): Int => t.take() + t.take();
