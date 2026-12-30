// expect: only plain data may leave a scope
export const main: Main = reading("x.txt", (f) => pure(view(list(f.readText())))).map((_) => unit).recover((_) => print("e"));
