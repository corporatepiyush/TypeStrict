// Helpers are checked where they are called, so a recursive grammar may pass itself to one.
type Json =
  | { tag: "atom"; value: string }
  | { tag: "list"; items: List<Json> }
  | { tag: "object"; fields: List<{ key: string; value: Json }> };
const L = lexer({
  atom: "-?\\d+(\\.\\d+)?|true|false|null", text: "\"[^\"\\\\]*\"", open: "\\[", close: "\\]",
  brace: "\\{", unbrace: "\\}", comma: ",", colon: ":", space: skip("\\s+"),
});
const atom: Grammar<Json> = choice(L.token("atom"), L.token("text")).map((t) => ({ tag: "atom", value: t.text }));
const listed = <A, B, C>(open: Grammar<B>, item: Grammar<A>, close: Grammar<C>): Grammar<List<A>> =>
  enclosed(open, sepBy(item, L.token("comma")), close);
const json: Grammar<Json> = recursive((json) => choice(
  atom,
  listed(L.token("open"), json, L.token("close")).map((items) => ({ tag: "list", items: items })),
  listed(
    L.token("brace"),
    L.token("text").then(L.token("colon"), (k, _) => k.text).then(json, (key, value) => ({ key: key, value: value })),
    L.token("unbrace"),
  ).map((fields) => ({ tag: "object", fields: fields })),
));
const show = (j: Json): string => match(j, {
  atom: (a) => a.value,
  list: (l) => `[${join(l.items.map(show), ",")}]`,
  object: (o) => `{${join(o.fields.map((f) => `${f.key}=${show(f.value)}`), ",")}}`,
});
const read = (source: string): string => match(json.parse(source), {
  ok: (o) => show(o.value),
  err: (e) => `${e.error.line}:${e.error.column} expected ${join(e.error.expected, "/")}, found ${e.error.found}`,
});
export const main: Main = Do(function* () {
  yield* print(read("[1, {\"a\": [true, null], \"b\": {}}, []]"));
  yield* print(read("{\"a\": 1,}"));
  yield* print(read("[1,\n 2 3]"));
  return yield* print(read("tru"));
});
