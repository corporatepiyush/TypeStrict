// The documents and the questions asked of them, the same for both stores.
const { find, explain, sorted, projected, aggregate, updateMany, deleteMany } = require("./mongo.js");
const cities = ["Pune", "Delhi", "Mumbai", "Chennai", "Kolkata"];
const skills = ["go", "db", "ml", "ops", "web"];
const person = (i) => {
  const tags = [];
  for (let k = 0; k < 5; k++) if ((i + k * 3) % 4 !== 0 && ((i >> k) & 1) !== 0) tags.push(skills[k]);
  const doc = {
    name: `p${i}`, age: ((i * 7919) % 50) + 18, city: cities[(i * 31) % 5], tags,
    score: (i * 7907) % 1000, active: i % 3 !== 0, owner: { team: `t${i % 7}` },
  };
  if (i % 11 === 0) doc.nickname = "x";
  return doc;
};
const write = JSON.stringify;
const shown = (docs) => docs.slice(0, 2).map(write).join(" ");
const asked = (c, source) => {
  const query = JSON.parse(source);
  const found = find(c, query);
  return `${source}\n  ${explain(c, query)}; ${found.length} found: ${shown(found)}`;
};
const piped = (c, source) => `${source}\n  ${aggregate(c, JSON.parse(source)).map(write).join("\n  ")}`;
const questions = (c) => [
  asked(c, '{"age":{"$gte":30,"$lt":33},"city":"Pune"}'),
  asked(c, '{"$or":[{"city":"Delhi"},{"score":{"$gt":990}}],"active":true}'),
  asked(c, '{"tags":"go","owner.team":{"$in":["t1","t2"]}}'),
  asked(c, '{"tags":{"$all":["go","db"]},"name":{"$ne":"p3"}}'),
  asked(c, '{"age":{"$not":{"$gt":20}},"nickname":{"$exists":false}}'),
  asked(c, '{"score":{"$lte":5},"tags":{"$size":2}}'),
  shown(projected(sorted(find(c, { city: "Mumbai" }), { age: -1, name: 1 }).slice(5, 8), { name: 1, age: 1 })),
  piped(c, '[{"$match":{"active":true}},{"$group":{"_id":"$city","n":{"$sum":1},"total":{"$sum":"$score"},"oldest":{"$max":"$age"},"mean":{"$avg":"$age"}}},{"$sort":{"total":-1}}]'),
  piped(c, '[{"$unwind":"$tags"},{"$group":{"_id":"$tags","n":{"$sum":1}}},{"$sort":{"n":-1,"_id":1}},{"$limit":3}]'),
].join("\n");
const changes = [
  '{"op":"update","filter":{"city":"Pune"},"update":{"$inc":{"score":5},"$set":{"owner.checked":true},"$push":{"tags":"seen"}}}',
  '{"op":"delete","filter":{"age":{"$lt":22}}}',
  '{"op":"update","filter":{"nickname":{"$exists":true}},"update":{"$unset":{"nickname":1}}}',
];
const applied = (c, operation) =>
  operation.op === "delete" ? deleteMany(c, operation.filter) : updateMany(c, operation.filter, operation.update);
const report = (c) => {
  const first = questions(c);
  for (const source of changes) applied(c, JSON.parse(source));
  return `${first}\n--- after the changes, ${c.docs.size} documents\n${questions(c)}`;
};
module.exports = { person, report, changes, applied, questions };
