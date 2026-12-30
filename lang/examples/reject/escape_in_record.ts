// expect: only plain data may leave a scope
type Same<T> = T extends string ? T : T;
type Box = { job: Same<IO<Unit, never, "console" | "task">> };
export const main: Main = scoped((s) => pure<Box>({ job: s.fork(print("late")).map(() => unit) })).andThen((b) => b.job);
