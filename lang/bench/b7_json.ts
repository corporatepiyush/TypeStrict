type User = { name: string; age: Int; tags: List<string> };
const users = schema<List<User>>();
const data = users.encode(range(0, 5000).map((i) => ({ name: "u" + i.show(), age: i, tags: list("a", "b") })));
export const main: Main = writing("u.json", (f) => f.write(data))
  .andThen(() => reading("u.json", (f) => f.read()))
  .andThen((raw) => match(users.decode(raw), { ok: (o) => print(o.value.len().show()), err: () => print("bad") }))
  .recover(() => print("io error"));
