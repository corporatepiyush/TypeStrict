const reply = (body: string): IO<Response> => pure({ status: 200, body: body });
type User = { name: string; age: Int };
const user = schema<User>();
const body = user.encode({ name: "ada", age: 36 });
export const main: Main = withServer(() => reply(body), (url) => get(url))
  .andThen((raw) => match(user.decode(raw), { ok: (o) => print(o.value.name, o.value.age.show()), err: () => print("bad response") }))
  .recover(() => print("network error"));
