// A document store in the manner of MongoDB: queries written as documents and compiled to
// functions, secondary indexes, sorting and projection, aggregation pipelines and updates.
import { type Json, type Field } from "./json";

const order = derive<Json>();
export const nul: Json = { tag: "nul" };
export const num = (value: number): Json => ({ tag: "num", value: value });
export const str = (value: string): Json => ({ tag: "str", value: value });
export const flag = (value: boolean): Json => ({ tag: "bool", value: value });
export const arr = (items: List<Json>): Json => ({ tag: "arr", items: items });
export const obj = (fields: List<Field>): Json => ({ tag: "obj", fields: fields });

export const fieldsOf = (j: Json): List<Field> => match(j, {
  obj: (o) => o.fields,
  _: () => list<Field>(),
});
const itemsOf = (j: Json): List<Json> => match(j, {
  arr: (a) => a.items,
  _: () => list<Json>(),
});
const textIn = (j: Json): string => match(j, {
  str: (s) => s.value,
  _: () => "",
});
const numberIn = (j: Json): number => match(j, {
  num: (n) => n.value,
  _: () => 0.0,
});
const truth = (j: Json): boolean => match(j, {
  bool: (b) => b.value,
  nul: () => false,
  num: (n) => n.value !== 0.0,
  _: () => true,
});

export const field = (doc: Json, name: string): Option<Json> => fieldsOf(doc).find((f) => f.name === name).map((f) => f.value);
const at = (doc: Json, path: List<string>, i: Int): Option<Json> =>
  path.len() <= i ? some(doc) : match(field(doc, path.at(i)), {
    some: (found) => at(found.value, path, i + 1),
    none: () => none<Json>(),
  });
const reach = (doc: Json, path: List<string>): Json => at(doc, path, 0).orElse(nul);
const present = (found: Option<Json>): boolean => match(found, { some: () => true, none: () => false });

// ---- queries: a document becomes a function ----
type Pred = (doc: Json) => boolean;
type Test = (found: Option<Json>) => boolean;

// a condition on an array holds if it holds of the array or of any item
const anyOf = (value: Json, holds: (j: Json) => boolean): boolean => holds(value) || itemsOf(value).any(holds);
const equalTo = (wanted: Json): Test => (found) => match(found, {
  some: (s) => anyOf(s.value, (v) => order.equals(v, wanted)),
  none: () => wanted.tag === "nul",
});
const compared = (wanted: Json, accept: (sign: Int) => boolean): Test => (found) => match(found, {
  some: (s) => anyOf(s.value, (v) => v.tag === wanted.tag && accept(match(order.compare(v, wanted), {
    less: () => -1, equal: () => 0, greater: () => 1,
  }))),
  none: () => false,
});

const maxFilterDepth = 32;
const neverTest: Test = (_: Option<Json>) => false;
const neverPred: Pred = (_: Json) => false;

const elemMatchOp = (wanted: Json, depth: Int): Test => {
  const within = compileAt(wanted, depth + 1);
  return (found: Option<Json>) => match(found, {
    some: (s) => s.value.tag === "arr" && itemsOf(s.value).any(within),
    none: () => false,
  });
};
const listOpArr = (wanted: Json, mode: Int): Test => {
  const each = itemsOf(wanted).map(equalTo);
  return mode === 0 ? (found: Option<Json>) => each.any((test) => test(found))
    : mode === 1 ? (found: Option<Json>) => !each.any((test) => test(found))
    : (found: Option<Json>) => each.all((test) => test(found));
};
const listOp = (wanted: Json, mode: Int): Test =>
  // L2: reject non-array operands for $in/$nin/$all (fail closed, never vacuously true)
  wanted.tag !== "arr" ? neverTest : listOpArr(wanted, mode);
const sizeOp = (wanted: Json): Test =>
  // L3: $size only matches actual JSON arrays (never missing/null/scalar fields)
  wanted.tag !== "num" ? neverTest : (found: Option<Json>) => match(found, {
    some: (s) => s.value.tag === "arr" && itemsOf(s.value).len().toFloat() === numberIn(wanted),
    none: () => false,
  });

// L1: lazy per-operator dispatch + nesting depth cap eliminates O(2^D) CPU DoS
const operatorAt = (name: string, wanted: Json, depth: Int): Test =>
  depth > maxFilterDepth ? neverTest
  : name === "$eq" ? equalTo(wanted)
  : name === "$ne" ? negated(equalTo(wanted))
  : name === "$gt" ? compared(wanted, (s) => s > 0)
  : name === "$gte" ? compared(wanted, (s) => s >= 0)
  : name === "$lt" ? compared(wanted, (s) => s < 0)
  : name === "$lte" ? compared(wanted, (s) => s <= 0)
  : name === "$in" ? listOp(wanted, 0)
  : name === "$nin" ? listOp(wanted, 1)
  : name === "$all" ? listOp(wanted, 2)
  : name === "$exists" ? (found: Option<Json>) => present(found) === truth(wanted)
  : name === "$size" ? sizeOp(wanted)
  : name === "$elemMatch" ? elemMatchOp(wanted, depth)
  : name === "$not" ? negated(conditionAt(wanted, depth + 1))
  : neverTest;
const negated = (test: Test): Test => (found) => !test(found);
const conditionBody = (wanted: Json, depth: Int): Test => {
  const fields = fieldsOf(wanted);
  const operators = fields.get(0).map((f) => f.name.startsWith("$")).orElse(false);
  const tests = operators ? fields.map((f) => operatorAt(f.name, f.value, depth)) : list<Test>(equalTo(wanted));
  return (found) => tests.all((test) => test(found));
};
const conditionAt = (wanted: Json, depth: Int): Test =>
  depth > maxFilterDepth ? neverTest : conditionBody(wanted, depth);
const logicClauseBody = (name: string, wanted: Json, depth: Int): Pred => {
  const queries = itemsOf(wanted).map((q) => compileAt(q, depth + 1));
  return name === "$and" ? (doc: Json) => queries.all((q) => q(doc))
    : name === "$or" ? (doc: Json) => queries.any((q) => q(doc))
    : name === "$nor" ? (doc: Json) => !queries.any((q) => q(doc))
    : neverPred;
};
const logicClause = (name: string, wanted: Json, depth: Int): Pred =>
  // L2: malformed non-array $and/$or/$nor fails closed instead of matching every doc
  wanted.tag !== "arr" || depth > maxFilterDepth ? neverPred : logicClauseBody(name, wanted, depth);
const fieldClause = (name: string, wanted: Json, depth: Int): Pred => {
  const path = name.split(".");
  const test = conditionAt(wanted, depth + 1);
  return (doc: Json) => test(at(doc, path, 0));
};
const clauseAt = (name: string, wanted: Json, depth: Int): Pred =>
  name === "$and" || name === "$or" || name === "$nor"
    ? logicClause(name, wanted, depth)
    : fieldClause(name, wanted, depth);
const compileBody = (query: Json, depth: Int): Pred => {
  const clauses = fieldsOf(query).map((f) => clauseAt(f.name, f.value, depth));
  return (doc) => clauses.all((c) => c(doc));
};
const compileAt = (query: Json, depth: Int): Pred =>
  depth > maxFilterDepth ? neverPred : compileBody(query, depth);
export const compile = (query: Json): Pred => compileAt(query, 0);

// ---- collections and their indexes ----
type Ids = Dict<Int, boolean>;
type Index = { name: string; path: List<string>; entries: Dict<Json, Ids> };
export type Collection = { docs: Dict<Int, Json>; next: Int; indexes: List<Index> };

const noIds = (): Ids => dict<Int, boolean>();
export const collection = (indexed: List<string>): Collection => ({
  docs: dict<Int, Json>(),
  next: 1,
  indexes: indexed.map((name): Index => ({ name: name, path: name.split("."), entries: dict<Json, Ids>(order) })),
});
// an array is indexed under each of its items
const keysFor = (index: Index, doc: Json): List<Json> => match(at(doc, index.path, 0), {
  some: (s) => s.value.tag === "arr" ? itemsOf(s.value) : list<Json>(s.value),
  none: () => list<Json>(),
});
const indexed = (index: Index, id: Int, doc: Json): Index => ({
  name: index.name,
  path: index.path,
  entries: keysFor(index, doc).fold(index.entries, (e: Dict<Json, Ids>, key) => e.set(key, e.get(key).orElse(noIds()).set(id, true))),
});
const unindexed = (index: Index, id: Int, doc: Json): Index => ({
  name: index.name,
  path: index.path,
  entries: keysFor(index, doc).fold(index.entries, (e: Dict<Json, Ids>, key) => {
    const left = e.get(key).orElse(noIds()).remove(id);
    return left.size() === 0 ? e.remove(key) : e.set(key, left);
  }),
});

export const insert = (c: Collection, doc: Json): Collection => ({
  docs: c.docs.set(c.next, doc),
  next: c.next + 1,
  indexes: c.indexes.map((index) => indexed(index, c.next, doc)),
});
const replaced = (c: Collection, id: Int, doc: Json): Collection => {
  const old = c.docs.get(id).orElse(nul);
  return { docs: c.docs.set(id, doc), next: c.next, indexes: c.indexes.map((index) => indexed(unindexed(index, id, old), id, doc)) };
};
const removed = (c: Collection, id: Int): Collection => {
  const old = c.docs.get(id).orElse(nul);
  return { docs: c.docs.remove(id), next: c.next, indexes: c.indexes.map((index) => unindexed(index, id, old)) };
};

// ---- which documents to look at ----
type Plan = { tag: "scan" } | { tag: "ids"; ids: List<Int> };
const scan: Plan = { tag: "scan" };
const idsAt = (index: Index, key: Json): List<Int> => index.entries.get(key).map((ids) => ids.keys()).orElse(list<Int>());
const isScalar = (j: Json): boolean => j.tag === "str" || j.tag === "num" || j.tag === "bool";
const isRangeOp = (name: string): boolean => name === "$gt" || name === "$gte" || name === "$lt" || name === "$lte";
// L4: only use secondary index for pure scalar range queries (array/mixed filters fall back to scan)
const ranged = (index: Index, wanted: Json): Plan => {
  const fs = fieldsOf(wanted);
  const allRange = fs.len() > 0 && fs.all((f) => isRangeOp(f.name) && isScalar(f.value));
  const low = field(wanted, "$gt").orElse(field(wanted, "$gte").orElse(nul));
  const high = field(wanted, "$lt").orElse(field(wanted, "$lte").orElse(nul));
  return !allRange || (low.tag === "nul" && high.tag === "nul") ? scan : {
    tag: "ids",
    ids: index.entries.keysBetween(
      low.tag === "nul" ? index.entries.firstKey().orElse(nul) : low,
      high.tag === "nul" ? index.entries.lastKey().orElse(nul) : high,
    ).flatMap((key) => idsAt(index, key)).unique(),
  };
};
const through = (index: Index, wanted: Json): Plan =>
  wanted.tag === "str" || wanted.tag === "num" || wanted.tag === "bool" ? { tag: "ids", ids: idsAt(index, wanted) }
  : wanted.tag === "obj" ? ranged(index, wanted)
  : scan;
const plan = (c: Collection, query: Json): Plan =>
  fieldsOf(query).fold(scan, (best: Plan, f) => best.tag === "ids" ? best : match(c.indexes.find((i) => i.name === f.name), {
    some: (i) => through(i.value, f.value),
    none: () => best,
  }));

type Found = { id: Int; doc: Json };
const matching = (c: Collection, query: Json): List<Found> => {
  const holds = compile(query);
  return match(plan(c, query), {
    scan: () => c.docs.fold(list<Found>(), (out: List<Found>, id, doc) => holds(doc) ? out.append({ id: id, doc: doc }) : out),
    ids: (p) => p.ids.fold(list<Found>(), (out: List<Found>, id) => {
      const doc = c.docs.get(id).orElse(nul);
      return holds(doc) ? out.append({ id: id, doc: doc }) : out;
    }),
  });
};
export const find = (c: Collection, query: Json): List<Json> => matching(c, query).map((f) => f.doc);
export const explain = (c: Collection, query: Json): string => match(plan(c, query), {
  scan: () => `scan of ${c.docs.size().show()}`,
  ids: (p) => `index, ${p.ids.len().show()} candidates`,
});

// ---- sorting and projection ----
const before: Ordering = { tag: "less" };
const level: Ordering = { tag: "equal" };
const after: Ordering = { tag: "greater" };
type Key = { path: List<string>; down: boolean };
const compareBy = (keys: List<Key>, a: Json, b: Json, i: Int): Ordering => {
  return keys.len() <= i ? level : match(order.compare(reach(a, keys.at(i).path), reach(b, keys.at(i).path)), {
    less: () => keys.at(i).down ? after : before,
    greater: () => keys.at(i).down ? before : after,
    equal: () => compareBy(keys, a, b, i + 1),
  });
};
export const sorted = (docs: List<Json>, spec: Json): List<Json> => {
  const keys = fieldsOf(spec).map((f): Key => ({ path: f.name.split("."), down: numberIn(f.value) < 0.0 }));
  const by: Ord<Json> = {
    equals: (a, b) => compareBy(keys, a, b, 0).tag === "equal",
    compare: (a, b) => compareBy(keys, a, b, 0),
  };
  return docs.sortBy(by);
};
// L5: support both inclusion ({ a: 1 }) and exclusion ({ password: 0 }) projections
export const projected = (docs: List<Json>, spec: Json): List<Json> => {
  const fs = fieldsOf(spec);
  const included = fs.filter((f) => truth(f.value)).map((f) => f.name);
  const excluded = fs.filter((f) => !truth(f.value)).map((f) => f.name);
  return fs.len() === 0 ? docs
    : included.len() === 0
      ? docs.map((doc) => obj(fieldsOf(doc).filter((f) => !excluded.any((ex) => ex === f.name))))
      : docs.map((doc) => obj(included.flatMap((name) => match(at(doc, name.split("."), 0), {
          some: (s) => list<Field>({ name: name, value: s.value }),
          none: () => list<Field>(),
        }))));
};

// ---- updates ----
const withField = (fields: List<Field>, name: string, value: Json): List<Field> =>
  fields.any((f) => f.name === name)
    ? fields.map((f) => f.name === name ? { name: name, value: value } : f)
    : fields.append({ name: name, value: value });
const setAt = (doc: Json, path: List<string>, i: Int, value: Json): Json => {
  const name = path.at(i);
  const inner = i + 1 === path.len() ? value : setAt(field(doc, name).orElse(obj(list<Field>())), path, i + 1, value);
  return obj(withField(fieldsOf(doc), name, inner));
};
// L7: leave non-object intermediates untouched instead of replacing scalars with {}
const unsetObj = (doc: Json, path: List<string>, i: Int): Json => {
  const name = path.at(i);
  return i + 1 === path.len() ? obj(fieldsOf(doc).filter((f) => !(f.name === name)))
    : match(field(doc, name), {
        some: (s) => s.value.tag === "obj"
          ? obj(withField(fieldsOf(doc), name, unsetAt(s.value, path, i + 1)))
          : doc,
        none: () => doc,
      });
};
const unsetAt = (doc: Json, path: List<string>, i: Int): Json =>
  doc.tag !== "obj" ? doc : unsetObj(doc, path, i);
const change = (doc: Json, kind: string, path: List<string>, value: Json): Json =>
  kind === "$set" ? setAt(doc, path, 0, value)
  : kind === "$inc" ? match(finite(numberIn(reach(doc, path)) + numberIn(value)), {
      some: (f) => setAt(doc, path, 0, num(f.value)),
      none: () => doc,
    })
  : kind === "$push" ? setAt(doc, path, 0, arr(itemsOf(reach(doc, path)).append(value)))
  : kind === "$unset" ? unsetAt(doc, path, 0)
  : doc;
const updated = (doc: Json, update: Json): Json =>
  fieldsOf(update).fold(doc, (d: Json, op) => fieldsOf(op.value).fold(d, (inner: Json, f) => change(inner, op.name, f.name.split("."), f.value)));

export const updateMany = (c: Collection, query: Json, update: Json): Collection =>
  matching(c, query).fold(c, (next: Collection, found) => replaced(next, found.id, updated(found.doc, update)));
export const deleteMany = (c: Collection, query: Json): Collection =>
  matching(c, query).fold(c, (next: Collection, found) => removed(next, found.id));

// ---- aggregation ----
const evaluate = (expression: Json, doc: Json): Json => {
  const name = textIn(expression);
  return name.startsWith("$") ? reach(doc, name.slice(1, name.length()).split(".")) : expression;
};
// L6: ignore nul/missing in $min/$max/$avg and return nul on empty $avg
const accumulate = (spec: Json, docs: List<Json>): Json => {
  const kind = fieldsOf(spec).get(0).map((f) => f.name).orElse("");
  const expression = fieldsOf(spec).get(0).map((f) => f.value).orElse(nul);
  const values = docs.map((doc) => evaluate(expression, doc));
  const present_ = values.filter((v) => v.tag !== "nul");
  const nums = values.filter((v) => v.tag === "num");
  const total = (): number => nums.fold(0.0, (t, v) => t + numberIn(v));
  return kind === "$sum" ? num(total())
    : kind === "$avg" ? nums.len() === 0 ? nul : num(total() / nums.len().toFloat())
    : kind === "$min" ? present_.fold(nul, (best: Json, v) => best.tag === "nul" || less(v, best) ? v : best)
    : kind === "$max" ? present_.fold(nul, (best: Json, v) => best.tag === "nul" || less(best, v) ? v : best)
    : kind === "$push" ? arr(values)
    : nul;
};
const less = (a: Json, b: Json): boolean => order.compare(a, b).tag === "less";
const grouped = (docs: List<Json>, spec: Json): List<Json> => {
  const identity = field(spec, "_id").orElse(nul);
  const wanted = fieldsOf(spec).filter((f) => !(f.name === "_id"));
  const groups = docs.fold(dict<Json, List<Json>>(order), (g: Dict<Json, List<Json>>, doc) => {
    const key = evaluate(identity, doc);
    return g.set(key, g.get(key).orElse(list<Json>()).append(doc));
  });
  return groups.fold(list<Json>(), (out: List<Json>, key, members) => out.append(obj(
    list<Field>({ name: "_id", value: key }).concat(wanted.map((f): Field => ({ name: f.name, value: accumulate(f.value, members) }))),
  )));
};
// L8: require leading `$` on $unwind path and clamp $limit/$skip safely
const unwoundPath = (docs: List<Json>, path: List<string>): List<Json> =>
  docs.flatMap((doc) => itemsOf(reach(doc, path)).map((item) => setAt(doc, path, 0, item)));
const unwound = (docs: List<Json>, expression: Json): List<Json> => {
  const name = textIn(expression);
  return name.startsWith("$") ? unwoundPath(docs, name.slice(1, name.length()).split(".")) : docs;
};
const clampedCount = (spec: Json): Int => {
  const n = numberIn(spec);
  return n <= 0.0 ? 0 : n.floor().toInt().orElse(1000000);
};
const stage = (docs: List<Json>, name: string, spec: Json): List<Json> =>
  name === "$match" ? docs.filter(compile(spec))
  : name === "$group" ? grouped(docs, spec)
  : name === "$sort" ? sorted(docs, spec)
  : name === "$project" ? projected(docs, spec)
  : name === "$unwind" ? unwound(docs, spec)
  : name === "$limit" ? docs.take(clampedCount(spec))
  : name === "$skip" ? docs.drop(clampedCount(spec))
  : name === "$count" ? list<Json>(obj(list<Field>({ name: textIn(spec), value: num(docs.len().toFloat()) })))
  : docs;
export const aggregate = (c: Collection, pipeline: Json): List<Json> => {
  const all = c.docs.fold(list<Json>(), (out: List<Json>, id, doc) => out.append(doc));
  return itemsOf(pipeline).fold(all, (docs: List<Json>, s) =>
    fieldsOf(s).fold(docs, (d: List<Json>, f) => stage(d, f.name, f.value)));
};

// ---- what a server asks besides ----
export const byId = (c: Collection, id: Int): Option<Json> => c.docs.get(id);
export const count = (c: Collection, query: Json): Int => matching(c, query).len();
export const size = (c: Collection): Int => c.docs.size();
// an index made later is filled from the documents already there
export const ensureIndex = (c: Collection, name: string): Collection => {
  const fresh: Index = { name: name, path: name.split("."), entries: dict<Json, Ids>(order) };
  return c.indexes.any((i) => i.name === name) ? c : {
    docs: c.docs,
    next: c.next,
    indexes: c.indexes.append(c.docs.fold(fresh, (index: Index, id, doc) => indexed(index, id, doc))),
  };
};
