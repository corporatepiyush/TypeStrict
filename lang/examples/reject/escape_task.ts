// expect: only plain data may leave a scope
export const main: Main = scoped((s) => pure(s.fork(print("late")).map(() => unit))).andThen((w) => w);
