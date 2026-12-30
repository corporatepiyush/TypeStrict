import { database } from "std/sql";
type DB = { books: { title: string; year: Int } };
const data = "{\"books\":[{\"title\":\"Dune\",\"year\":1965},{\"title\":\"Emma\",\"year\":1815},{\"title\":\"Kim\",\"year\":1901}]}";
const db = database<DB>("books.json");
export const main: Main = writing("books.json", (f) => f.write(data))
  .andThen(() => db.query("SELECT title FROM books WHERE year < ?", 1910))
  .andThen((old) => db.query("SELECT title, year FROM books WHERE title = 'Dune'").andThen((dune) =>
    print(join(old.map((b) => b.title), ","), join(dune.map((b) => b.year.show()), ","))))
  .recover(() => print("database error"));
