type Entry = { level: string; message: string };
const parseLine = (line: string): Option<Entry> => {
  const parts = line.split(" ");
  return parts.get(0).map((level) => ({ level: level, message: join(parts.drop(1), " ") }));
};
const log = "INFO start\nERROR disk full\nINFO retry\nERROR timeout\nWARN slow";
const analyse = (body: string): string => {
  const entries = body.split("\n").flatMap((l) => match(parseLine(l), { some: (e) => list<Entry>(e.value), none: () => list<Entry>() }));
  const errors = entries.filter((e) => e.level === "ERROR");
  return errors.len().show() + " errors: " + join(errors.map((e) => e.message), "; ");
};
export const main: Main = writing("app.log", (f) => f.write(log))
  .andThen(() => reading("app.log", (f) => f.readText()))
  .andThen((body) => print(analyse(body)))
  .recover(() => print("file error"));
