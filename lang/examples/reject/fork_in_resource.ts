// expect: open a `scoped` there instead
export const main: Main = scoped((s) => reading("a", (f) => s.fork(f.readText()).map(() => unit))).recover(() => print("e"));
