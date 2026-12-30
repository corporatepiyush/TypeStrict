// expect: only plain data may leave a scope
export const main: Main = reading("x.txt", (f) => pure(ok<IO<string, FileError, "fs">, string>(f.readText()))).map((_) => unit).recover((_) => print("e"));
