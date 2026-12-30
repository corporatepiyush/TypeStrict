// expect: a `Once` value cannot be stored: this is `{ k: Once<Int>
const f = (o: Once<Int>): Int => ({ k: o }).k.take();
export const main: Main = print(f(once(1)));
