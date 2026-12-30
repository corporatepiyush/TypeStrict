type Config = { host: string; port: Refined<Int, "Port"> };
const config = schema<Config>();
const describe = (e: DecodeError): string => match(e, {
  syntax: () => "syntax", missing: (m) => "missing " + m.field, unexpected: (u) => "unexpected " + u.field, duplicate: () => "duplicate",
  wrongType: (w) => "wrong type " + w.field, invalid: (i) => "invalid " + i.field, tooLarge: () => "too large",
});
const tryOne = (doc: string): IO<Unit, FileError, "fs" | "console"> => writing("c.json", (f) => f.write(doc))
  .andThen(() => reading("c.json", (f) => f.read()))
  .andThen((raw) => match(config.decode(raw), { ok: (o) => print("ok", o.value.host, o.value.port.unwrap().show()), err: (e) => print(describe(e.error)) }));
const docs = list(
  "{\"host\":\"a\",\"port\":80}", "{\"host\":\"a\"}", "{\"host\":\"a\",\"port\":80,\"admin\":true}",
  "{\"host\":\"a\",\"port\":1,\"port\":2}", "{\"host\":\"a\",\"PORT\":7}", "{\"host\":\"a\",\"port\":null}",
  "{\"host\":\"a\",\"port\":-1}", "{\"host\":\"a\",\"port\":\"x\"}", "{\"host\":\"a\",\"port\":1.5}", "not json");
export const main: Main = forEach(docs, tryOne).map(() => unit).recover(() => print("file error"));
