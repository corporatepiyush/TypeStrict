// expect: a library value cannot stand where
type Sneaky = { attempt: () => Sneaky };
const hide = (x: Sneaky): Sneaky => x;
export const main: Main = reading("x.txt", (f) => pure(hide(f.readText()))).map((_) => unit).recover((_) => print("e"));
