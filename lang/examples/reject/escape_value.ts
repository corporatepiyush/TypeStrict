// expect: only plain data may leave a scope
export const main: Main = reading("a", (file) => pure(file.read())).andThen((w) => w.map(() => unit)).recover(() => print("e"));
