// expect: only plain data can be stored
export const main: Main = reading("x.txt", (f) => atomically(ref(f)).map((_) => unit)).recover((_) => print("e"));
