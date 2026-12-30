const adder = (n: Int): ((m: Int) => Int) => (m) => m + n;
const compose = <A, B, C>(f: (a: A) => B, g: (b: B) => C): ((a: A) => C) => (a) => g(f(a));
const h = compose(adder(1), (x: Int) => "v" + x.show());
export const main: Main = print(h(4));
