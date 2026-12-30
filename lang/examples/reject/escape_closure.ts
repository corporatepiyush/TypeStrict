// expect: only plain data may leave a scope
export const main: Main = reading("a", (file) => pure(() => file.readText())).andThen((w) => w().andThen((t) => print(t))).recover(() => print("e"));
