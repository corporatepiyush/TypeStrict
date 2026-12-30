// expect: only plain data can be stored
export const main: Main = reading("x.txt", (f) => atomically(ref(some(f))).map((_) => unit)).map((_) => unit).recover((_) => print("e"));
