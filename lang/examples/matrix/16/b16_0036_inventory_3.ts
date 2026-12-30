type Item = { sku: string; cat: string; qty: Int; price: Int };
const worth = (i: Item): Int => i.qty * i.price;
const rank: Ord<Item> = {
  equals: (a, b) => a.sku === b.sku,
  compare: (a, b) => worth(a) > worth(b) ? { tag: "less" } : worth(a) < worth(b) ? { tag: "greater" } : textOrd.compare(a.sku, b.sku),
};
const restock = (i: Item): Item => i.qty < 5 ? field(i, (x) => x.qty).update((q) => q + 10) : i;
const stock = list<Item>({ sku: "s0", cat: "food", qty: 17, price: 11 }, { sku: "s1", cat: "tool", qty: 2, price: 46 }, { sku: "s2", cat: "toy", qty: 9, price: 23 }, { sku: "s3", cat: "toy", qty: 8, price: 43 }, { sku: "s4", cat: "toy", qty: 1, price: 17 }, { sku: "s5", cat: "tool", qty: 9, price: 45 });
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
