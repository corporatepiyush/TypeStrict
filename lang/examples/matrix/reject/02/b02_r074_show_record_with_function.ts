// expect: only data can be shown: this holds a function, a secret or a handle
export const main: Main = print(show({ g: (x: Int): Int => x }));
