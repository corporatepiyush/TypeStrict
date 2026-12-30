const first = <T>(xs: List<T>, fallback: T): T => xs.get(0).orElse(fallback);
const twice = <T>(f: (x: T) => T, x: T): T => f(f(x));
export const main: Main = print(first(list("z", "y"), "none"), first(list<Int>(), 9).show(), twice((n: Int) => n * 3, 7).show(), twice((s: string) => s + "!", "hi"));
