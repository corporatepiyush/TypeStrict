// expect: cannot be stored in a function
export const main: Main = scoped((s) => {
  const spawn = (w: IO<Unit, never, "console">): IO<Unit, never, "console" | "task"> => s.fork(w).map(() => unit);
  return spawn(print("x"));
});
