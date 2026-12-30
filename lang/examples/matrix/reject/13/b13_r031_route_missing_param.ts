// expect: the route "/u/:id" has no `:name`
const h = route("GET", "/u/:id", (p, _r) => pure({ status: 200, body: p.name }));
export const main: Main = withServer(router(h), (u) => get(u).map((_) => unit)).recover((_) => print("e"));
