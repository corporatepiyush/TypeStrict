// Read a catalogue from disk, check it, group it, and write a report.
type Item = { name: string; kind: string; price: Int; count: Int };
const catalogue = schema<List<Item>>();
const items = list<Item>(
  { name: "bolt", kind: "hardware", price: 2, count: 500 },
  { name: "nut", kind: "hardware", price: 1, count: 800 },
  { name: "lamp", kind: "lighting", price: 1500, count: 3 },
  { name: "bulb", kind: "lighting", price: 200, count: 40 },
  { name: "rope", kind: "garden", price: 350, count: 0 },
);
const worth = (i: Item): Int => i.price * i.count;
const line = (kind: string, group: List<Item>): string => {
  const { matching, rest } = group.partition((i) => i.count > 0);
  return `${kind}: ${matching.map(worth).sum().show()} in ${matching.len().show()} lines, ${rest.len().show()} out of stock`;
};
const report = (all: List<Item>): List<string> => {
  const groups = all.groupBy((i) => i.kind);
  return groups.keys().map((k) => line(k, groups.get(k).orElse(list<Item>())));
};
export const main: Main = writing("stock.json", (f) => f.write(catalogue.encode(items)))
  .andThen(() => reading("stock.json", (f) => f.read()))
  .andThen((raw) => match(catalogue.decode(raw), {
    ok: (all) => writing("report.txt", (f) => f.write(join(report(all.value), "\n"))),
    err: () => pure(unit),
  }))
  .andThen(() => foldLines("report.txt", 0, (n, text) => n + text.length()).andThen((size) =>
    reading("report.txt", (f) => f.readText()).andThen((t) => print(t, `\n${size.show()} characters`))))
  .recover(() => print("failed"));
