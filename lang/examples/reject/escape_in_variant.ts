// expect: only plain data may leave a scope
type Job = { tag: "none" } | { tag: "one"; run: IO<string, FileError, "fs"> };
const job = (run: IO<string, FileError, "fs">): Job => ({ tag: "one", run });
export const main: Main = reading("x.txt", (f) => pure(job(f.readText()))).map((_) => unit).recover((_) => print("e"));
