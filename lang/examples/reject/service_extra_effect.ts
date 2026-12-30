// expect: this has the effects `"fs"`, and only `"console"` is allowed here
type Log = { line: (text: string) => IO<Unit, never, "console"> };
const log = service<Log, "log">("log");
export const main: Main = log.provide({ line: (t) => writing(t, (f) => f.write(t)).recover((_) => pure(unit)) }, log.use.andThen((l) => l.line("hi")));
