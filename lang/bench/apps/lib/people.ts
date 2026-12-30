// The documents and the questions asked of them, the same for both stores.
import { parse, write, type Json, type Field } from "../../../lib/json";
import { find, explain, sorted, projected, aggregate, updateMany, deleteMany, num, str, flag, arr, obj, nul, type Collection } from "../../../lib/mongo";

const cities = list("Pune", "Delhi", "Mumbai", "Chennai", "Kolkata");
const skills = list("go", "db", "ml", "ops", "web");

export const person = (i: Int): Json => {
  const tags = range(0, 5).filter((k) => (i + k * 3) % 4 !== 0 && i.shiftRight(k).and(1) !== 0);
  const known = list<Field>(
    { name: "name", value: str(`p${i.show()}`) },
    { name: "age", value: num((i * 7919 % 50 + 18).toFloat()) },
    { name: "city", value: str(cities.at(i * 31 % 5)) },
    { name: "tags", value: arr(tags.map((k) => str(skills.at(k)))) },
    { name: "score", value: num((i * 7907 % 1000).toFloat()) },
    { name: "active", value: flag(i % 3 !== 0) },
    { name: "owner", value: obj(list<Field>({ name: "team", value: str(`t${(i % 7).show()}`) })) },
  );
  return obj(i % 11 === 0 ? known.append({ name: "nickname", value: str("x") }) : known);
};

const json = (source: string): Json => match(parse(utf8(source)), { ok: (r) => r.value, err: () => nul });
const shown = (docs: List<Json>): string => join(docs.take(2).map(write), " ");

const asked = (c: Collection, source: string): string => {
  const query = json(source);
  const found = find(c, query);
  return `${source}\n  ${explain(c, query)}; ${found.len().show()} found: ${shown(found)}`;
};
const piped = (c: Collection, source: string): string => {
  const out = aggregate(c, json(source));
  return `${source}\n  ${join(out.map(write), "\n  ")}`;
};

export const questions = (c: Collection): string => join(list(
  asked(c, "{\"age\":{\"$gte\":30,\"$lt\":33},\"city\":\"Pune\"}"),
  asked(c, "{\"$or\":[{\"city\":\"Delhi\"},{\"score\":{\"$gt\":990}}],\"active\":true}"),
  asked(c, "{\"tags\":\"go\",\"owner.team\":{\"$in\":[\"t1\",\"t2\"]}}"),
  asked(c, "{\"tags\":{\"$all\":[\"go\",\"db\"]},\"name\":{\"$ne\":\"p3\"}}"),
  asked(c, "{\"age\":{\"$not\":{\"$gt\":20}},\"nickname\":{\"$exists\":false}}"),
  asked(c, "{\"score\":{\"$lte\":5},\"tags\":{\"$size\":2}}"),
  shown(projected(sorted(find(c, json("{\"city\":\"Mumbai\"}")), json("{\"age\":-1,\"name\":1}")).drop(5).take(3), json("{\"name\":1,\"age\":1}"))),
  piped(c, "[{\"$match\":{\"active\":true}},{\"$group\":{\"_id\":\"$city\",\"n\":{\"$sum\":1},\"total\":{\"$sum\":\"$score\"},\"oldest\":{\"$max\":\"$age\"},\"mean\":{\"$avg\":\"$age\"}}},{\"$sort\":{\"total\":-1}}]"),
  piped(c, "[{\"$unwind\":\"$tags\"},{\"$group\":{\"_id\":\"$tags\",\"n\":{\"$sum\":1}}},{\"$sort\":{\"n\":-1,\"_id\":1}},{\"$limit\":3}]"),
), "\n");

export const changes = list(
  "{\"op\":\"update\",\"filter\":{\"city\":\"Pune\"},\"update\":{\"$inc\":{\"score\":5},\"$set\":{\"owner.checked\":true},\"$push\":{\"tags\":\"seen\"}}}",
  "{\"op\":\"delete\",\"filter\":{\"age\":{\"$lt\":22}}}",
  "{\"op\":\"update\",\"filter\":{\"nickname\":{\"$exists\":true}},\"update\":{\"$unset\":{\"nickname\":1}}}",
);

export const applied = (c: Collection, operation: Json): Collection => {
  const kind = find_(operation, "op");
  return kind.tag === "str" && write(kind) === "\"delete\""
    ? deleteMany(c, find_(operation, "filter"))
    : updateMany(c, find_(operation, "filter"), find_(operation, "update"));
};
const find_ = (doc: Json, name: string): Json => match(doc, {
  obj: (o) => o.fields.find((f) => f.name === name).map((f) => f.value).orElse(nul),
  _: () => nul,
});

export const report = (c: Collection): string => {
  const first = questions(c);
  const after = changes.fold(c, (next: Collection, source) => applied(next, json(source)));
  return `${first}\n--- after the changes, ${after.docs.size().show()} documents\n${questions(after)}`;
};
