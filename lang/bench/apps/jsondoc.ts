// The JSON library on a large document: written, read back and written again, then a set of
// inputs that are good and bad.
import { parse, write, type Json, type Field } from "../../lib/json";
const num = (value: number): Json => ({ tag: "num", value: value });
const str = (value: string): Json => ({ tag: "str", value: value });
const record = (i: Int): Json => ({ tag: "obj", fields: list<Field>(
  { name: "id", value: num(i.toFloat()) },
  { name: "name", value: str(`item "${i.show()}"\n\tcafé`) },
  { name: "active", value: { tag: "bool", value: i % 3 === 0 } },
  { name: "score", value: num((i % 1000).toFloat() / 4.0) },
  { name: "tags", value: { tag: "arr", items: list(str("alpha"), str("beta\\gamma"), num((i % 97).toFloat())) } },
  { name: "owner", value: { tag: "obj", fields: list<Field>({ name: "team", value: str(`t${(i % 17).show()}`) }, { name: "since", value: { tag: "nul" } }) } },
) });
const document = (n: Int): Json => ({ tag: "arr", items: range(0, n).map(record) });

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

const round = (data: Bytes, n: Int, last: string): string => n <= 0 ? last : match(parse(data), {
  ok: (r) => {
    const s = stats({ values: 0, sum: 0.0, letters: 0 }, r.value);
    const again = write(r.value);
    return round(data, n - 1, `values=${s.values.show()} sum=${s.sum.toFixed(2)} letters=${s.letters.show()} same=${text(utf8(again) === data)}`);
  },
  err: (e) => `error at ${e.error.at.show()}: ${e.error.what}`,
});

const trial = (source: string): string => match(parse(utf8(source)), {
  ok: (r) => `ok ${write(r.value)}`,
  err: (e) => `at ${e.error.at.show()}: ${e.error.what}`,
});

const run = (): string => {
  const data = utf8(write(document(8000)));
  const trials = list(
    " { \"a\" : [ 1 , 2.5 , -3e2 , true , false , null ] } ", "\"\\u00e9\\ud83d\\ude00\\n\\/\"", "[]", "{}",
    "[1,]", "{\"a\" 1}", "{a:1}", "\"open", "[1 2]", "tru", "1 2", "\"\\x\"", "\"\\ud800\"",
  );
  return `bytes=${data.length().show()} ${round(data, 5, "")}\n${join(trials.map(trial), "\n")}`;
};
export const main: Main = run();
