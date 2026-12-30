// expect: makes up only what a schema can read
export const main: Main = print(show(counterexample((f: (n: Int) => Int) => f(1) > 0)));
