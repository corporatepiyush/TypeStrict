type User = { name: string; age: Int };
const users = schema<List<User>>();
const saved = users.encode(list<User>({ name: "ada", age: 36 }, { name: "bob", age: 17 }));
export const main: Main = writing("users.json", (f) => f.write(saved))
  .andThen(() => reading("users.json", (f) => f.read()))
  .andThen((raw) => match(users.decode(raw), {
    ok: (o) => print(join(o.value.filter((u) => u.age >= 18).map((u) => u.name), ","), o.value.len().show()),
    err: () => print("bad data"),
  }))
  .recover(() => print("file error"));
