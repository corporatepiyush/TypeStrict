// A trap inside a request ends that request; the server goes on. It is written to standard error.
const answer = (r: Request): IO<Response> => pure({ status: 200, body: list("a").at(r.path.length()) });
export const main: Main = withServer(answer, (url) =>
  get(url + "/xyz").andThen(() => print("answered")).recover((e) => print(e.tag)).andThen(() => print("server alive")))
  .recover((_) => print("fail"));
