const reply = (body: string): IO<Response> => pure({ status: 200, body: body });
const fetch = (url: string): IO<string, NetError | DecodeError, "net"> => get(url)
  .andThen((raw) => match(schema<string>().decode(raw), { ok: (o) => pure(o.value), err: (e) => fail<DecodeError>(e.error) }));
const paths = list("/a", "/b", "/c", "/d", "/e");
export const main: Main = withServer((r) => reply(schema<string>().encode("page " + r.path)), (url) => parallel(paths, (p) => fetch(url + p)))
  .andThen((pages) => print(join(pages, ", ")))
  .recover(() => print("failed"));
