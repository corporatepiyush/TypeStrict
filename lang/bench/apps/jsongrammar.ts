// The document of jsondoc.ts, read by a lexer and a grammar instead of the hand-written
// reader, to be measured against it. Both say the same of what they read.
import { write, type Json, type Field } from "../../lib/json";
const num = (value: number): Json => ({ tag: "num", value: value });
const str = (value: string): Json => ({ tag: "str", value: value });
const record = (i: Int): Json => ({ tag: "obj", fields: list<Field>(
  { name: "id", value: num(i.toFloat()) },
  { name: "name", value: str(`item "${i}"\n\tcafé`) },
  { name: "active", value: { tag: "bool", value: i % 3 === 0 } },
  { name: "score", value: num((i % 1000).toFloat() / 4.0) },
  { name: "tags", value: { tag: "arr", items: list(str("alpha"), str("beta\\gamma"), num((i % 97).toFloat())) } },
  { name: "owner", value: { tag: "obj", fields: list<Field>({ name: "team", value: str(`t${i % 17}`) }, { name: "since", value: { tag: "nul" } }) } },
) });
const document = (n: Int): Json => ({ tag: "arr", items: range(0, n).map(record) });

const L = lexer({
  text: "\"([^\"\\\\]|\\\\.)*\"", number: "-?(0|[1-9]\\d*)(\\.\\d+)?([eE][+-]?\\d+)?", yes: "true", no: "false",
  nothing: "null", open: "\\[", close: "\\]", brace: "\\{", unbrace: "\\}", comma: ",", colon: ":", space: skip("[ \\n\\r\\t]+"),
});
const unquote = (s: string): string =>
  s.slice(1, s.length() - 1).replace("\\n", "\n").replace("\\t", "\t").replace("\\\"", "\"").replace("\\\\", "\\");
const json: Grammar<Json> = recursive((json) => choice(
  L.token("text").map((t): Json => str(unquote(t.text))),
  L.token("number").map((t): Json => num(t.text.parseFloat().map((v): number => v).orElse(0.0))),
  L.token("yes").map((_): Json => ({ tag: "bool", value: true })),
  L.token("no").map((_): Json => ({ tag: "bool", value: false })),
  L.token("nothing").map((_): Json => ({ tag: "nul" })),
  enclosed(L.token("open"), sepBy(json, L.token("comma")), L.token("close")).map((items): Json => ({ tag: "arr", items: items })),
  enclosed(
    L.token("brace"),
    sepBy(L.token("text").then(L.token("colon"), (k, _) => unquote(k.text)).then(json, (name, value) => ({ name: name, value: value })), L.token("comma")),
    L.token("unbrace"),
  ).map((fields): Json => ({ tag: "obj", fields: fields })),
));

type Stats = { values: Int; sum: number; letters: Int };
const stats = (s: Stats, j: Json): Stats => {
  const seen: Stats = { values: s.values + 1, sum: s.sum, letters: s.letters };
  return match(j, {
    num: (x) => ({ values: seen.values, sum: seen.sum + x.value, letters: seen.letters }),
    str: (x) => ({ values: seen.values, sum: seen.sum, letters: seen.letters + x.value.length() }),
    arr: (x) => x.items.fold(seen, stats),
    obj: (x) => x.fields.fold(seen, (acc: Stats, f) => stats(acc, f.value)),
    _: () => seen,
  });
};

const round = (source: string, data: Bytes, n: Int, last: string): string => n <= 0 ? last : match(json.parse(source), {
  ok: (r) => {
    const s = stats({ values: 0, sum: 0.0, letters: 0 }, r.value);
    const again = write(r.value);
    return round(source, data, n - 1, `values=${s.values} sum=${s.sum.toFixed(2)} letters=${s.letters} same=${text(utf8(again) === data)}`);
  },
  err: (e) => `error at ${e.error.line}:${e.error.column}`,
});

const run = (): string => {
  const source = write(document(8000));
  const data = utf8(source);
  return `bytes=${data.length()} ${round(source, data, 5, "")}`;
};
export const main: Main = run();
