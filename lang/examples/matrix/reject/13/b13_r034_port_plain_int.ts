// expect: this has not been checked
const f = (n: Int): IO<Unit, never, "net" | "console"> => serve(n, (_r) => pure({ status: 200, body: "" })).recover((_) => print("e"));
export const main: Main = f(80);
