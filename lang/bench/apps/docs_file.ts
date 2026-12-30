// The same store kept in a file: every operation is a line of JSON in a log, the collection is
// what replaying the log gives, and compaction rewrites the log as the documents it amounts to.
import { parse, write, type Json, type Field } from "../../lib/json";
import { collection, insert, obj, str, type Collection } from "../../lib/mongo";
import { person, changes, applied, questions } from "./lib/people";

const empty = (): Collection => collection(list("city", "age"));
const inserting = (doc: Json): string => write(obj(list<Field>({ name: "op", value: str("insert") }, { name: "doc", value: doc })));

const member = (j: Json, name: string): Option<Json> => match(j, {
  obj: (o) => o.fields.find((f) => f.name === name).map((f) => f.value),
  _: () => none<Json>(),
});
const replayed = (c: Collection, line: string): Collection => match(parse(utf8(line)), {
  ok: (r) => match(member(r.value, "doc"), {
    some: (doc) => insert(c, doc.value),
    none: () => applied(c, r.value),
  }),
  err: () => c,
});

// lines go to the file a thousand at a time
type Stored<A> = IO<A, FileError, "fs">;
const appended = (path: string, lines: List<string>): Stored<Unit> =>
  writing(path, (f) => lines.chunk(1000).fold(f.write(""), (done, some_) => done.andThen(() => f.append(`${join(some_, "\n")}\n`))));
const load = (path: string): Stored<Collection> => foldLines(path, empty(), replayed);
const compacted = (path: string, c: Collection): Stored<Unit> => {
  const lines = c.docs.fold(list<string>(), (out: List<string>, id, doc) => out.append(inserting(doc)));
  return appended(`${path}.new`, lines).andThen(() => renameFile(`${path}.new`, path));
};

export const main: Main = Do(function* () {
  const inserts = range(0, 20000).map((i) => inserting(person(i)));
  yield* appended("store.log", inserts.concat(changes));
  const written = yield* fileSize("store.log");
  const first = yield* load("store.log");
  yield* print(`log of ${written.show()} bytes: ${first.docs.size().show()} documents`);
  yield* print(questions(first));
  yield* compacted("store.log", first);
  const after = yield* fileSize("store.log");
  const second = yield* load("store.log");
  yield* print(`compacted to ${after.show()} bytes: ${second.docs.size().show()} documents, the same answers ${text(utf8(questions(second)) === utf8(questions(first)))}`);
  yield* remove("store.log");
  return unit;
}).recover((e) => print("the store could not be used"));
