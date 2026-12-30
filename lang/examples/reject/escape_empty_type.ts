// expect: only plain data may leave a scope
type Box = {};
const hide = (x: Box): Box => x;
export const main: Main = reading("x.txt", (f) => pure(hide(f.readText()))).map((_) => unit).recover((_) => print("e"));
