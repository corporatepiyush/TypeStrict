const compose = <A, B, C>(f: (a: A) => B, g: (b: B) => C): (a: A) => C => (a) => g(f(a));
const addOne = (n: Int): Int => n + 1;
const show = (n: Int): string => "<" + n.show() + ">";
const both_ = compose(addOne, show);
export const main: Main = print(both_(1), join(list(5, 6).map(both_), ""));
