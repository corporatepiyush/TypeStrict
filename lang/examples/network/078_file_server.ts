const serveFile = (r: Request): IO<Response, never, "fs"> => reading("page" + r.path.replace("/", "") + ".txt", (f) => f.readText())
  .map((body) => ({ status: 200, body: schema<string>().encode(body) }))
  .recover(() => pure({ status: 404, body: "none" }));
const show = (url: string): IO<Unit, never, "net" | "console"> => get(url)
  .andThen((raw) => match(schema<string>().decode(raw), { ok: (o) => print(o.value), err: () => print("?") }))
  .recover(() => print("not found"));
export const main: Main = writing("page_home.txt", (f) => f.write("unused"))
  .andThen(() => withServer(serveFile, (url) => show(url + "/_home").andThen(() => show(url + "/_nope"))))
  .recover(() => print("failed"));
