// The same store in idiomatic JavaScript: mutable Maps for documents and indexes.
const rank = (v) => (v === null ? 0 : typeof v === "boolean" ? 1 : typeof v === "number" ? 2 : typeof v === "string" ? 3 : Array.isArray(v) ? 4 : 5);
const compare = (a, b) => {
  if (rank(a) !== rank(b)) return rank(a) - rank(b);
  if (a === null) return 0;
  if (typeof a === "object") {
    const x = Array.isArray(a) ? a : Object.values(a), y = Array.isArray(b) ? b : Object.values(b);
    for (let i = 0; i < Math.min(x.length, y.length); i++) { const c = compare(x[i], y[i]); if (c !== 0) return c; }
    return x.length - y.length;
  }
  return a < b ? -1 : a > b ? 1 : 0;
};
const equal = (a, b) => compare(a, b) === 0;
const at = (doc, path) => {
  let here = doc;
  for (const name of path) {
    if (here === null || typeof here !== "object" || Array.isArray(here) || !Object.hasOwn(here, name)) return undefined;
    here = here[name];
  }
  return here;
};
const anyOf = (v, holds) => holds(v) || (Array.isArray(v) && v.some(holds));
const equalTo = (wanted) => (found) => (found === undefined ? wanted === null : anyOf(found, (v) => equal(v, wanted)));
const compared = (wanted, accept) => (found) =>
  found !== undefined && anyOf(found, (v) => rank(v) === rank(wanted) && accept(compare(v, wanted)));
const items = (v) => (Array.isArray(v) ? v : []);
const operator = (name, wanted) => {
  if (name === "$eq") return equalTo(wanted);
  if (name === "$ne") { const same = equalTo(wanted); return (f) => !same(f); }
  if (name === "$gt") return compared(wanted, (s) => s > 0);
  if (name === "$gte") return compared(wanted, (s) => s >= 0);
  if (name === "$lt") return compared(wanted, (s) => s < 0);
  if (name === "$lte") return compared(wanted, (s) => s <= 0);
  const each = items(wanted).map(equalTo);
  if (name === "$in") return (f) => each.some((t) => t(f));
  if (name === "$nin") return (f) => !each.some((t) => t(f));
  if (name === "$all") return (f) => each.every((t) => t(f));
  if (name === "$exists") return (f) => (f !== undefined) === wanted;
  if (name === "$size") return (f) => items(f).length === wanted;
  if (name === "$elemMatch") { const within = compile(wanted); return (f) => items(f).some(within); }
  if (name === "$not") { const test = condition(wanted); return (f) => !test(f); }
  return () => false;
};
const condition = (wanted) => {
  const names = wanted !== null && typeof wanted === "object" && !Array.isArray(wanted) ? Object.keys(wanted) : [];
  const tests = names[0]?.startsWith("$") ? names.map((n) => operator(n, wanted[n])) : [equalTo(wanted)];
  return (found) => tests.every((t) => t(found));
};
const clause = (name, wanted) => {
  if (name.startsWith("$")) {
    const queries = items(wanted).map(compile);
    if (name === "$and") return (d) => queries.every((q) => q(d));
    if (name === "$or") return (d) => queries.some((q) => q(d));
    if (name === "$nor") return (d) => !queries.some((q) => q(d));
  }
  const path = name.split(".");
  const test = condition(wanted);
  return (d) => test(at(d, path));
};
const compile = (query) => {
  const clauses = Object.keys(query).map((n) => clause(n, query[n]));
  return (doc) => clauses.every((c) => c(doc));
};

const collection = (indexed) => ({ docs: new Map(), next: 1, indexes: indexed.map((name) => ({ name, path: name.split("."), entries: new Map() })) });
const keysFor = (index, doc) => { const v = at(doc, index.path); return v === undefined ? [] : Array.isArray(v) ? v : [v]; };
const indexDoc = (c, id, doc) => {
  for (const index of c.indexes) for (const key of keysFor(index, doc)) {
    let ids = index.entries.get(key);
    if (!ids) index.entries.set(key, (ids = new Set()));
    ids.add(id);
  }
};
const unindexDoc = (c, id, doc) => {
  for (const index of c.indexes) for (const key of keysFor(index, doc)) {
    const ids = index.entries.get(key);
    ids?.delete(id);
    if (ids && ids.size === 0) index.entries.delete(key);
  }
};
const insert = (c, doc) => { c.docs.set(c.next, doc); indexDoc(c, c.next, doc); c.next++; };
const idsAt = (index, key) => [...(index.entries.get(key) ?? [])].sort((a, b) => a - b);
const through = (index, wanted) => {
  if (["string", "number", "boolean"].includes(typeof wanted)) return idsAt(index, wanted);
  if (wanted === null || typeof wanted !== "object" || Array.isArray(wanted)) return null;
  const low = wanted.$gt ?? wanted.$gte, high = wanted.$lt ?? wanted.$lte;
  if (low === undefined && high === undefined) return null;
  const keys = [...index.entries.keys()].filter((k) => (low === undefined || compare(k, low) >= 0) && (high === undefined || compare(k, high) <= 0));
  return [...new Set(keys.flatMap((k) => idsAt(index, k)))].sort((a, b) => a - b);
};
const plan = (c, query) => {
  for (const name of Object.keys(query)) {
    const index = c.indexes.find((i) => i.name === name);
    if (!index) continue;
    const ids = through(index, query[name]);
    if (ids !== null) return ids;
  }
  return null;
};
const matching = (c, query) => {
  const holds = compile(query);
  const ids = plan(c, query);
  const out = [];
  if (ids === null) { for (const [id, doc] of c.docs) if (holds(doc)) out.push([id, doc]); }
  else for (const id of ids) { const doc = c.docs.get(id) ?? null; if (holds(doc)) out.push([id, doc]); }
  return out;
};
const find = (c, query) => matching(c, query).map(([, d]) => d);
const explain = (c, query) => { const ids = plan(c, query); return ids === null ? `scan of ${c.docs.size}` : `index, ${ids.length} candidates`; };
const sorted = (docs, spec) => {
  const keys = Object.entries(spec).map(([n, d]) => [n.split("."), d < 0]);
  return [...docs].sort((a, b) => {
    for (const [path, down] of keys) {
      const c = compare(at(a, path) ?? null, at(b, path) ?? null);
      if (c !== 0) return down ? -c : c;
    }
    return 0;
  });
};
const projected = (docs, spec) => docs.map((d) => {
  const out = {};
  for (const name of Object.keys(spec)) { const v = at(d, name.split(".")); if (v !== undefined) out[name] = v; }
  return out;
});

const setAt = (doc, path, value, i = 0) => ({ ...doc, [path[i]]: i + 1 === path.length ? value : setAt(doc[path[i]] ?? {}, path, value, i + 1) });
const unsetAt = (doc, path, i = 0) => {
  if (i + 1 === path.length) { const { [path[i]]: _, ...rest } = doc; return rest; }
  return Object.hasOwn(doc, path[i]) ? { ...doc, [path[i]]: unsetAt(doc[path[i]], path, i + 1) } : doc;
};
const number = (v) => (typeof v === "number" ? v : 0);
const change = (doc, kind, path, value) =>
  kind === "$set" ? setAt(doc, path, value)
  : kind === "$inc" ? setAt(doc, path, number(at(doc, path)) + number(value))
  : kind === "$push" ? setAt(doc, path, [...items(at(doc, path) ?? null), value])
  : kind === "$unset" ? unsetAt(doc, path)
  : doc;
const updated = (doc, update) =>
  Object.entries(update).reduce((d, [op, fields]) => Object.entries(fields).reduce((inner, [n, v]) => change(inner, op, n.split("."), v), d), doc);
const updateMany = (c, query, update) => {
  for (const [id, doc] of matching(c, query)) {
    const next = updated(doc, update);
    unindexDoc(c, id, doc);
    c.docs.set(id, next);
    indexDoc(c, id, next);
  }
};
const deleteMany = (c, query) => { for (const [id, doc] of matching(c, query)) { unindexDoc(c, id, doc); c.docs.delete(id); } };

const evaluate = (expression, doc) =>
  typeof expression === "string" && expression.startsWith("$") ? at(doc, expression.slice(1).split(".")) ?? null : expression;
const accumulate = (spec, docs) => {
  const [[kind, expression]] = Object.entries(spec);
  const values = docs.map((d) => evaluate(expression, d));
  const total = () => values.reduce((t, v) => t + number(v), 0);
  if (kind === "$sum") return total();
  if (kind === "$avg") return total() / values.length;
  if (kind === "$min") return values.reduce((b, v) => (b === null || compare(v, b) < 0 ? v : b), null);
  if (kind === "$max") return values.reduce((b, v) => (b === null || compare(b, v) < 0 ? v : b), null);
  if (kind === "$push") return values;
  return null;
};
const grouped = (docs, spec) => {
  const groups = new Map();
  for (const d of docs) {
    const key = evaluate(spec._id ?? null, d);
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(d);
  }
  const wanted = Object.keys(spec).filter((n) => n !== "_id");
  return [...groups.keys()].sort(compare).map((key) => {
    const out = { _id: key };
    for (const n of wanted) out[n] = accumulate(spec[n], groups.get(key));
    return out;
  });
};
const stage = (docs, name, spec) =>
  name === "$match" ? docs.filter(compile(spec))
  : name === "$group" ? grouped(docs, spec)
  : name === "$sort" ? sorted(docs, spec)
  : name === "$project" ? projected(docs, spec)
  : name === "$unwind" ? docs.flatMap((d) => { const path = spec.slice(1).split("."); return items(at(d, path)).map((x) => setAt(d, path, x)); })
  : name === "$limit" ? docs.slice(0, spec)
  : name === "$skip" ? docs.slice(spec)
  : name === "$count" ? [{ [spec]: docs.length }]
  : docs;
const aggregate = (c, pipeline) =>
  pipeline.reduce((docs, s) => Object.entries(s).reduce((d, [n, v]) => stage(d, n, v), docs), [...c.docs.values()]);

module.exports = { collection, insert, find, explain, sorted, projected, aggregate, updateMany, deleteMany };
