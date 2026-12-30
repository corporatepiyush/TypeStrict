// A complete JSON reader and writer: escapes and surrogate pairs, numbers with exponents,
// errors with their position.
export type Json =
  | { tag: "nul" }
  | { tag: "bool"; value: boolean }
  | { tag: "num"; value: number }
  | { tag: "str"; value: string }
  | { tag: "arr"; items: List<Json> }
  | { tag: "obj"; fields: List<Field> };
export type Field = { name: string; value: Json };
export type Bad = { at: Int; what: string };
type Read = { value: Json; next: Int };
type Text = { chars: string; next: Int };

const byte_ = (data: Bytes, i: Int): Int => data.at(i).orElse(0);
const space = (data: Bytes, i: Int): Int => {
  const c = byte_(data, i);
  return c === 32 || c === 10 || c === 9 || c === 13 ? space(data, i + 1) : i;
};
const bad = <T>(at: Int, what: string): Result<T, Bad> => err<Bad, T>({ at: at, what: what });
const read = (value: Json, next: Int): Result<Read, Bad> => ok<Read, Bad>({ value: value, next: next });

const hexDigit = (c: Int): Int =>
  c >= 48 && c <= 57 ? c - 48
  : c >= 97 && c <= 102 ? c - 87
  : c >= 65 && c <= 70 ? c - 55
  : -1;
const hex4 = (data: Bytes, i: Int, n: Int, total: Int): Int => {
  const d = hexDigit(byte_(data, i));
  return n === 4 ? total : d < 0 ? -1 : hex4(data, i + 1, n + 1, total * 16 + d);
};
const one = (v: Int): Bytes => byteOf(v.toByteWrapping());
const encoded = (code: Int): Bytes =>
  code < 128 ? one(code)
  : code < 2048 ? one(code.shiftRight(6).or(192)).concat(one(code.and(63).or(128)))
  : code < 65536 ? joinBytes(list(one(code.shiftRight(12).or(224)), one(code.shiftRight(6).and(63).or(128)), one(code.and(63).or(128))))
  : joinBytes(list(one(code.shiftRight(18).or(240)), one(code.shiftRight(12).and(63).or(128)), one(code.shiftRight(6).and(63).or(128)), one(code.and(63).or(128))));
const simple = (c: Int): Int =>
  c === 34 || c === 92 || c === 47 ? c
  : c === 110 ? 10 : c === 116 ? 9 : c === 114 ? 13
  : c === 98 ? 8 : c === 102 ? 12 : -1;

const finished = (data: Bytes, from: Int, to: Int, parts: List<Bytes>): Result<Text, Bad> => {
  const last = data.slice(from, to);
  const whole = parts.len() === 0 ? last : joinBytes(parts.append(last));
  return match(whole.text(), {
    some: (s) => ok<Text, Bad>({ chars: s.value, next: to + 1 }),
    none: () => bad<Text>(from, "not UTF-8"),
  });
};
// `from` is where the run of plain bytes now being read began
const chars = (data: Bytes, i: Int, from: Int, parts: List<Bytes>): Result<Text, Bad> => {
  const c = byte_(data, i);
  return data.length() <= i ? bad<Text>(i, "the string does not end")
    : c === 34 ? finished(data, from, i, parts)
    : c === 92 ? escape(data, i, parts.append(data.slice(from, i)))
    : c < 32 ? bad<Text>(i, "a control character in a string")
    : chars(data, i + 1, from, parts);
};
const escape = (data: Bytes, i: Int, parts: List<Bytes>): Result<Text, Bad> => {
  const e = byte_(data, i + 1);
  const s = simple(e);
  return e === 117 ? unicode(data, i, hex4(data, i + 2, 0, 0), parts)
    : s < 0 ? bad<Text>(i, "no such escape")
    : chars(data, i + 2, i + 2, parts.append(one(s)));
};
const unicode = (data: Bytes, i: Int, code: Int, parts: List<Bytes>): Result<Text, Bad> => {
  const high = code >= 55296 && code < 56320;
  const loneLow = code >= 56320 && code < 57344;
  // L9: verify `\u` precedes the low surrogate before decoding so `":` cannot be smuggled past strings
  const hasLowEsc = high && byte_(data, i + 6) === 92 && byte_(data, i + 7) === 117;
  const low = hasLowEsc ? hex4(data, i + 8, 0, 0) : -1;
  const paired = hasLowEsc && low >= 56320 && low < 57344;
  const point = paired ? (code - 55296).shiftLeft(10) + (low - 56320) + 65536 : code;
  const next = i + (paired ? 12 : 6);
  return code < 0 || loneLow || (high && !paired) ? bad<Text>(i, "a bad \\u escape")
    : chars(data, next, next, parts.append(encoded(point)));
};

// A number is what JSON says and no more: `-`, a whole part with no leading zero, then a point
// and digits, then an exponent. The float reader alone would take `+1`, `01`, `1.` and `.5`.
const digit = (c: Int): boolean => c >= 48 && c <= 57;
const afterDigits = (data: Bytes, i: Int): Int => digit(byte_(data, i)) ? afterDigits(data, i + 1) : i;
// where the digits starting at i end, or -1 where there is none
const someDigits = (data: Bytes, i: Int): Int => digit(byte_(data, i)) ? afterDigits(data, i + 1) : -1;
const afterWhole = (data: Bytes, i: Int): Int => byte_(data, i) === 48 ? i + 1 : someDigits(data, i);
const afterFraction = (data: Bytes, i: Int): Int => i < 0 || byte_(data, i) !== 46 ? i : someDigits(data, i + 1);
const afterExponent = (data: Bytes, i: Int): Int => {
  const e = byte_(data, i);
  const sign = byte_(data, i + 1);
  return i < 0 || (e !== 101 && e !== 69) ? i : someDigits(data, sign === 43 || sign === 45 ? i + 2 : i + 1);
};
const numberEnd = (data: Bytes, at: Int): Int =>
  afterExponent(data, afterFraction(data, afterWhole(data, byte_(data, at) === 45 ? at + 1 : at)));
const number_ = (data: Bytes, at: Int): Result<Read, Bad> => {
  const end = numberEnd(data, at);
  return end < 0 ? bad<Read>(at, "not a value") : match(data.slice(at, end).text().orElse("").parseFloat(), {
    some: (n) => read({ tag: "num", value: n.value }, end),
    none: () => bad<Read>(at, "not a value"),
  });
};
const word = (data: Bytes, at: Int, spelled: Bytes, value: Json): Result<Read, Bad> =>
  data.slice(at, at + spelled.length()) === spelled ? read(value, at + spelled.length()) : bad<Read>(at, "not a value");

// Each list or object inside another takes stack, so there is a limit on how deep they go.
const deepest = 512;
const value_ = (data: Bytes, i: Int, depth: Int): Result<Read, Bad> => {
  const at = space(data, i);
  const c = byte_(data, at);
  return c === 34 ? chars(data, at + 1, at + 1, list<Bytes>()).map((s): Read => ({ value: { tag: "str", value: s.chars }, next: s.next }))
    : (c === 91 || c === 123) && depth === deepest ? bad<Read>(at, "nested too deeply")
    : c === 91 ? elements(data, space(data, at + 1), list<Json>(), depth + 1)
    : c === 123 ? members(data, space(data, at + 1), list<Field>(), depth + 1)
    : c === 116 ? word(data, at, utf8("true"), { tag: "bool", value: true })
    : c === 102 ? word(data, at, utf8("false"), { tag: "bool", value: false })
    : c === 110 ? word(data, at, utf8("null"), { tag: "nul" })
    : number_(data, at);
};
const elements = (data: Bytes, i: Int, items: List<Json>, depth: Int): Result<Read, Bad> =>
  byte_(data, i) === 93 && items.len() === 0 ? read({ tag: "arr", items: items }, i + 1)
  : Do(function* () {
      const item = yield* value_(data, i, depth);
      const after = space(data, item.next);
      const c = byte_(data, after);
      const all = items.append(item.value);
      return yield* c === 44 ? elements(data, after + 1, all, depth)
        : c === 93 ? read({ tag: "arr", items: all }, after + 1)
        : bad<Read>(after, "expected , or ]");
    });
const members = (data: Bytes, i: Int, fields: List<Field>, depth: Int): Result<Read, Bad> => {
  const at = space(data, i);
  const c = byte_(data, at);
  return c === 125 && fields.len() === 0 ? read({ tag: "obj", fields: fields }, at + 1)
    : c !== 34 ? bad<Read>(at, "expected a name")
    : Do(function* () {
        const name = yield* chars(data, at + 1, at + 1, list<Bytes>());
        const colon = space(data, name.next);
        const item = yield* byte_(data, colon) === 58 ? value_(data, colon + 1, depth) : bad<Read>(colon, "expected :");
        const after = space(data, item.next);
        const d = byte_(data, after);
        const all = fields.append({ name: name.chars, value: item.value });
        return yield* d === 44 ? members(data, after + 1, all, depth)
          : d === 125 ? read({ tag: "obj", fields: all }, after + 1)
          : bad<Read>(after, "expected , or }");
      });
};
export const parse = (data: Bytes): Result<Json, Bad> =>
  value_(data, 0, 0).andThen((r) => {
    const end = space(data, r.next);
    return end === data.length() ? ok<Json, Bad>(r.value) : bad<Json>(end, "something follows the value");
  });

// Every character below a space is written escaped, as the reader above requires.
const digits = utf8("0123456789abcdef");
const escaped = (c: Int): Bytes =>
  c === 34 ? utf8("\\\"") : c === 92 ? utf8("\\\\")
  : c === 10 ? utf8("\\n") : c === 9 ? utf8("\\t") : c === 13 ? utf8("\\r")
  : joinBytes(list(utf8("\\u00"), digits.slice(c / 16, c / 16 + 1), digits.slice(c % 16, c % 16 + 1)));
// the runs that need nothing are taken whole
const plain = (data: Bytes, i: Int, from: Int, parts: List<Bytes>): List<Bytes> => {
  const c = byte_(data, i);
  return data.length() <= i ? parts.append(data.slice(from, i))
    : c === 34 || c === 92 || c < 32 ? plain(data, i + 1, i + 1, parts.append(data.slice(from, i)).append(escaped(c)))
    : plain(data, i + 1, from, parts);
};
// where the first byte to escape is, or the length: most text has none, and is written as it is
const first = (data: Bytes, i: Int): Int => {
  const c = byte_(data, i);
  return data.length() <= i || c === 34 || c === 92 || c < 32 ? i : first(data, i + 1);
};
export const quoted = (s: string): string => {
  const data = utf8(s);
  const at = first(data, 0);
  return at === data.length() ? `"${s}"` : `"${joinBytes(plain(data, at, 0, list<Bytes>())).text().orElse("")}"`;
};
export const write = (j: Json): string => match(j, {
  nul: () => "null",
  bool: (x) => x.value ? "true" : "false",
  // L10: RFC 8259 forbids NaN/+Inf/-Inf; serialize non-finite numbers as JSON null
  num: (x) => match(finite(x.value), { some: (f) => text(f.value), none: () => "null" }),
  str: (x) => quoted(x.value),
  arr: (x) => `[${join(x.items.map(write), ",")}]`,
  obj: (x) => `{${join(x.fields.map((f) => `${quoted(f.name)}:${write(f.value)}`), ",")}}`,
});

