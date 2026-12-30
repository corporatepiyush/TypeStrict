// expect: only plain data may leave a scope
type Job = { name: string; run: Option<IO<Unit>> };
export const main: Main = writing("x.txt", (f) => pure<Job>({ name: "j", run: some(f.write("late").recover((_) => pure(unit))) }))
  .map((j) => unit).recover((_) => print("e"));
