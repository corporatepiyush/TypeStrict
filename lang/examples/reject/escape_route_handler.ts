// expect: only plain data may leave a scope
export const main: Main = reading("x.txt", (f) => pure(route("GET", "/", (_p, _r) => f.readText().map((s) => ({ status: 200, body: s })).recover((_) => pure({ status: 500, body: "" })))))
  .map((_) => unit).recover((_) => print("e"));
