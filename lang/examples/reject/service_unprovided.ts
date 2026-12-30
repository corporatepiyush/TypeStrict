// expect: is used and nothing provides it
type Log = { line: (text: string) => IO<Unit, never, "console"> };
const log = service<Log, "log">("log");
const hello = log.use.andThen((l) => l.line("hi"));
export const main: Main = hello;
