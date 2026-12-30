const attempt_ = (path: string): IO<Unit, never, "console" | "fs"> => reading(path, (f) => f.readText())
  .andThen(() => print(path, "was read"))
  .recover(() => print(path, "refused"));
export const main: Main = attempt_("../outside.txt").andThen(() => attempt_("/etc/hosts"));
