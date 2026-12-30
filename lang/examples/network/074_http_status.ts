const handle = (r: Request): IO<Response> => pure({ status: r.path === "/ok" ? 200 : r.path === "/missing" ? 404 : 500, body: "\"x\"" });
const hit = (url: string): IO<Unit, never, "net" | "console"> => get(url)
  .andThen(() => print("200"))
  .recover((e) => match(e, { status: (s) => print(s.code.show()), unreachable: () => print("unreachable"), timeout: () => print("timeout") }));
export const main: Main = withServer(handle, (url) => hit(url + "/ok").andThen(() => hit(url + "/missing")).andThen(() => hit(url + "/boom")))
  .recover(() => print("server error"));
