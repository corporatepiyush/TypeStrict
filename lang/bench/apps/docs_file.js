const fs = require("fs");
const readline = require("readline");
const { collection, insert } = require("./lib/mongo.js");
const { person, changes, applied, questions } = require("./lib/people.js");

const empty = () => collection(["city", "age"]);
const inserting = (doc) => JSON.stringify({ op: "insert", doc });
const appended = (path, lines) => {
  fs.writeFileSync(path, "");
  for (let i = 0; i < lines.length; i += 1000) fs.appendFileSync(path, lines.slice(i, i + 1000).join("\n") + "\n");
};
const load = async (path) => {
  const c = empty();
  for await (const line of readline.createInterface({ input: fs.createReadStream(path), crlfDelay: Infinity })) {
    const op = JSON.parse(line);
    if (op.doc !== undefined) insert(c, op.doc);
    else applied(c, op);
  }
  return c;
};

(async () => {
  appended("store.log", [...Array.from({ length: 20000 }, (_, i) => inserting(person(i))), ...changes]);
  const written = fs.statSync("store.log").size;
  const first = await load("store.log");
  console.log(`log of ${written} bytes: ${first.docs.size} documents`);
  console.log(questions(first));
  appended("store.log.new", [...first.docs.values()].map(inserting));
  fs.renameSync("store.log.new", "store.log");
  const after = fs.statSync("store.log").size;
  const second = await load("store.log");
  console.log(`compacted to ${after} bytes: ${second.docs.size} documents, the same answers ${questions(second) === questions(first)}`);
  fs.unlinkSync("store.log");
})();
