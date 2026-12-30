// The document store in memory: 20,000 documents, two indexes, queries, two aggregation
// pipelines, then updates and deletes that keep the indexes right.
import { collection, insert, type Collection } from "../../lib/mongo";
import { person, report } from "./lib/people";

const run = (): string => {
  const filled_ = range(0, 20000).fold(collection(list("city", "age")), (c: Collection, i) => insert(c, person(i)));
  return report(filled_);
};
export const main: Main = run();
