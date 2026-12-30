type P = { name: string; n: Int };
type Q = { items: List<P> };
const s = schema<Q>();
const why = (e: DecodeError): string => match(e, {
  syntax: () => "syntax", missing: (x) => "missing " + x.field, unexpected: (x) => "unexpected " + x.field,
  duplicate: (x) => "duplicate " + x.field, wrongType: (x) => "wrongType " + x.field, invalid: (x) => "invalid " + x.field, tooLarge: () => "tooLarge",
});
const check = (text_: string): IO<Unit, FileError, "fs" | "console"> => writing("d.json", (f) => f.write(text_).andThen(() => f.read()))
  .andThen((raw) => print(match(s.decode(raw), { ok: (v) => "ok " + v.value.items.len().show() + " " + join(v.value.items.map((p) => p.name), ","), err: (e) => why(e.error) })));
export const main: Main = forEach(list(
  "{\"items\":[{\"name\":\"a\",\"n\":1}, {\"n\": 2 , \"name\" : \"b\\u0041\\n\"}]}",
  "{\"items\":[]}", "{\"items\":[{\"name\":\"a\"}]}", "{\"items\":[{\"name\":\"a\",\"n\":1,\"x\":0}]}",
  "{\"items\":[{\"name\":\"a\",\"n\":1},{\"name\":2,\"n\":1}]}", "{\"items\":[{\"name\":\"a\",\"n\":1.5}]}",
  "{\"items\":[1]}", "{\"items\":{}}", "{\"items\":[],\"items\":[]}", "{\"items\":[}", "[]", "{}", "{\"it\\u0065ms\":[]}"),
  check).map(() => unit).recover(() => print("io"));
