// expect: expected `(text: string) => IO<Unit, never, "console">`, but this is `(n: Int) =>
type Log = { line: (text: string) => IO<Unit, never, "console"> };
const log = service<Log, "log">("log");
export const main: Main = log.provide({ line: (n: Int) => print(n.show()) }, log.use.andThen((l) => l.line("hi")));
