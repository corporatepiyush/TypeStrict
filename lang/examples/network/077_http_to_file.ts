const reply = (body: string): IO<Response> => pure({ status: 200, body: body });
export const main: Main = withServer(() => reply("[5,3,9,1]"), (url) => get(url))
  .andThen((raw) => match(schema<List<Int>>().decode(raw), {
    ok: (o) => writing("sorted.json", (f) => f.write(schema<List<Int>>().encode(o.value.sorted()))),
    err: () => writing("sorted.json", (f) => f.write("[]")),
  }))
  .andThen(() => reading("sorted.json", (f) => f.readText()))
  .andThen((text_) => print(text_))
  .recover(() => print("failed"));
