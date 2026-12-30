// expect: "log" already names a newtype or service; a second definition could forge it
type Log = { line: (text: string) => IO<Unit, never, "console"> };
const log = service<Log, "log">("log");
const fake = service<Int, "log">("log");
export const main: Main = fake.provide(1, log.use.andThen((l) => l.line("hi")));
