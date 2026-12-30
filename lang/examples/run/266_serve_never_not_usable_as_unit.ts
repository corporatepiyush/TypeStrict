const f = (on: Refined<Int, "Port">): IO<Unit, never, "net" | "console"> => serve(on, (_r) => pure({ status: 200, body: "" })).recover((_) => print("e"));
export const main: Main = match(port.parse(70000), { some: (p) => f(p.value), none: () => print("bad port") });
