// Two-phase tokenizer + recursive-descent JSON parser matching lang/bench/apps/jsongrammar.ts.
"use strict";

function makeDoc(n) {
  const arr = new Array(n);
  for (let i = 0; i < n; i++) {
    arr[i] = {
      id: i,
      name: `item "${i}"\n\tcafé`,
      active: i % 3 === 0,
      score: (i % 1000) / 4.0,
      tags: ["alpha", "beta\\gamma", i % 97],
      owner: { team: `t${i % 17}`, since: null },
    };
  }
  return arr;
}

const TOKEN_RE = /"(?:[^"\\]|\\.)*"|-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?|true|false|null|[\[\]{},:]|[ \n\r\t]+/gy;

function tokenize(source) {
  const tokens = [];
  TOKEN_RE.lastIndex = 0;
  let pos = 0;
  const len = source.length;
  while (pos < len) {
    TOKEN_RE.lastIndex = pos;
    const m = TOKEN_RE.exec(source);
    if (!m) throw new Error(`lex error at ${pos}`);
    const t = m[0];
    pos = TOKEN_RE.lastIndex;
    const c = t.charCodeAt(0);
    if (c === 32 || c === 10 || c === 13 || c === 9) continue;
    tokens.push(t);
  }
  return tokens;
}

function unquote(s) {
  return s.slice(1, -1).replaceAll("\\n", "\n").replaceAll("\\t", "\t").replaceAll('\\"', '"').replaceAll("\\\\", "\\");
}

function parseGrammar(source) {
  const tokens = tokenize(source);
  let i = 0;
  function parseVal() {
    const t = tokens[i++];
    if (t === "{") {
      const obj = {};
      if (tokens[i] !== "}") {
        while (true) {
          const k = unquote(tokens[i++]);
          if (tokens[i++] !== ":") throw new Error("expected :");
          obj[k] = parseVal();
          if (tokens[i] === ",") { i++; continue; }
          break;
        }
      }
      if (tokens[i++] !== "}") throw new Error("expected }");
      return obj;
    }
    if (t === "[") {
      const arr = [];
      if (tokens[i] !== "]") {
        while (true) {
          arr.push(parseVal());
          if (tokens[i] === ",") { i++; continue; }
          break;
        }
      }
      if (tokens[i++] !== "]") throw new Error("expected ]");
      return arr;
    }
    if (t.charCodeAt(0) === 34) return unquote(t);
    if (t === "true") return true;
    if (t === "false") return false;
    if (t === "null") return null;
    return Number(t);
  }
  const v = parseVal();
  if (i !== tokens.length) throw new Error("trailing tokens");
  return v;
}

function stats(j, acc) {
  acc.values++;
  if (typeof j === "number") acc.sum += j;
  else if (typeof j === "string") acc.letters += j.length;
  else if (Array.isArray(j)) {
    for (let i = 0; i < j.length; i++) stats(j[i], acc);
  } else if (j !== null && typeof j === "object") {
    for (const k in j) stats(j[k], acc);
  }
}

const source = JSON.stringify(makeDoc(8000));
const byteLen = Buffer.byteLength(source, "utf8");
let last = "";
for (let r = 0; r < 5; r++) {
  const v = parseGrammar(source);
  const s = { values: 0, sum: 0.0, letters: 0 };
  stats(v, s);
  const again = JSON.stringify(v);
  last = `values=${s.values} sum=${s.sum.toFixed(2)} letters=${s.letters} same=${again === source}`;
}
console.log(`bytes=${byteLen} ${last}`);
