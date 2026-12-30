// Rich TOML-subset lexer, LL(1) recursive-descent parser, validator, and
// canonical serializer (JavaScript twin of ini_toml_parser.ts).
"use strict";

const textEncoder = new TextEncoder();

// Lexer matching TypeStrict's lexer({...}) with longest-match / first-wins semantics
const TOKEN_RE = /"(?:[^"\\]|\\.)*"|true(?![a-zA-Z0-9_-])|false(?![a-zA-Z0-9_-])|-?(?:0|[1-9]\d*)|[a-zA-Z_][a-zA-Z0-9_-]*|\[|\]|\{|\}|=|,|\.|#[^\n]*|[ \t\r\n]+/gy;

function tokenize(src) {
  const tokens = [];
  let pos = 0;
  let line = 1;
  let col = 1;
  const n = src.length;
  while (pos < n) {
    TOKEN_RE.lastIndex = pos;
    const m = TOKEN_RE.exec(src);
    if (!m) return { ok: false, line, column: col };
    const t = m[0];
    const startLine = line;
    const startCol = col;
    for (let k = 0; k < t.length; k++) {
      if (t.charCodeAt(k) === 10) { line++; col = 1; }
      else col++;
    }
    pos = TOKEN_RE.lastIndex;
    const c = t.charCodeAt(0);
    if (c === 32 || c === 9 || c === 13 || c === 10 || c === 35) continue;
    let kind;
    if (c === 34) kind = "str";
    else if (t === "true") kind = "yes";
    else if (t === "false") kind = "no";
    else if (c === 91) kind = "lbracket";
    else if (c === 93) kind = "rbracket";
    else if (c === 123) kind = "lbrace";
    else if (c === 125) kind = "rbrace";
    else if (c === 61) kind = "eq";
    else if (c === 44) kind = "comma";
    else if (c === 46) kind = "dot";
    else if (c === 45 || (c >= 48 && c <= 57)) kind = "num";
    else kind = "ident";
    tokens.push({ kind, text: t, line: startLine, column: startCol });
  }
  return { ok: true, tokens, endLine: line, endCol: col };
}

function unquote(s) {
  return s.slice(1, -1)
    .replaceAll("\\n", "\n")
    .replaceAll("\\t", "\t")
    .replaceAll('\\"', '"')
    .replaceAll("\\\\", "\\");
}

function quote(s) {
  return `"${s.replaceAll("\\", "\\\\").replaceAll('"', '\\"').replaceAll("\n", "\\n").replaceAll("\t", "\\t")}"`;
}

function parseToml(src) {
  const lex = tokenize(src);
  if (!lex.ok) return lex;
  const toks = lex.tokens;
  let pos = 0;
  let err = null;

  function fail() {
    if (!err) {
      if (pos < toks.length) err = { ok: false, line: toks[pos].line, column: toks[pos].column };
      else err = { ok: false, line: lex.endLine, column: lex.endCol };
    }
  }

  function expect(kind) {
    if (pos >= toks.length || toks[pos].kind !== kind) {
      fail();
      return null;
    }
    return toks[pos++];
  }

  function parseVal() {
    if (pos >= toks.length) { fail(); return null; }
    const tok = toks[pos];
    if (tok.kind === "str") { pos++; return { tag: "str", value: unquote(tok.text) }; }
    if (tok.kind === "num") { pos++; return { tag: "int", value: parseInt(tok.text, 10) }; }
    if (tok.kind === "yes") { pos++; return { tag: "bool", value: true }; }
    if (tok.kind === "no") { pos++; return { tag: "bool", value: false }; }
    if (tok.kind === "lbracket") {
      pos++;
      const items = [];
      if (pos < toks.length && toks[pos].kind !== "rbracket") {
        while (true) {
          const v = parseVal();
          if (err) return null;
          items.push(v);
          if (pos < toks.length && toks[pos].kind === "comma") { pos++; continue; }
          break;
        }
      }
      if (!expect("rbracket")) return null;
      return { tag: "arr", items };
    }
    if (tok.kind === "lbrace") {
      pos++;
      const entries = [];
      if (pos < toks.length && toks[pos].kind !== "rbrace") {
        while (true) {
          const k = expect("ident"); if (!k) return null;
          if (!expect("eq")) return null;
          const v = parseVal(); if (err) return null;
          entries.push({ key: k.text, value: v });
          if (pos < toks.length && toks[pos].kind === "comma") { pos++; continue; }
          break;
        }
      }
      if (!expect("rbrace")) return null;
      return { tag: "table", entries };
    }
    fail();
    return null;
  }

  function parseEntry() {
    const k = expect("ident"); if (!k) return null;
    if (!expect("eq")) return null;
    const v = parseVal(); if (err) return null;
    return { key: k.text, value: v };
  }

  function parseHeader() {
    if (!expect("lbracket")) return null;
    const first = expect("ident"); if (!first) return null;
    const parts = [first.text];
    while (pos < toks.length && toks[pos].kind === "dot") {
      pos++;
      const next = expect("ident"); if (!next) return null;
      parts.push(next.text);
    }
    if (!expect("rbracket")) return null;
    return parts.join(".");
  }

  const sections = [];
  while (pos < toks.length && toks[pos].kind === "lbracket") {
    const name = parseHeader(); if (err) return err;
    const entries = [];
    while (pos < toks.length && toks[pos].kind === "ident") {
      const e = parseEntry(); if (err) return err;
      entries.push(e);
    }
    sections.push({ name, entries });
  }
  if (pos !== toks.length) {
    fail();
    return err;
  }
  return { ok: true, value: sections };
}

function serializeVal(v) {
  switch (v.tag) {
    case "str": return quote(v.value);
    case "int": return String(v.value);
    case "bool": return v.value ? "true" : "false";
    case "arr": return `[${v.items.map(serializeVal).join(", ")}]`;
    case "table": return `{ ${v.entries.map((e) => `${e.key} = ${serializeVal(e.value)}`).join(", ")} }`;
  }
  return "";
}

function serializeDoc(secs) {
  return secs
    .map((sec) => `[${sec.name}]\n${sec.entries.map((e) => `${e.key} = ${serializeVal(e.value)}`).join("\n")}`)
    .join("\n\n");
}

function findSec(secs, name) {
  for (let i = 0; i < secs.length; i++) if (secs[i].name === name) return secs[i];
  return null;
}

function findEntry(entries, key) {
  for (let i = 0; i < entries.length; i++) if (entries[i].key === key) return entries[i].value;
  return null;
}

function validateConfig(secs) {
  const errs = [];
  const svcSec = findSec(secs, "service");
  const netSec = findSec(secs, "network.http");
  const upSec = findSec(secs, "routing.upstream");

  const nameV = svcSec ? findEntry(svcSec.entries, "name") : null;
  const name = nameV && nameV.tag === "str" && nameV.value.length >= 3 && nameV.value.length <= 32 && !nameV.value.includes(" ")
    ? nameV.value : null;
  if (name === null) errs.push("badName");

  const hostV = netSec ? findEntry(netSec.entries, "host") : null;
  const host = hostV && hostV.tag === "str" && hostV.value.length >= 4 && hostV.value.includes(".")
    ? hostV.value : null;
  if (host === null) errs.push("badHost");

  const portV = netSec ? findEntry(netSec.entries, "port") : null;
  const port = portV && portV.tag === "int" && portV.value >= 1 && portV.value <= 65535 ? portV.value : null;
  if (port === null) errs.push("badPort");

  const workersV = netSec ? findEntry(netSec.entries, "workers") : null;
  const workers = workersV && workersV.tag === "int" && workersV.value >= 1 && workersV.value <= 256 ? workersV.value : null;
  if (workers === null) errs.push("badWorkers");

  const primV = upSec ? findEntry(upSec.entries, "primary") : null;
  const primEntries = primV && primV.tag === "table" ? primV.entries : null;
  const upPortV = primEntries ? findEntry(primEntries, "port") : null;
  const upPort = upPortV && upPortV.tag === "int" && upPortV.value >= 1 && upPortV.value <= 65535 ? upPortV.value : null;
  if (upPort === null) errs.push("badUpstreamPort");

  const upWeightV = primEntries ? findEntry(primEntries, "weight") : null;
  const upWeight = upWeightV && upWeightV.tag === "int" && upWeightV.value >= 1 && upWeightV.value <= 100 ? upWeightV.value : null;
  if (upWeight === null) errs.push("badUpstreamWeight");

  if (errs.length > 0) return { ok: false, errs };
  return { ok: true, value: { name, host, port, workers, upstreamPort: upPort, upstreamWeight: upWeight } };
}

function countVal(s, v) {
  s.values++;
  if (v.tag === "str") s.strChars += v.value.length;
  else if (v.tag === "int") s.intSum += v.value;
  else if (v.tag === "arr") {
    for (let i = 0; i < v.items.length; i++) countVal(s, v.items[i]);
  } else if (v.tag === "table") {
    for (let i = 0; i < v.entries.length; i++) countVal(s, v.entries[i].value);
  }
}

const envs = ["prod", "staging", "canary", "dev"];
const regions = ["us-east", "eu-west", "ap-south", "us-west"];

function makeConfigSource(i) {
  const bad = i % 25 === 24;
  const svcName = bad && i % 50 === 49 ? "x" : `svc-${envs[i % 4]}-${i % 97}`;
  const httpPort = bad ? 70000 + i : 8000 + (i % 50000);
  const workers = 2 + (i % 64);
  const upPort = 9000 + ((i * 17) % 20000);
  const upWeight = 1 + (i % 100);
  const negBias = -10 - (i % 500);
  const reg = regions[(i * 3) % 4];
  let out = `# Generated config #${i}\n` +
    `[service]\n` +
    `name = "${svcName}"\n` +
    `env = "${envs[i % 4]}"\n` +
    `enabled = ${i % 3 !== 0}\n` +
    `banner = "node \\"${i}\\"\\n\\tpath\\\\v${i % 9}"\n` +
    `bias = ${negBias}\n\n` +
    `# HTTP listener settings\n` +
    `[network.http]\n` +
    `host = "api-${i % 19}.${reg}.internal"\n` +
    `port = ${httpPort}\n` +
    `workers = ${workers}\n` +
    `tls = ${i % 2 === 0}\n` +
    `ports_alt = [${8080 + (i % 10)}, ${8443 + (i % 10)}, [${10 + (i % 5)}, ${20 + (i % 7)}]]\n\n` +
    `[limits]\n` +
    `max_conn = ${1024 + (i % 4096)}\n` +
    `timeouts = [${50 + (i % 50)}, ${200 + (i % 100)}, ${1000 + (i % 500)}]\n` +
    `matrix = [[${i % 11}, ${i % 13}], [${-1 - (i % 7)}, ${100 + (i % 29)}]]\n` +
    `tags = ["edge", "region-${reg}", "tier-${i % 3}"]\n\n` +
    `[routing.upstream]\n` +
    `primary = { host = "up-${i % 13}.${reg}.svc", port = ${upPort}, weight = ${upWeight}, active = true }\n` +
    `backup = { host = "bk-${i % 11}.${reg}.svc", port = ${upPort + 1}, weight = ${101 - upWeight}, active = ${i % 5 !== 0} }\n` +
    `retries = { count = ${1 + (i % 5)}, backoff = [${10 + (i % 20)}, ${40 + (i % 40)}, ${160 + (i % 80)}] }\n`;
  for (let k = 0; k < 12; k++) {
    const seed = i * 13 + k * 7;
    const p = 10000 + ((seed * 37) % 40000);
    out += `\n[routing.rule_${k}]\n` +
      `match = "/v${1 + (seed % 3)}/svc-${seed % 19}/items"\n` +
      `enabled = ${seed % 4 !== 0}\n` +
      `priority = ${-50 + (seed % 200)}\n` +
      `header = "X-Trace-\\"${seed % 99}\\"\\treg\\\\${reg}"\n` +
      `weights = [${1 + (seed % 10)}, ${10 + (seed % 20)}, [${seed % 7}, ${seed % 13}]]\n` +
      `target = { host = "ep-${seed % 23}.${reg}.svc", port = ${p}, tls = ${seed % 2 === 0}, tags = ["r${k}", "${reg}"] }\n`;
  }
  return out;
}

function fnvUpdate(buf, h) {
  for (let i = 0; i < buf.length; i++) h = Math.imul(h ^ buf[i], 16777619) >>> 0;
  return h;
}

let parsedOk = 0, validOk = 0, validErrs = 0, canonicalMatch = 0, canonicalBytes = 0, portSum = 0;
let checksum = 2166136261 >>> 0;
const stats = { values: 0, intSum: 0, strChars: 0 };

for (let i = 0; i < 600; i++) {
  const src = makeConfigSource(i);
  const parsed = parseToml(src);
  if (!parsed.ok) continue;
  parsedOk++;
  const secs = parsed.value;
  const canon = serializeDoc(secs);
  const cb = textEncoder.encode(canon);
  canonicalBytes += cb.length;
  checksum = fnvUpdate(cb, checksum);
  const p2 = parseToml(canon);
  if (p2.ok && serializeDoc(p2.value) === canon) canonicalMatch++;
  for (let s = 0; s < secs.length; s++) {
    for (let e = 0; e < secs[s].entries.length; e++) countVal(stats, secs[s].entries[e].value);
  }
  const vc = validateConfig(secs);
  if (vc.ok) {
    validOk++;
    portSum += vc.value.port + vc.value.upstreamPort + vc.value.workers + vc.value.upstreamWeight + vc.value.name.length + vc.value.host.length;
  } else {
    validErrs += vc.errs.length;
  }
}

const bad = parseToml("[bad\nkey = 1");
const badSyntax = bad.ok ? "ok" : `err@${bad.line}:${bad.column}`;
console.log(
  `configs=600 parsed=${parsedOk} valid=${validOk} errs=${validErrs} canonOk=${canonicalMatch} canonBytes=${canonicalBytes} vals=${stats.values} intSum=${stats.intSum} strChars=${stats.strChars} portSum=${portSum} checksum=${checksum} syntax=${badSyntax}`,
);
