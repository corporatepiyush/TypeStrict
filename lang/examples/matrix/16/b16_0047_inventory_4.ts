type Item = { sku: string; cat: string; qty: Int; price: Int };
const worth = (i: Item): Int => i.qty * i.price;
const rank: Ord<Item> = {
  equals: (a, b) => a.sku === b.sku,
  compare: (a, b) => worth(a) > worth(b) ? { tag: "less" } : worth(a) < worth(b) ? { tag: "greater" } : textOrd.compare(a.sku, b.sku),
};
const restock = (i: Item): Item => i.qty < 5 ? field(i, (x) => x.qty).update((q) => q + 10) : i;
const stock = list<Item>({ sku: "s0", cat: "food", qty: 19, price: 46 }, { sku: "s1", cat: "toy", qty: 6, price: 14 }, { sku: "s2", cat: "food", qty: 2, price: 25 }, { sku: "s3", cat: "food", qty: 8, price: 26 }, { sku: "s4", cat: "toy", qty: 6, price: 31 }, { sku: "s5", cat: "toy", qty: 17, price: 8 }, { sku: "s6", cat: "toy", qty: 12, price: 41 }, { sku: "s7", cat: "tool", qty: 20, price: 15 });
const all = Do(function* () {
  yield* print(stock.map(worth).sum());
  yield* print(show(stock.sortBy(rank).map((i) => i.sku)));
  const groups = stock.groupBy((i) => i.cat);
  yield* print(show(groups.keys()));
  yield* print(show(groups.fold(dict<string, Int>(), (d, k, v) => d.set(k, v.map((i) => i.qty).sum()))));
  yield* print(show(stock.map(restock)));
  yield* print(show(stock.find((i) => i.qty === 0).map((i) => i.sku)), stock.all((i) => i.price > 0), stock.count((i) => i.cat === "toy"));
  return yield* print(show(stock.map((i) => i.price).maximum()), show(stock.map((i) => i.qty).minimum()));
});
export const main: Main = all;
