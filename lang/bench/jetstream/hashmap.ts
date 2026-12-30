// A hash table with chaining, written in the language (as JetStream's hash-map is in
// JavaScript): inserts, updates, lookups and a walk over all entries.
type Entry = { key: Int; value: Int };
type Table = { buckets: List<List<Entry>>; size: Int };

const hash = (key: Int, buckets: Int): Int => key.mulWrapping(2654435761).shiftRight(8).and(buckets - 1);

const create = (buckets: Natural): Table => ({ buckets: filled(buckets, list<Entry>()), size: 0 });

const insertAll = (buckets: List<List<Entry>>, entries: List<Entry>): List<List<Entry>> =>
  entries.fold(buckets, (into, e) => into.update(hash(e.key, into.len()), (chain) => chain.append(e)));

const grow = (table: Table): Table => {
  const doubled = (table.buckets.len() * 2).natural().orElse(16);
  const entries = table.buckets.fold(list<Entry>(), (all, chain) => all.concat(chain));
  return { buckets: insertAll(filled(doubled, list<Entry>()), entries), size: table.size };
};

const put = (table: Table, key: Int, value: Int): Table => {
  const slot = hash(key, table.buckets.len());
  const chain = table.buckets.at(slot);
  const found = chain.any((e) => e.key === key);
  const next = found
    ? chain.map((e) => e.key === key ? { key: key, value: value } : e)
    : chain.append({ key: key, value: value });
  const out: Table = { buckets: table.buckets.set(slot, next), size: found ? table.size : table.size + 1 };
  return out.buckets.len() < out.size ? grow(out) : out;
};

const lookup = (table: Table, key: Int): Int =>
  table.buckets.at(hash(key, table.buckets.len())).find((e) => e.key === key).map((e) => e.value).orElse(0);

const fill = (table: Table, i: Int, n: Int): Table =>
  i < n ? fill(put(table, i * 7 % 100003, i), i + 1, n) : table;
const probe = (table: Table, i: Int, n: Int, total: Int): Int =>
  i < n ? probe(table, i + 1, n, total + lookup(table, i % 150000)) : total;

const run = (): string => {
  const table = fill(create(16), 0, 200000);
  const found = probe(table, 0, 1000000, 0);
  const walked = table.buckets.fold(0, (t, chain) => chain.fold(t, (a, e) => a + e.value));
  return `${table.size.show()} ${found.show()} ${walked.show()}`;
};
export const main: Main = run();
