const reply = (body: string): IO<Response> => pure({ status: 200, body: body });
export const main: Main = withServer((r) => reply("hello from " + r.path), (url) => get(url + "/greet"))
  .andThen((raw) => print("received"))
  .recover(() => print("network error"));
