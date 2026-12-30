type Cfg = { server: { host: string; ports: List<Int> }; debug: Option<boolean> };
const codec = schema<Cfg>();
const text_ = codec.encode({ server: { host: "h", ports: list(1, 2) }, debug: none<boolean>() });
export const main: Main = writing("c.json", (f) => f.write(text_).andThen(() => f.read())).andThen((raw) =>
  match(codec.decode(raw), { ok: (c) => print(c.value.server.host, c.value.server.ports.len().show(), c.value.debug.orElse(true)), err: (e) => print(e.error.tag === "missing" ? "m" : "other") }))
  .recover(() => print("io"));
