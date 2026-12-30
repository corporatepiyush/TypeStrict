const app = router(
  route("GET", "/users/:id", (p) => pure({ status: 200, body: "user " + p.id })),
  route("GET", "/users/:id/posts/:post", (p) => print("asked").map(() => ({ status: 200, body: p.id + "/" + p.post }))),
  route("POST", "/echo", (p, request) => pure({ status: 200, body: request.method })),
);
const show = (url: string): IO<string, never, "net"> => get(url).map((raw) => "ok").recover((e) => pure(match(e, { status: (s) => s.code.show(), timeout: () => "timeout", unreachable: () => "unreachable" })));
export const main: Main = withServer(app, (url) => get(url + "/users/7").andThen((raw) => print(match(schema<string>().decode(raw), { ok: (v) => v.value, err: () => "not json" })))
  .andThen(() => show(url + "/users/7/posts/9")).andThen((r) => print(r))
  .andThen(() => post(url + "/echo", "x")).andThen(() => print("posted"))
  .andThen(() => show(url + "/nope")).andThen((r) => print(r))).recover(() => print("failed"));
