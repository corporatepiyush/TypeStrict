// Units, refinements, type classes, higher kinds, and SQL checked at compile time.
import { database } from "std/sql";
import { Quantity, quantity } from "std/units";
const metres = quantity("m", 100);
const seconds = quantity("s", 9.58);
const speed: Quantity<{ m: 1; s: -1 }> = metres.per(seconds);

const adult = newtype<Int, "Adult">("Adult", (n) => n >= 18);
const serveDrink = (age: Refined<Int, "Adult">): string => "served " + age.unwrap().show();
const answer = adult.parse(30).map(serveDrink).orElse("refused");

const increment = <F extends Kind>(functor: Functor<F>, value: Apply<F, Int>): Apply<F, Int> => functor.map(value, (n) => n + 1);
const bumped: Option<Int> = increment<OptionKind>(optionMonad, some(1)); // the kind is named; tsc cannot infer it

type Schema_ = { users: { name: string; age: Int } };
const rows = database<Schema_>("db.json").query("SELECT name FROM users WHERE age > ?", 18);

export const main: Main = rows
  .andThen((found) => print(speed.value(), answer, bumped.orElse(0).show(), found.map((r) => r.name).len().show()))
  .recover(() => print("database error"));
