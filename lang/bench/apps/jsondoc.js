// The same reader and writer in idiomatic JavaScript.
const hexDigit = (c) => (c >= 48 && c <= 57 ? c - 48 : c >= 97 && c <= 102 ? c - 87 : c >= 65 && c <= 70 ? c - 55 : -1);
class Bad extends Error { constructor(at, what) { super(what); this.at = at; } }
const bad = (at, what) => { throw new Bad(at, what); };
const simple = { 34: 34, 92: 92, 47: 47, 110: 10, 116: 9, 114: 13, 98: 8, 102: 12 };

function parse(data) {
  let i = 0;
  const space = () => { while (data[i] === 32 || data[i] === 10 || data[i] === 9 || data[i] === 13) i++; };
  const decoder = new TextDecoder("utf-8", { fatal: true });
  const hex4 = (at) => { let t = 0; for (let k = 0; k < 4; k++) { const d = hexDigit(data[at + k]); if (d < 0) return -1; t = t * 16 + d; } return t; };
  const chars = () => {
    let from = i, out = "";
    for (;;) {
      if (i >= data.length) bad(i, "the string does not end");
      const c = data[i];
      if (c === 34) { out += decoder.decode(data.subarray(from, i)); i++; return out; }
      if (c === 92) {
        out += decoder.decode(data.subarray(from, i));
        const e = data[i + 1];
        if (e === 117) {
          const code = hex4(i + 2);
          const high = code >= 0xd800 && code < 0xdc00;
          const low = high ? hex4(i + 8) : 0;
          const paired = high && low >= 0xdc00 && low < 0xe000;
          if (code < 0 || (high && !paired)) bad(i, "a bad \\u escape");
          out += String.fromCodePoint(paired ? ((code - 0xd800) << 10) + (low - 0xdc00) + 0x10000 : code);
          i += paired ? 12 : 6;
        } else if (simple[e] !== undefined) { out += String.fromCharCode(simple[e]); i += 2; }
        else bad(i, "no such escape");
        from = i;
        continue;
      }
      if (c < 32) bad(i, "a control character in a string");
      i++;
    }
  };
  const word = (spelled, value) => {
    for (let k = 0; k < spelled.length; k++) if (data[i + k] !== spelled.charCodeAt(k)) bad(i, "not a value");
    i += spelled.length;
    return value;
  };
  const value = () => {
    space();
    const c = data[i];
    if (c === 34) { i++; return chars(); }
    if (c === 91) {
      i++; space();
      const items = [];
      if (data[i] === 93) { i++; return items; }
      for (;;) {
        items.push(value());
        space();
        if (data[i] === 44) { i++; continue; }
        if (data[i] === 93) { i++; return items; }
        bad(i, "expected , or ]");
      }
    }
    if (c === 123) {
      i++; space();
      const fields = [];
      if (data[i] === 125) { i++; return { fields }; }
      for (;;) {
        space();
        if (data[i] !== 34) bad(i, "expected a name");
        i++;
        const name = chars();
        space();
        if (data[i] !== 58) bad(i, "expected :");
        i++;
        fields.push([name, value()]);
        space();
        if (data[i] === 44) { i++; continue; }
        if (data[i] === 125) { i++; return { fields }; }
        bad(i, "expected , or }");
      }
    }
    if (c === 116) return word("true", true);
    if (c === 102) return word("false", false);
    if (c === 110) return word("null", null);
    const from = i;
    while (i < data.length && "0123456789-+.eE".includes(String.fromCharCode(data[i]))) i++;
    const n = Number(data.toString("latin1", from, i));
    if (i === from || Number.isNaN(n)) bad(from, "not a value");
    return n;
  };
  const v = value();
  space();
  if (i !== data.length) bad(i, "something follows the value");
  return v;
}

const quoted = (s) => `"${s.replaceAll("\\", "\\\\").replaceAll('"', '\\"').replaceAll("\n", "\\n").replaceAll("\t", "\\t").replaceAll("\r", "\\r")}"`;
const write = (j) =>
  j === null ? "null" : typeof j === "boolean" ? String(j) : typeof j === "number" ? String(j) : typeof j === "string" ? quoted(j)
  : Array.isArray(j) ? `[${j.map(write).join(",")}]` : `{${j.fields.map(([n, v]) => `${quoted(n)}:${write(v)}`).join(",")}}`;

const record = (i) => ({ fields: [
  ["id", i], ["name", `item "${i}"\n\tcafé`], ["active", i % 3 === 0], ["score", (i % 1000) / 4],
  ["tags", ["alpha", "beta\\gamma", i % 97]], ["owner", { fields: [["team", `t${i % 17}`], ["since", null]] }],
] });
const stats = (s, j) => {
  s.values++;
  if (typeof j === "number") s.sum += j;
  else if (typeof j === "string") s.letters += [...j].length;
  else if (Array.isArray(j)) for (const x of j) stats(s, x);
  else if (j !== null && typeof j === "object") for (const [, v] of j.fields) stats(s, v);
  return s;
};
const trial = (source) => {
  try { return `ok ${write(parse(Buffer.from(source)))}`; }
  catch (e) { return `at ${e.at}: ${e.message}`; }
};

const data = Buffer.from(write(Array.from({ length: 8000 }, (_, i) => record(i))));
let last = "";
for (let n = 0; n < 5; n++) {
  const value = parse(data);
  const s = stats({ values: 0, sum: 0, letters: 0 }, value);
  const again = write(value);
  last = `values=${s.values} sum=${s.sum.toFixed(2)} letters=${s.letters} same=${Buffer.from(again).equals(data)}`;
}
const trials = [
  ' { "a" : [ 1 , 2.5 , -3e2 , true , false , null ] } ', '"\\u00e9\\ud83d\\ude00\\n\\/"', "[]", "{}",
  "[1,]", '{"a" 1}', "{a:1}", '"open', "[1 2]", "tru", "1 2", '"\\x"', '"\\ud800"',
];
console.log(`bytes=${data.length} ${last}\n${trials.map(trial).join("\n")}`);
