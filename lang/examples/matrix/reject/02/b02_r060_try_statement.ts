// expect: `try` does not exist
const f = (x: Int): Int => { try { return x; } catch (e) { return 0; } };
export const main: Main = print(f(1));
