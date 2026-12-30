// JSON written and read back by a parser written in the language: string building and
// character-level scanning (in the spirit of JetStream's json tests).
type Json =
  | { tag: "num"; value: Int }
  | { tag: "str"; value: string }
  | { tag: "arr"; items: List<Json> }
  | { tag: "obj"; fields: List<Field> };
type Field = { name: string; value: Json };

const num = (value: Int): Json => ({ tag: "num", value: value });
const str = (value: string): Json => ({ tag: "str", value: value });
const item = (i: Int): Json => ({ tag: "obj", fields: list<Field>(
  { name: "id", value: num(i) },
  { name: "name", value: str(`item ${i.show()}`) },
  { name: "tags", value: { tag: "arr", items: list(str("a"), str("b"), num(i * i)) } },
) });
const document = (n: Int): Json => ({ tag: "arr", items: range(0, n).map(item) });

const write = (j: Json): string => match(j, {
  num: (x) => x.value.show(),
  str: (x) => `"${x.value}"`,
  arr: (x) => `[${join(x.items.map(write), ",")}]`,
  obj: (x) => `{${join(x.fields.map((f) => `"${f.name}":${write(f.value)}`), ",")}}`,
});

type Read = { value: Json; next: Int };
const byte_ = (text: Bytes, i: Int): Int => text.at(i).orElse(0);
const quote = 34;
const comma = 44;
const openArray = 91;
const closeArray = 93;
const openObject = 123;
const closeObject = 125;
const stringEnd = (text: Bytes, i: Int): Int => byte_(text, i) === quote ? i : stringEnd(text, i + 1);
const digits = (text: Bytes, i: Int, total: Int): Read => {
  const c = byte_(text, i);
  return c >= 48 && c <= 57 ? digits(text, i + 1, total * 10 + (c - 48)) : { value: num(total), next: i };
};
const text_ = (text: Bytes, from: Int, to: Int): string => text.slice(from, to).text().orElse("");
const value_ = (text: Bytes, i: Int): Read => {
  const c = byte_(text, i);
  return c === quote ? { value: str(text_(text, i + 1, stringEnd(text, i + 1))), next: stringEnd(text, i + 1) + 1 }
    : c === openArray ? array_(text, i + 1, list<Json>())
    : c === openObject ? object_(text, i + 1, list<Field>())
    : digits(text, i, 0);
};
const array_ = (text: Bytes, i: Int, items: List<Json>): Read => {
  const c = byte_(text, i);
  return c === closeArray ? { value: { tag: "arr", items: items }, next: i + 1 }
    : c === comma ? array_(text, i + 1, items)
    : element(text, value_(text, i), items);
};
const element = (text: Bytes, read: Read, items: List<Json>): Read => array_(text, read.next, items.append(read.value));
const object_ = (text: Bytes, i: Int, fields: List<Field>): Read => {
  const c = byte_(text, i);
  return c === closeObject ? { value: { tag: "obj", fields: fields }, next: i + 1 }
    : c === comma ? object_(text, i + 1, fields)
    : member(text, i + 1, stringEnd(text, i + 1), fields);
};
const member = (text: Bytes, from: Int, to: Int, fields: List<Field>): Read => {
  const read = value_(text, to + 2);
  return object_(text, read.next, fields.append({ name: text_(text, from, to), value: read.value }));
};

const total = (j: Json): Int => match(j, {
  num: (x) => x.value,
  str: (x) => x.value.length(),
  arr: (x) => x.items.fold(0, (t, i) => t + total(i)),
  obj: (x) => x.fields.fold(0, (t, f) => t + total(f.value)),
});

const round = (n: Int, sum_: Int, length: Int): string => {
  const written = write(document(2000));
  const read = value_(utf8(written), 0).value;
  return n <= 0 ? `${sum_.show()} ${length.show()}` : round(n - 1, sum_ + total(read), written.length());
};
export const main: Main = round(20, 0, 0);
