// expect: write the text itself here
const f = (s: string): IO<Unit, never, "net" | "console"> => withServer(router(route("GET", s, (_p, _r) => pure({ status: 200, body: "" }))), (u) => get(u).map((_) => unit)).recover((_) => print("e"));
export const main: Main = f("/a");
