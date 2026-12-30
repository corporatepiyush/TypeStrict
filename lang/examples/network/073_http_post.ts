type Sum = { a: Int; b: Int };
const sum = schema<Sum>();
const handle = (r: Request): IO<Response> => match(sum.decode(r.body), {
  ok: (o) => pure({ status: 200, body: schema<Int>().encode(o.value.a + o.value.b) }),
  err: () => pure({ status: 400, body: "bad request" }),
});
const ask = (url: string, doc: string): IO<Unit, never, "net" | "console"> => post(url, doc)
  .andThen((raw) => match(schema<Int>().decode(raw), { ok: (o) => print(doc, "->", o.value.show()), err: () => print("bad") }))
  .recover((e) => match(e, { status: (s) => print(doc, "-> status", s.code.show()), unreachable: () => print("unreachable"), timeout: () => print("timeout") }));
export const main: Main = withServer(handle, (url) => ask(url, "{\"a\":2,\"b\":3}").andThen(() => ask(url, "{\"a\":2}")))
  .recover(() => print("server error"));
