// expect: the service `log` is used and nothing provides it
type L = { line: (t: string) => IO<Unit, never, "console"> };
const log = service<L, "log">("log");
export const main: Main = log.use.andThen((l) => l.line("x"));
