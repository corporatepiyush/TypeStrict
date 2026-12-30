type Row = { name: string; score: Int };
const csv = "ada,91\nbob,78\ncyd,85\nbroken,line\ndee,99";
const parse = (line: string): Option<Row> => {
  const cells = line.split(",");
  return cells.get(0).andThen((name) => cells.get(1).andThen((s) => s.parseInt()).map((score) => ({ name: name, score: score })));
};
const byScore: Ord<Row> = { equals: (a, b) => a.score === b.score, compare: (a, b) => b.score < a.score ? { tag: "less" } : a.score === b.score ? { tag: "equal" } : { tag: "greater" } };
const report = (body: string): string => join(body.split("\n").flatMap((l) => parse(l).map((r) => list<Row>(r)).orElse(list<Row>())).sortBy(byScore).map((r) => r.name + ":" + r.score.show()), " ");
export const main: Main = writing("in.csv", (f) => f.write(csv))
  .andThen(() => reading("in.csv", (f) => f.readText()))
  .andThen((body) => writing("out.txt", (f) => f.write(report(body))))
  .andThen(() => reading("out.txt", (f) => f.readText()))
  .andThen((out) => print(out))
  .recover(() => print("file error"));
