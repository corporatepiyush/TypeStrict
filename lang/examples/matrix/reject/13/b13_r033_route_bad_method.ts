// expect: expected `HttpMethod`, but this is `"PUT"`
const h = route("PUT", "/a", (_p, _r) => pure({ status: 200, body: "" }));
export const main: Main = withServer(router(h), (u) => get(u).map((_) => unit)).recover((_) => print("e"));
