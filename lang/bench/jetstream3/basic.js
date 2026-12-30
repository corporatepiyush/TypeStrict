// BASIC: lexer, recursive-descent parser, AST, state, and interpreter (ARES-6 / JetStream 3.0).
// Standalone JS twin matching basic.ts byte-for-byte.
"use strict";

function createRNG(seed) {
  return function () {
    seed = ((seed + 0x7ed55d16) + (seed << 12)) & 0xffffffff;
    seed = ((seed ^ 0xc761c23c) ^ (seed >>> 19)) & 0xffffffff;
    seed = ((seed + 0x165667b1) + (seed << 5)) & 0xffffffff;
    seed = ((seed + 0xd3a2646c) ^ (seed << 9)) & 0xffffffff;
    seed = ((seed + 0xfd7046c5) + (seed << 3)) & 0xffffffff;
    seed = ((seed ^ 0xb55a4f09) ^ (seed >>> 16)) & 0xffffffff;
    return (seed & 0xfffffff) / 0x10000000;
  };
}

const KEYWORDS = new Set([
  "base", "data", "def", "dim", "end", "for", "go", "gosub", "goto", "if",
  "input", "let", "next", "on", "option", "print", "randomize", "read",
  "restore", "return", "step", "stop", "sub", "then", "to",
]);

function lex(source) {
  const tokens = [];
  const lines = source.split("\n");
  for (let idx = 0; idx < lines.length; idx++) {
    const line = lines[idx];
    const srcLine = idx + 1;
    let i = 0;
    const n = line.length;
    while (i < n && (line[i] === " " || line[i] === "\t" || line[i] === "\r")) i++;
    if (i >= n) continue;
    const numStart = i;
    while (i < n && line[i] >= "0" && line[i] <= "9") i++;
    const userLine = parseInt(line.slice(numStart, i), 10);
    tokens.push({ kind: "userLineNumber", text: line.slice(numStart, i), num: userLine, sourceLine: srcLine, userLine });
    while (true) {
      while (i < n && (line[i] === " " || line[i] === "\t" || line[i] === "\r")) i++;
      if (i >= n) break;
      const ch = line[i];
      if ((ch >= "a" && ch <= "z") || (ch >= "A" && ch <= "Z") || ch === "_") {
        const s = i++;
        while (i < n && ((line[i] >= "a" && line[i] <= "z") || (line[i] >= "A" && line[i] <= "Z") || (line[i] >= "0" && line[i] <= "9") || line[i] === "_")) i++;
        const raw = line.slice(s, i);
        const low = raw.toLowerCase();
        if (low === "rem") {
          tokens.push({ kind: "remark", text: line.slice(s), sourceLine: srcLine, userLine });
          break;
        }
        tokens.push({ kind: KEYWORDS.has(low) ? "keyword" : "identifier", text: raw, sourceLine: srcLine, userLine });
      } else if ((ch >= "0" && ch <= "9") || (ch === "." && i + 1 < n && line[i + 1] >= "0" && line[i + 1] <= "9")) {
        const s = i;
        if (ch === ".") {
          i++;
          while (i < n && line[i] >= "0" && line[i] <= "9") i++;
        } else {
          while (i < n && line[i] >= "0" && line[i] <= "9") i++;
          if (i < n && line[i] === ".") {
            i++;
            while (i < n && line[i] >= "0" && line[i] <= "9") i++;
          }
        }
        if (i < n && (line[i] === "e" || line[i] === "E")) {
          const expOrig = i;
          i++;
          if (i < n && (line[i] === "+" || line[i] === "-")) i++;
          if (i < n && line[i] >= "0" && line[i] <= "9") {
            while (i < n && line[i] >= "0" && line[i] <= "9") i++;
          } else {
            i = expOrig;
          }
        }
        const raw = line.slice(s, i);
        tokens.push({ kind: "number", text: raw, value: Number(raw), sourceLine: srcLine, userLine });
      } else if (ch === "\"") {
        const s = i++;
        let val = "";
        while (i < n) {
          if (line[i] === "\"") {
            if (i + 1 < n && line[i + 1] === "\"") {
              val += "\"";
              i += 2;
            } else {
              i++;
              break;
            }
          } else {
            val += line[i++];
          }
        }
        tokens.push({ kind: "string", text: line.slice(s, i), value: val, sourceLine: srcLine, userLine });
      } else if ((ch === "<" && (line[i + 1] === ">" || line[i + 1] === "=")) || (ch === ">" && line[i + 1] === "=")) {
        tokens.push({ kind: "operator", text: line.slice(i, i + 2), sourceLine: srcLine, userLine });
        i += 2;
      } else {
        tokens.push({ kind: "operator", text: ch, sourceLine: srcLine, userLine });
        i++;
      }
    }
    tokens.push({ kind: "newLine", text: "\n", sourceLine: srcLine, userLine });
  }
  tokens.push({ kind: "eof", text: "<eof>", sourceLine: lines.length + 1, userLine: 0 });
  return tokens;
}

function parseProgram(source) {
  const toks = lex(source);
  let pos = 0;
  const statements = new Map();
  const data = [];
  let base = 0;

  const peek = (off = 0) => toks[pos + off] || { kind: "eof", text: "<eof>", sourceLine: 0, userLine: 0 };
  const next = () => toks[pos++];

  function isStrExpr() {
    const t = peek();
    if (t.kind === "string") return true;
    if (t.kind === "identifier") return peek(1).text === "$";
    return false;
  }

  function parseNumArgs() {
    const args = [];
    do {
      args.push(parseNumExpr());
      if (peek().text !== ",") break;
      next();
    } while (true);
    next(); // ')'
    return args;
  }

  function parsePrimary() {
    const t = next();
    if (t.kind === "identifier") {
      const name = t.text.toLowerCase();
      if (peek().text === "(") {
        next();
        return { tag: "apply", name, params: parseNumArgs() };
      }
      return { tag: "apply", name, params: [] };
    }
    if (t.kind === "number") return { tag: "const", value: t.value };
    if (t.kind === "operator" && t.text === "(") {
      const e = parseNumExpr();
      next(); // ')'
      return e;
    }
    throw new Error("Unexpected token: " + t.text);
  }

  function parseFactor() {
    let e = parsePrimary();
    while (peek().text === "^") {
      next();
      e = { tag: "pow", left: e, right: parsePrimary() };
    }
    return e;
  }

  function parseTerm() {
    let e = parseFactor();
    while (peek().text === "*" || peek().text === "/") {
      const op = next().text;
      e = { tag: op === "*" ? "mul" : "div", left: e, right: parseFactor() };
    }
    return e;
  }

  function parseNumExpr() {
    let neg = false;
    if (peek().text === "+") next();
    else if (peek().text === "-") { neg = true; next(); }
    let e = parseTerm();
    if (neg) e = { tag: "neg", term: e };
    while (peek().text === "+" || peek().text === "-") {
      const op = next().text;
      e = { tag: op === "+" ? "add" : "sub", left: e, right: parseTerm() };
    }
    return e;
  }

  function parseStrExpr() {
    const t = next();
    if (t.kind === "string") return { tag: "strConst", value: t.value };
    if (t.kind === "identifier") {
      next(); // '$'
      return { tag: "strVar", name: t.text.toLowerCase() };
    }
    throw new Error("Expected string expr: " + t.text);
  }

  function parseVarRef() {
    const name = next().text.toLowerCase();
    let params = [];
    if (peek().text === "(") {
      next();
      params = parseNumArgs();
    }
    return { name, params };
  }

  function parseCond() {
    if (isStrExpr()) {
      const left = parseStrExpr();
      const op = next().text;
      const right = parseStrExpr();
      return { tag: "strCmp", op, left, right };
    }
    const left = parseNumExpr();
    const op = next().text;
    const right = parseNumExpr();
    return { tag: "numCmp", op, left, right };
  }

  function parseStatement() {
    const lineTok = next();
    const lineNumber = lineTok.num;
    const cmdTok = next();
    let stmt;
    if (cmdTok.kind === "remark") {
      stmt = { lineNumber, kind: "noop" };
    } else {
      const kw = cmdTok.text.toLowerCase();
      switch (kw) {
        case "def": {
          const name = next().text.toLowerCase();
          const params = [];
          if (peek().text === "(") {
            next();
            do {
              params.push(next().text.toLowerCase());
              if (peek().text !== ",") break;
              next();
            } while (true);
            next(); // ')'
          }
          if (peek().text === "=") next();
          stmt = { lineNumber, kind: "def", name, params, expr: parseNumExpr() };
          break;
        }
        case "let": {
          if (peek(1).text === "$") {
            const name = next().text.toLowerCase();
            next(); // '$'
            next(); // '='
            stmt = { lineNumber, kind: "letStr", name, expr: parseStrExpr() };
          } else {
            const variable = parseVarRef();
            next(); // '='
            stmt = { lineNumber, kind: "letNum", variable, expr: parseNumExpr() };
          }
          break;
        }
        case "goto":
          stmt = { lineNumber, kind: "goto", target: parseInt(next().text, 10) };
          break;
        case "gosub":
          stmt = { lineNumber, kind: "gosub", target: parseInt(next().text, 10) };
          break;
        case "go": {
          const sub = next().text.toLowerCase();
          stmt = { lineNumber, kind: sub === "to" ? "goto" : "gosub", target: parseInt(next().text, 10) };
          break;
        }
        case "if": {
          const cond = parseCond();
          next(); // 'then'
          const target = parseInt(next().text, 10);
          stmt = { lineNumber, kind: "if", cond, target };
          break;
        }
        case "return":
          stmt = { lineNumber, kind: "return" };
          break;
        case "stop":
          stmt = { lineNumber, kind: "stop" };
          break;
        case "on": {
          const expr = parseNumExpr();
          if (peek().text.toLowerCase() === "go") { next(); next(); } else next();
          const targets = [];
          for (;;) {
            targets.push(parseInt(next().text, 10));
            if (peek().text !== ",") break;
            next();
          }
          stmt = { lineNumber, kind: "on", expr, targets };
          break;
        }
        case "for": {
          const variable = next().text.toLowerCase();
          next(); // '='
          const initial = parseNumExpr();
          next(); // 'to'
          const limit = parseNumExpr();
          let step = { tag: "const", value: 1 };
          if (peek().text.toLowerCase() === "step") {
            next();
            step = parseNumExpr();
          }
          if (peek().kind === "newLine") next();
          const lastStmt = parseStatements();
          stmt = { lineNumber, kind: "for", variable, initial, limit, step, nextLine: lastStmt.lineNumber };
          lastStmt.forLine = lineNumber;
          statements.set(lineNumber, stmt);
          return stmt;
        }
        case "next":
          stmt = { lineNumber, kind: "next", variable: next().text.toLowerCase(), forLine: 0 };
          break;
        case "print": {
          const items = [];
          while (peek().kind !== "newLine" && peek().kind !== "eof") {
            if (peek().text === ",") { next(); items.push({ tag: "comma" }); }
            else if (peek().text === ";") { next(); }
            else if (peek().text.toLowerCase() === "tab") {
              next(); next(); // '('
              items.push({ tag: "tab", value: parseNumExpr() });
              if (peek().text === ")") next();
            } else if (isStrExpr()) {
              items.push({ tag: "str", value: parseStrExpr() });
            } else {
              items.push({ tag: "num", value: parseNumExpr() });
            }
          }
          stmt = { lineNumber, kind: "print", items };
          break;
        }
        case "read": {
          const items = [];
          for (;;) {
            items.push(parseVarRef());
            if (peek().text !== ",") break;
            next();
          }
          stmt = { lineNumber, kind: "read", items };
          break;
        }
        case "restore":
          stmt = { lineNumber, kind: "restore" };
          break;
        case "data": {
          for (;;) {
            let sign = 1;
            if (peek().text === "+") next();
            else if (peek().text === "-") { sign = -1; next(); }
            data.push(sign * next().value);
            if (peek().text !== ",") break;
            next();
          }
          stmt = { lineNumber, kind: "noop" };
          break;
        }
        case "dim": {
          const items = [];
          for (;;) {
            const name = next().text.toLowerCase();
            next(); // '('
            const bounds = [parseInt(next().text, 10)];
            if (peek().text === ",") { next(); bounds.push(parseInt(next().text, 10)); }
            next(); // ')'
            items.push({ name, bounds });
            if (peek().text !== ",") break;
            next();
          }
          stmt = { lineNumber, kind: "dim", items };
          break;
        }
        case "option":
          next(); // 'base'
          base = parseInt(next().text, 10);
          stmt = { lineNumber, kind: "noop" };
          break;
        case "end":
          stmt = { lineNumber, kind: "end" };
          break;
        default:
          stmt = { lineNumber, kind: "noop" };
      }
    }
    statements.set(lineNumber, stmt);
    if (peek().kind === "newLine") next();
    return stmt;
  }

  function parseStatements() {
    let st;
    do {
      st = parseStatement();
    } while (st.kind !== "next" && st.kind !== "end" && peek().kind !== "eof");
    return st;
  }

  parseStatements();
  const sortedKeys = Array.from(statements.keys()).sort((a, b) => a - b);
  return { statements, sortedKeys, data, base };
}

function findCeilingKey(sortedKeys, target) {
  let lo = 0, hi = sortedKeys.length;
  while (lo < hi) {
    const mid = (lo + hi) >>> 1;
    if (sortedKeys[mid] < target) lo = mid + 1;
    else hi = mid;
  }
  return lo < sortedKeys.length ? sortedKeys[lo] : null;
}

function runBasicProgram(source) {
  const prog = parseProgram(source);
  const values = new Map();
  const strings = new Map();
  const forStates = new Map();
  const subStack = [];
  let dataIndex = 0;
  let nextLine = 0;
  const rng = createRNG(49734321);
  let outLen = 0;
  let outLines = 0;
  let outHash = 0;

  function emitLine(s) {
    for (let i = 0; i < s.length; i++) {
      outHash = (Math.imul(outHash, 31) + s.charCodeAt(i)) & 0x7fffffff;
    }
    outHash = (Math.imul(outHash, 31) + 10) & 0x7fffffff;
    outLen += s.length + 1;
    outLines++;
  }

  function evalNum(e) {
    switch (e.tag) {
      case "const": return e.value;
      case "neg": return -evalNum(e.term);
      case "pow": return Math.pow(evalNum(e.left), evalNum(e.right));
      case "mul": return evalNum(e.left) * evalNum(e.right);
      case "div": return evalNum(e.left) / evalNum(e.right);
      case "add": return evalNum(e.left) + evalNum(e.right);
      case "sub": return evalNum(e.left) - evalNum(e.right);
      case "apply": {
        const args = e.params.map(evalNum);
        switch (e.name) {
          case "rnd": return rng();
          case "abs": return Math.abs(args[0]);
          case "atn": return Math.atan(args[0]);
          case "cos": return Math.cos(args[0]);
          case "exp": return Math.exp(args[0]);
          case "int": return Math.floor(args[0]);
          case "log": return Math.log(args[0]);
          case "sgn": return Math.sign(args[0]);
          case "sin": return Math.sin(args[0]);
          case "sqr": return Math.sqrt(args[0]);
          case "tan": return Math.tan(args[0]);
        }
        const found = values.get(e.name);
        if (!found) return 0;
        if (found.tag === "scalar") return found.value;
        if (found.tag === "array1") return found.data[Math.floor(args[0])] || 0;
        if (found.tag === "array2") return found.data[Math.floor(args[0]) * found.dim2 + Math.floor(args[1])] || 0;
        if (found.tag === "func") {
          const saved = [];
          for (let i = 0; i < found.params.length; i++) {
            const p = found.params[i];
            saved.push([p, values.has(p), values.get(p)]);
            values.set(p, { tag: "scalar", value: args[i] });
          }
          const res = evalNum(found.expr);
          for (const [p, had, prev] of saved) {
            if (had) values.set(p, prev);
            else values.delete(p);
          }
          return res;
        }
        return 0;
      }
    }
  }

  function evalStr(e) {
    if (e.tag === "strConst") return e.value;
    return strings.get(e.name) || "";
  }

  function evalCond(c) {
    if (c.tag === "strCmp") {
      const l = evalStr(c.left), r = evalStr(c.right);
      return c.op === "=" ? l === r : l !== r;
    }
    const l = evalNum(c.left), r = evalNum(c.right);
    switch (c.op) {
      case "=": return l === r;
      case "<>": return l !== r;
      case "<": return l < r;
      case ">": return l > r;
      case "<=": return l <= r;
      default: return l >= r;
    }
  }

  function assignVar(ref, value) {
    const args = ref.params.map(evalNum);
    if (args.length === 0) {
      values.set(ref.name, { tag: "scalar", value });
    } else if (args.length === 1) {
      let entry = values.get(ref.name);
      if (!entry || entry.tag !== "array1") {
        entry = { tag: "array1", data: new Array(11).fill(0) };
        values.set(ref.name, entry);
      }
      entry.data[Math.floor(args[0])] = value;
    } else {
      let entry = values.get(ref.name);
      if (!entry || entry.tag !== "array2") {
        entry = { tag: "array2", dim1: 11, dim2: 11, data: new Array(121).fill(0) };
        values.set(ref.name, entry);
      }
      entry.data[Math.floor(args[0]) * entry.dim2 + Math.floor(args[1])] = value;
    }
  }

  while (nextLine !== null) {
    const key = findCeilingKey(prog.sortedKeys, nextLine);
    if (key === null) break;
    const stmt = prog.statements.get(key);
    nextLine = key + 1;
    switch (stmt.kind) {
      case "def":
        values.set(stmt.name, { tag: "func", params: stmt.params, expr: stmt.expr });
        break;
      case "letNum":
        assignVar(stmt.variable, evalNum(stmt.expr));
        break;
      case "letStr":
        strings.set(stmt.name, evalStr(stmt.expr));
        break;
      case "goto":
        nextLine = stmt.target;
        break;
      case "gosub":
        subStack.push(nextLine);
        nextLine = stmt.target;
        break;
      case "if":
        if (evalCond(stmt.cond)) nextLine = stmt.target;
        break;
      case "return":
        nextLine = subStack.length > 0 ? subStack.pop() : null;
        break;
      case "stop":
      case "end":
        nextLine = null;
        break;
      case "on": {
        const idx = Math.floor(evalNum(stmt.expr)) - 1;
        nextLine = idx >= 0 && idx < stmt.targets.length ? stmt.targets[idx] : null;
        break;
      }
      case "for": {
        const initial = evalNum(stmt.initial);
        const limit = evalNum(stmt.limit);
        const step = evalNum(stmt.step);
        values.set(stmt.variable, { tag: "scalar", value: initial });
        forStates.set(stmt.lineNumber, { variable: stmt.variable, limit, step });
        if ((initial - limit) * Math.sign(step) > 0) nextLine = stmt.nextLine + 1;
        break;
      }
      case "next": {
        const fs = forStates.get(stmt.forLine);
        if (fs) {
          const cur = (values.get(fs.variable) || { value: 0 }).value;
          const updated = cur + fs.step;
          values.set(fs.variable, { tag: "scalar", value: updated });
          if ((updated - fs.limit) * Math.sign(fs.step) <= 0) nextLine = stmt.forLine + 1;
        }
        break;
      }
      case "print": {
        let s = "";
        for (const item of stmt.items) {
          if (item.tag === "comma") {
            while (s.length % 14 !== 0) s += " ";
          } else if (item.tag === "tab") {
            const col = Math.max(Math.round(evalNum(item.value)), 1);
            while (s.length % col !== 0) s += " ";
          } else if (item.tag === "str") {
            s += evalStr(item.value);
          } else {
            const v = evalNum(item.value);
            s += v === 0 ? "0" : String(v);
          }
        }
        emitLine(s);
        break;
      }
      case "read":
        for (const item of stmt.items) {
          const v = prog.data[dataIndex++] || 0;
          assignVar(item, v);
        }
        break;
      case "restore":
        dataIndex = 0;
        break;
      case "dim":
        for (const item of stmt.items) {
          if (item.bounds.length === 1) {
            values.set(item.name, { tag: "array1", data: new Array(item.bounds[0] + 1).fill(0) });
          } else {
            const d1 = item.bounds[0] + 1;
            const d2 = item.bounds[1] + 1;
            values.set(item.name, { tag: "array2", dim1: d1, dim2: d2, data: new Array(d1 * d2).fill(0) });
          }
        }
        break;
      case "noop":
        break;
    }
  }
  return { outLen, outLines, outHash };
}

const programs = [
  "10 print \"hello, world!\"\n20 end",
  "10 let x = 0\n20 let x = x + 1\n30 print x\n40 if x < 10 then 20\n50 end",
  "10 print int(rnd * 100)\n20 end\n",
  "10 let value = int(rnd * 2000)\n20 print value\n30 if value <> 100 then 10\n40 end",
  [
    "10 dim a(2000)",
    "20 for i = 2 to 2000",
    "30 let a(i) = 1",
    "40 next i",
    "50 for i = 2 to sqr(2000)",
    "60 if a(i) = 0 then 100",
    "70 for j = i ^ 2 to 2000 step i",
    "80 let a(j) = 0",
    "90 next j",
    "100 next i",
    "110 for i = 2 to 2000",
    "120 if a(i) = 0 then 140",
    "130 print i",
    "140 next i",
    "150 end",
    "",
  ].join("\n"),
  [
    "10 rem Matrix, DEF, DATA/READ, GOSUB/RETURN, string comparison",
    "20 def f(x, y) = x * x + 3 * y - 1",
    "30 dim m(10, 10)",
    "40 data 3, 5, 7, 11, 13, 17, 19, 23",
    "50 let acc = 0",
    "60 for i = 1 to 8",
    "70 read v",
    "80 let acc = acc + f(i, v)",
    "90 next i",
    "100 restore",
    "110 read firstv",
    "120 let tag$ = \"ok\"",
    "130 if tag$ <> \"ok\" then 250",
    "140 for r = 0 to 10",
    "150 for c = 0 to 10",
    "160 let m(r, c) = r * 11 + c",
    "170 next c",
    "180 next r",
    "190 let diag = 0",
    "200 for k = 0 to 10",
    "210 gosub 300",
    "220 next k",
    "230 print tag$; \":\"; acc; \":\"; firstv; \":\"; diag",
    "240 goto 320",
    "250 print \"FAIL\"",
    "260 goto 320",
    "300 let diag = diag + m(k, k) + abs(-k) * sgn(k - 5)",
    "310 return",
    "320 end",
  ].join("\n"),
];

let len = 0;
let lines = 0;
let hash = 0;
for (let round = 0; round < 20; round++) {
  for (const prog of programs) {
    const r = runBasicProgram(prog);
    len += r.outLen;
    lines += r.outLines;
    hash = (Math.imul(hash, 131) + r.outHash) & 0x7fffffff;
  }
}
console.log(`${len} ${lines} ${hash}`);
