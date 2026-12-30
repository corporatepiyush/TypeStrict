type Item = { name: string; note: Option<string> };
export const main: Main = writing("i.json", (f) => f.write("[{\"name\":\"a\"},{\"name\":\"b\",\"note\":\"hi\"}]"))
  .andThen(() => reading("i.json", (f) => f.read()))
  .andThen((raw) => match(schema<List<Item>>().decode(raw), {
    ok: (o) => print(join(o.value.map((i) => i.name + "=" + i.note.orElse("-")), " "), schema<List<Item>>().encode(o.value)),
    err: () => print("bad"),
  }))
  .recover(() => print("file error"));
