export const main: Main = writing("note.txt", (f) => f.write("first line\n").andThen(() => f.write("second line\n")))
  .andThen(() => reading("note.txt", (f) => f.readText()))
  .andThen((body) => print(body.length().show(), body.trim().replace("\n", " / ")))
  .recover(() => print("file error"));
