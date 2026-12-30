const reply = (body: string): IO<Response> => pure({ status: 200, body: body });
export const main: Main = withServer((r) => reply(schema<string>().encode(r.method + " " + r.path)), (url) => get(url + "/x").andThen((a) => post(url + "/y", "body").map((b) => list(a, b))))
  .andThen((replies) => print(join(replies.map((raw) => match(schema<string>().decode(raw), { ok: (o) => o.value, err: () => "?" })), " | ")))
  .recover(() => print("failed"));
