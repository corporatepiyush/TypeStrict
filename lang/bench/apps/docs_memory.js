const { collection, insert } = require("./lib/mongo.js");
const { person, report } = require("./lib/people.js");
const c = collection(["city", "age"]);
for (let i = 0; i < 20000; i++) insert(c, person(i));
console.log(report(c));
