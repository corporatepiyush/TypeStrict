// BASIC: lexer, recursive-descent parser, AST, state, and interpreter (ARES-6 / JetStream 3.0).
// Faithfully ports ARES-6/Basic (lexer.js, parser.js, ast.js, state.js, number.js, random.js,
// benchmark.js): line-numbered BASIC with expressions, arrays, FOR-NEXT, IF-THEN, GOTO,
// GOSUB-RETURN, DEF functions, DATA/READ/RESTORE, native math functions, and Octane RNG.

type U32 = Integer<"u32">;

// ---- Octane / ARES-6 Robert Jenkins 32-bit hash RNG ----

const initialRngSeed: U32 = 49734321;

const nextRng = (seed: U32): { seed: U32; value: number } => {
  const s1 = seed.addWrapping(0x7ed55d16).addWrapping(seed.shiftLeft(12));
  const s2 = s1.xor(0xc761c23c).xor(s1.shiftRight(19));
  const s3 = s2.addWrapping(0x165667b1).addWrapping(s2.shiftLeft(5));
  const s4 = s3.addWrapping(0xd3a2646c).xor(s3.shiftLeft(9));
  const s5 = s4.addWrapping(0xfd7046c5).addWrapping(s4.shiftLeft(3));
  const s6 = s5.xor(0xb55a4f09).xor(s5.shiftRight(16));
  const masked = s6.and(0x0fffffff).widen();
  return { seed: s6, value: masked.toFloat() / 268435456.0 };
};

// ---- Lexer ----

type TokenKind =
  | { tag: "userLineNumber"; num: Int }
  | { tag: "keyword" }
  | { tag: "identifier" }
  | { tag: "number"; value: number }
  | { tag: "string"; value: string }
  | { tag: "operator" }
  | { tag: "remark" }
  | { tag: "newLine" }
  | { tag: "eof" };

type Token = {
  kind: TokenKind;
  text: string;
  sourceLine: Int;
  userLine: Int;
};

const byteAt = (b: Bytes, i: Int): Int => b.at(i).orElse(-1);
const isSpace = (c: Int): boolean => c === 32 || c === 9 || c === 13;
const isDigit = (c: Int): boolean => c >= 48 && c <= 57;
const isAlpha = (c: Int): boolean => (c >= 65 && c <= 90) || (c >= 97 && c <= 122);
const isIdentStart = (c: Int): boolean => isAlpha(c) || c === 95;
const isIdentCont = (c: Int): boolean => isIdentStart(c) || isDigit(c);
const sliceStr = (b: Bytes, from: Int, to: Int): string => b.slice(from, to).text().orElse("");

const isKeywordWord = (w: string): boolean =>
  w === "base" || w === "data" || w === "def" || w === "dim" || w === "end"
  || w === "for" || w === "go" || w === "gosub" || w === "goto" || w === "if"
  || w === "input" || w === "let" || w === "next" || w === "on" || w === "option"
  || w === "print" || w === "randomize" || w === "read" || w === "restore"
  || w === "return" || w === "step" || w === "stop" || w === "sub"
  || w === "then" || w === "to";

const skipSpaces = (b: Bytes, i: Int, n: Int): Int =>
  i < n && isSpace(byteAt(b, i)) ? skipSpaces(b, i + 1, n) : i;

const scanDigits = (b: Bytes, i: Int, n: Int): Int =>
  i < n && isDigit(byteAt(b, i)) ? scanDigits(b, i + 1, n) : i;

const scanIdent = (b: Bytes, i: Int, n: Int): Int =>
  i < n && isIdentCont(byteAt(b, i)) ? scanIdent(b, i + 1, n) : i;

const scanNumber = (b: Bytes, pos: Int, n: Int): Int => {
  const c0 = byteAt(b, pos);
  const afterMantissa = c0 === 46
    ? scanDigits(b, pos + 1, n)
    : scanNumberAfterInt(b, scanDigits(b, pos, n), n);
  return scanNumberExp(b, afterMantissa, n);
};

const scanNumberAfterInt = (b: Bytes, i: Int, n: Int): Int =>
  i < n && byteAt(b, i) === 46 ? scanDigits(b, i + 1, n) : i;

const scanNumberExp = (b: Bytes, i: Int, n: Int): Int => {
  const c = byteAt(b, i);
  return c === 101 || c === 69
    ? scanNumberExpSign(b, i, i + 1, n)
    : i;
};

const scanNumberExpSign = (b: Bytes, orig: Int, i: Int, n: Int): Int => {
  const c = byteAt(b, i);
  const start = (c === 43 || c === 45) ? i + 1 : i;
  return start < n && isDigit(byteAt(b, start)) ? scanDigits(b, start + 1, n) : orig;
};

const scanStringLit = (b: Bytes, i: Int, n: Int, parts: List<string>, segStart: Int): { end: Int; value: string } => {
  const c = byteAt(b, i);
  return i >= n
    ? { end: i, value: join(parts.append(sliceStr(b, segStart, i)), "") }
    : c === 34
      ? (byteAt(b, i + 1) === 34
          ? scanStringLit(b, i + 2, n, parts.append(sliceStr(b, segStart, i + 1)), i + 2)
          : { end: i + 1, value: join(parts.append(sliceStr(b, segStart, i)), "") })
      : scanStringLit(b, i + 1, n, parts, segStart);
};

const lexLineTokens = (
  b: Bytes,
  pos: Int,
  n: Int,
  srcLine: Int,
  userLine: Int,
  out: List<Token>,
): List<Token> => {
  const i = skipSpaces(b, pos, n);
  return i >= n
    ? out.append({ kind: { tag: "newLine" }, text: "\n", sourceLine: srcLine, userLine: userLine })
    : lexOneToken(b, i, n, srcLine, userLine, out);
};

const lexOneToken = (
  b: Bytes,
  i: Int,
  n: Int,
  srcLine: Int,
  userLine: Int,
  out: List<Token>,
): List<Token> => {
  const c = byteAt(b, i);
  const c1 = i + 1 < n ? byteAt(b, i + 1) : -1;
  return isIdentStart(c)
    ? lexWordToken(b, i, scanIdent(b, i + 1, n), n, srcLine, userLine, out)
    : isDigit(c) || (c === 46 && isDigit(c1))
    ? lexNumberToken(b, i, scanNumber(b, i, n), n, srcLine, userLine, out)
    : c === 34
    ? lexStringToken(b, i, scanStringLit(b, i + 1, n, list<string>(), i + 1), n, srcLine, userLine, out)
    : (c === 60 && (c1 === 62 || c1 === 61)) || (c === 62 && c1 === 61)
    ? lexLineTokens(b, i + 2, n, srcLine, userLine, out.append({
        kind: { tag: "operator" }, text: sliceStr(b, i, i + 2), sourceLine: srcLine, userLine: userLine,
      }))
    : lexLineTokens(b, i + 1, n, srcLine, userLine, out.append({
        kind: { tag: "operator" }, text: sliceStr(b, i, i + 1), sourceLine: srcLine, userLine: userLine,
      }));
};

const lexWordToken = (
  b: Bytes,
  start: Int,
  end: Int,
  n: Int,
  srcLine: Int,
  userLine: Int,
  out: List<Token>,
): List<Token> => {
  const raw = sliceStr(b, start, end);
  const low = raw.toLowerCase();
  return low === "rem"
    ? out
        .append({ kind: { tag: "remark" }, text: sliceStr(b, start, n), sourceLine: srcLine, userLine: userLine })
        .append({ kind: { tag: "newLine" }, text: "\n", sourceLine: srcLine, userLine: userLine })
    : lexLineTokens(b, end, n, srcLine, userLine, out.append({
        kind: isKeywordWord(low) ? { tag: "keyword" } : { tag: "identifier" },
        text: raw,
        sourceLine: srcLine,
        userLine: userLine,
      }));
};

const lexNumberToken = (
  b: Bytes,
  start: Int,
  end: Int,
  n: Int,
  srcLine: Int,
  userLine: Int,
  out: List<Token>,
): List<Token> => {
  const raw = sliceStr(b, start, end);
  const val: number = match(raw.parseFloat(), { some: (f) => f.value, none: () => 0.0 });
  return lexLineTokens(b, end, n, srcLine, userLine, out.append({
    kind: { tag: "number", value: val }, text: raw, sourceLine: srcLine, userLine: userLine,
  }));
};

const lexStringToken = (
  b: Bytes,
  start: Int,
  res: { end: Int; value: string },
  n: Int,
  srcLine: Int,
  userLine: Int,
  out: List<Token>,
): List<Token> =>
  lexLineTokens(b, res.end, n, srcLine, userLine, out.append({
    kind: { tag: "string", value: res.value }, text: sliceStr(b, start, res.end), sourceLine: srcLine, userLine: userLine,
  }));

const lexLinesLoop = (lines: List<string>, idx: Int, out: List<Token>): List<Token> =>
  idx >= lines.len()
    ? out.append({ kind: { tag: "eof" }, text: "<eof>", sourceLine: idx + 1, userLine: 0 })
    : lexSingleLine(lines, idx, utf8(lines.at(idx)), out);

const lexSingleLine = (lines: List<string>, idx: Int, b: Bytes, out: List<Token>): List<Token> => {
  const n = b.length();
  const i = skipSpaces(b, 0, n);
  return i >= n
    ? lexLinesLoop(lines, idx + 1, out)
    : lexLineWithNumber(lines, idx, b, i, scanDigits(b, i, n), n, out);
};

const lexLineWithNumber = (
  lines: List<string>,
  idx: Int,
  b: Bytes,
  start: Int,
  end: Int,
  n: Int,
  out: List<Token>,
): List<Token> => {
  const raw = sliceStr(b, start, end);
  const uLine = raw.parseInt().orElse(0);
  const out1 = out.append({
    kind: { tag: "userLineNumber", num: uLine },
    text: raw,
    sourceLine: idx + 1,
    userLine: uLine,
  });
  return lexLinesLoop(lines, idx + 1, lexLineTokens(b, end, n, idx + 1, uLine, out1));
};

const lex = (source: string): List<Token> => lexLinesLoop(source.split("\n"), 0, list<Token>());

// ---- AST ----

type NumExpr =
  | { tag: "const"; value: number }
  | { tag: "apply"; name: string; params: List<NumExpr> }
  | { tag: "pow"; left: NumExpr; right: NumExpr }
  | { tag: "mul"; left: NumExpr; right: NumExpr }
  | { tag: "div"; left: NumExpr; right: NumExpr }
  | { tag: "neg"; term: NumExpr }
  | { tag: "add"; left: NumExpr; right: NumExpr }
  | { tag: "sub"; left: NumExpr; right: NumExpr };

type StrExpr =
  | { tag: "strConst"; value: string }
  | { tag: "strVar"; name: string };

type Cond =
  | { tag: "numCmp"; op: string; left: NumExpr; right: NumExpr }
  | { tag: "strCmp"; op: string; left: StrExpr; right: StrExpr };

type VarRef = { name: string; params: List<NumExpr> };

type PrintItem =
  | { tag: "comma" }
  | { tag: "tab"; value: NumExpr }
  | { tag: "str"; value: StrExpr }
  | { tag: "num"; value: NumExpr };

type DimItem = { name: string; bounds: List<Int> };

type StmtKind =
  | { tag: "def"; name: string; params: List<string>; expr: NumExpr }
  | { tag: "letNum"; variable: VarRef; expr: NumExpr }
  | { tag: "letStr"; name: string; expr: StrExpr }
  | { tag: "goto"; target: Int }
  | { tag: "gosub"; target: Int }
  | { tag: "if"; cond: Cond; target: Int }
  | { tag: "return" }
  | { tag: "stop" }
  | { tag: "on"; expr: NumExpr; targets: List<Int> }
  | { tag: "for"; variable: string; initial: NumExpr; limit: NumExpr; step: NumExpr; nextLine: Int }
  | { tag: "next"; variable: string; forLine: Int }
  | { tag: "print"; items: List<PrintItem> }
  | { tag: "read"; items: List<VarRef> }
  | { tag: "restore" }
  | { tag: "dim"; items: List<DimItem> }
  | { tag: "end" }
  | { tag: "noop" };

type Stmt = {
  lineNumber: Int;
  sourceLine: Int;
  kind: StmtKind;
};

type Program = {
  statements: Dict<Int, Stmt>;
  data: List<number>;
  base: Int;
};

// ---- Recursive-Descent Parser ----

type PRes<T> = { value: T; pos: Int };

const eofTok: Token = { kind: { tag: "eof" }, text: "<eof>", sourceLine: 0, userLine: 0 };
const peekAt = (toks: List<Token>, pos: Int): Token => toks.get(pos).orElse(eofTok);

const isStrExprAt = (toks: List<Token>, pos: Int): boolean => {
  const t0 = peekAt(toks, pos);
  return match(t0.kind, {
    string: () => true,
    identifier: () => peekAt(toks, pos + 1).text === "$",
    _: () => false,
  });
};

const parseNumArgList = (toks: List<Token>, pos: Int, acc: List<NumExpr>): PRes<List<NumExpr>> => {
  const first = parseNumExpr(toks, pos);
  const acc1 = acc.append(first.value);
  return peekAt(toks, first.pos).text === ","
    ? parseNumArgList(toks, first.pos + 1, acc1)
    : { value: acc1, pos: first.pos + 1 }; // consume ')'
};

const parsePrimary = (toks: List<Token>, pos: Int): PRes<NumExpr> => {
  const tok = peekAt(toks, pos);
  return match(tok.kind, {
    identifier: (): PRes<NumExpr> => {
      const name = tok.text.toLowerCase();
      return peekAt(toks, pos + 1).text === "("
        ? parseApplyArgs(toks, pos + 2, name)
        : { value: { tag: "apply", name: name, params: list<NumExpr>() }, pos: pos + 1 };
    },
    number: (n): PRes<NumExpr> => ({ value: { tag: "const", value: n.value }, pos: pos + 1 }),
    operator: (): PRes<NumExpr> => tok.text === "("
      ? parseParenExpr(toks, pos + 1)
      : { value: { tag: "const", value: 0.0 }, pos: pos + 1 },
    _: (): PRes<NumExpr> => ({ value: { tag: "const", value: 0.0 }, pos: pos + 1 }),
  });
};

const parseApplyArgs = (toks: List<Token>, pos: Int, name: string): PRes<NumExpr> => {
  const args = parseNumArgList(toks, pos, list<NumExpr>());
  return { value: { tag: "apply", name: name, params: args.value }, pos: args.pos };
};

const parseParenExpr = (toks: List<Token>, pos: Int): PRes<NumExpr> => {
  const inner = parseNumExpr(toks, pos);
  return { value: inner.value, pos: inner.pos + 1 }; // consume ')'
};

const parseFactorTail = (toks: List<Token>, pos: Int, left: NumExpr): PRes<NumExpr> =>
  peekAt(toks, pos).text === "^"
    ? parseFactorStep(toks, pos + 1, left)
    : { value: left, pos: pos };

const parseFactorStep = (toks: List<Token>, pos: Int, left: NumExpr): PRes<NumExpr> => {
  const right = parsePrimary(toks, pos);
  return parseFactorTail(toks, right.pos, { tag: "pow", left: left, right: right.value });
};

const parseFactor = (toks: List<Token>, pos: Int): PRes<NumExpr> => {
  const p = parsePrimary(toks, pos);
  return parseFactorTail(toks, p.pos, p.value);
};

const parseTermTail = (toks: List<Token>, pos: Int, left: NumExpr): PRes<NumExpr> => {
  const op = peekAt(toks, pos).text;
  return op === "*"
    ? parseTermMul(toks, pos + 1, left)
    : op === "/"
    ? parseTermDiv(toks, pos + 1, left)
    : { value: left, pos: pos };
};

const parseTermMul = (toks: List<Token>, pos: Int, left: NumExpr): PRes<NumExpr> => {
  const r = parseFactor(toks, pos);
  return parseTermTail(toks, r.pos, { tag: "mul", left: left, right: r.value });
};

const parseTermDiv = (toks: List<Token>, pos: Int, left: NumExpr): PRes<NumExpr> => {
  const r = parseFactor(toks, pos);
  return parseTermTail(toks, r.pos, { tag: "div", left: left, right: r.value });
};

const parseTerm = (toks: List<Token>, pos: Int): PRes<NumExpr> => {
  const f = parseFactor(toks, pos);
  return parseTermTail(toks, f.pos, f.value);
};

const parseExprTail = (toks: List<Token>, pos: Int, left: NumExpr): PRes<NumExpr> => {
  const op = peekAt(toks, pos).text;
  return op === "+"
    ? parseExprAdd(toks, pos + 1, left)
    : op === "-"
    ? parseExprSub(toks, pos + 1, left)
    : { value: left, pos: pos };
};

const parseExprAdd = (toks: List<Token>, pos: Int, left: NumExpr): PRes<NumExpr> => {
  const r = parseTerm(toks, pos);
  return parseExprTail(toks, r.pos, { tag: "add", left: left, right: r.value });
};

const parseExprSub = (toks: List<Token>, pos: Int, left: NumExpr): PRes<NumExpr> => {
  const r = parseTerm(toks, pos);
  return parseExprTail(toks, r.pos, { tag: "sub", left: left, right: r.value });
};

const parseNumExpr = (toks: List<Token>, pos: Int): PRes<NumExpr> => {
  const t = peekAt(toks, pos).text;
  const neg = t === "-";
  const p0 = (t === "+" || t === "-") ? pos + 1 : pos;
  const first = parseTerm(toks, p0);
  const signed: NumExpr = neg ? { tag: "neg", term: first.value } : first.value;
  return parseExprTail(toks, first.pos, signed);
};

const parseStrExpr = (toks: List<Token>, pos: Int): PRes<StrExpr> => {
  const tok = peekAt(toks, pos);
  return match(tok.kind, {
    string: (s): PRes<StrExpr> => ({ value: { tag: "strConst", value: s.value }, pos: pos + 1 }),
    identifier: (): PRes<StrExpr> => ({ value: { tag: "strVar", name: tok.text.toLowerCase() }, pos: pos + 2 }), // consume '$'
    _: (): PRes<StrExpr> => ({ value: { tag: "strConst", value: "" }, pos: pos + 1 }),
  });
};

const parseVarRef = (toks: List<Token>, pos: Int): PRes<VarRef> => {
  const name = peekAt(toks, pos).text.toLowerCase();
  return peekAt(toks, pos + 1).text === "("
    ? parseVarRefArgs(toks, pos + 2, name)
    : { value: { name: name, params: list<NumExpr>() }, pos: pos + 1 };
};

const parseVarRefArgs = (toks: List<Token>, pos: Int, name: string): PRes<VarRef> => {
  const args = parseNumArgList(toks, pos, list<NumExpr>());
  return { value: { name: name, params: args.value }, pos: args.pos };
};

const parseCond = (toks: List<Token>, pos: Int): PRes<Cond> =>
  isStrExprAt(toks, pos) ? parseStrCond(toks, pos) : parseNumCond(toks, pos);

const parseStrCond = (toks: List<Token>, pos: Int): PRes<Cond> => {
  const l = parseStrExpr(toks, pos);
  const op = peekAt(toks, l.pos).text;
  const r = parseStrExpr(toks, l.pos + 1);
  return { value: { tag: "strCmp", op: op, left: l.value, right: r.value }, pos: r.pos };
};

const parseNumCond = (toks: List<Token>, pos: Int): PRes<Cond> => {
  const l = parseNumExpr(toks, pos);
  const op = peekAt(toks, l.pos).text;
  const r = parseNumExpr(toks, l.pos + 1);
  return { value: { tag: "numCmp", op: op, left: l.value, right: r.value }, pos: r.pos };
};

const parseNonNegInt = (toks: List<Token>, pos: Int): PRes<Int> => ({
  value: peekAt(toks, pos).text.parseInt().orElse(0),
  pos: pos + 1,
});

const parseSignedConst = (toks: List<Token>, pos: Int): PRes<number> => {
  const t = peekAt(toks, pos);
  return t.text === "+"
    ? parseSignedConstNum(toks, pos + 1, 1.0)
    : t.text === "-"
    ? parseSignedConstNum(toks, pos + 1, -1.0)
    : parseSignedConstNum(toks, pos, 1.0);
};

const parseSignedConstNum = (toks: List<Token>, pos: Int, sign: number): PRes<number> => {
  const tok = peekAt(toks, pos);
  const v = match(tok.kind, { number: (n) => n.value, _: () => 0.0 });
  return { value: sign * v, pos: pos + 1 };
};

const parseDataList = (toks: List<Token>, pos: Int, acc: List<number>): PRes<List<number>> => {
  const c = parseSignedConst(toks, pos);
  const acc1 = acc.append(c.value);
  return peekAt(toks, c.pos).text === ","
    ? parseDataList(toks, c.pos + 1, acc1)
    : { value: acc1, pos: c.pos };
};

const parseDefParams = (toks: List<Token>, pos: Int, acc: List<string>): PRes<List<string>> => {
  const name = peekAt(toks, pos).text.toLowerCase();
  const acc1 = acc.append(name);
  return peekAt(toks, pos + 1).text === ","
    ? parseDefParams(toks, pos + 2, acc1)
    : { value: acc1, pos: pos + 2 }; // consume ')'
};

const parseTargetList = (toks: List<Token>, pos: Int, acc: List<Int>): PRes<List<Int>> => {
  const tgt = parseNonNegInt(toks, pos);
  const acc1 = acc.append(tgt.value);
  return peekAt(toks, tgt.pos).text === ","
    ? parseTargetList(toks, tgt.pos + 1, acc1)
    : { value: acc1, pos: tgt.pos };
};

const parseVarRefList = (toks: List<Token>, pos: Int, acc: List<VarRef>): PRes<List<VarRef>> => {
  const v = parseVarRef(toks, pos);
  const acc1 = acc.append(v.value);
  return peekAt(toks, v.pos).text === ","
    ? parseVarRefList(toks, v.pos + 1, acc1)
    : { value: acc1, pos: v.pos };
};

const parseDimItems = (toks: List<Token>, pos: Int, acc: List<DimItem>): PRes<List<DimItem>> => {
  const name = peekAt(toks, pos).text.toLowerCase();
  const b0 = parseNonNegInt(toks, pos + 2); // skip '('
  const hasB1 = peekAt(toks, b0.pos).text === ",";
  const res = hasB1
    ? parseDimSecondBound(toks, b0.pos + 1, name, b0.value)
    : { item: { name: name, bounds: list(b0.value) }, pos: b0.pos + 1 }; // skip ')'
  const acc1 = acc.append(res.item);
  return peekAt(toks, res.pos).text === ","
    ? parseDimItems(toks, res.pos + 1, acc1)
    : { value: acc1, pos: res.pos };
};

const parseDimSecondBound = (toks: List<Token>, pos: Int, name: string, b0: Int): { item: DimItem; pos: Int } => {
  const b1 = parseNonNegInt(toks, pos);
  return { item: { name: name, bounds: list(b0, b1.value) }, pos: b1.pos + 1 }; // skip ')'
};

const parsePrintItems = (toks: List<Token>, pos: Int, acc: List<PrintItem>): PRes<List<PrintItem>> => {
  const t = peekAt(toks, pos);
  return match(t.kind, {
    newLine: () => ({ value: acc, pos: pos }),
    eof: () => ({ value: acc, pos: pos }),
    _: () => parsePrintOne(toks, pos, t, acc),
  });
};

const parsePrintOne = (toks: List<Token>, pos: Int, t: Token, acc: List<PrintItem>): PRes<List<PrintItem>> =>
  t.text === ","
    ? parsePrintItems(toks, pos + 1, acc.append({ tag: "comma" }))
    : t.text === ";"
    ? parsePrintItems(toks, pos + 1, acc)
    : t.text.toLowerCase() === "tab"
    ? parsePrintTab(toks, pos + 2, acc)
    : isStrExprAt(toks, pos)
    ? parsePrintStr(toks, pos, acc)
    : parsePrintNum(toks, pos, acc);

const parsePrintTab = (toks: List<Token>, pos: Int, acc: List<PrintItem>): PRes<List<PrintItem>> => {
  const e = parseNumExpr(toks, pos);
  const nextPos = peekAt(toks, e.pos).text === ")" ? e.pos + 1 : e.pos;
  return parsePrintItems(toks, nextPos, acc.append({ tag: "tab", value: e.value }));
};

const parsePrintStr = (toks: List<Token>, pos: Int, acc: List<PrintItem>): PRes<List<PrintItem>> => {
  const e = parseStrExpr(toks, pos);
  return parsePrintItems(toks, e.pos, acc.append({ tag: "str", value: e.value }));
};

const parsePrintNum = (toks: List<Token>, pos: Int, acc: List<PrintItem>): PRes<List<PrintItem>> => {
  const e = parseNumExpr(toks, pos);
  return parsePrintItems(toks, e.pos, acc.append({ tag: "num", value: e.value }));
};

const isBlockEndKind = (k: StmtKind): boolean => match(k, {
  next: () => true,
  end: () => true,
  _: () => false,
});

const consumeNewLine = (toks: List<Token>, pos: Int): Int =>
  match(peekAt(toks, pos).kind, { newLine: () => pos + 1, _: () => pos });

const parseStatement = (toks: List<Token>, pos: Int, prog: Program): { prog: Program; stmt: Stmt; pos: Int } => {
  const lineTok = peekAt(toks, pos);
  const lineNum = match(lineTok.kind, { userLineNumber: (u) => u.num, _: () => 0 });
  const cmdTok = peekAt(toks, pos + 1);
  const srcLine = cmdTok.sourceLine;
  const kw = cmdTok.text.toLowerCase();
  return match(cmdTok.kind, {
    remark: () => finishStmt(toks, pos + 2, prog, lineNum, srcLine, { tag: "noop" }),
    keyword: () => parseKeywordStmt(toks, pos + 2, prog, lineNum, srcLine, kw),
    _: () => finishStmt(toks, pos + 2, prog, lineNum, srcLine, { tag: "noop" }),
  });
};

const finishStmt = (
  toks: List<Token>,
  pos: Int,
  prog: Program,
  lineNum: Int,
  srcLine: Int,
  kind: StmtKind,
): { prog: Program; stmt: Stmt; pos: Int } => {
  const st: Stmt = { lineNumber: lineNum, sourceLine: srcLine, kind: kind };
  const prog1: Program = { statements: prog.statements.set(lineNum, st), data: prog.data, base: prog.base };
  return { prog: prog1, stmt: st, pos: consumeNewLine(toks, pos) };
};

const parseKeywordStmt = (
  toks: List<Token>,
  pos: Int,
  prog: Program,
  lineNum: Int,
  srcLine: Int,
  kw: string,
): { prog: Program; stmt: Stmt; pos: Int } =>
  kw === "def" ? parseDefStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "let" ? parseLetStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "goto" ? parseGotoStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "gosub" ? parseGosubStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "go" ? (peekAt(toks, pos).text.toLowerCase() === "to"
      ? parseGotoStmt(toks, pos + 1, prog, lineNum, srcLine)
      : parseGosubStmt(toks, pos + 1, prog, lineNum, srcLine))
  : kw === "if" ? parseIfStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "return" ? finishStmt(toks, pos, prog, lineNum, srcLine, { tag: "return" })
  : kw === "stop" ? finishStmt(toks, pos, prog, lineNum, srcLine, { tag: "stop" })
  : kw === "on" ? parseOnStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "for" ? parseForStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "next" ? finishStmt(toks, pos + 1, prog, lineNum, srcLine, {
      tag: "next", variable: peekAt(toks, pos).text.toLowerCase(), forLine: 0,
    })
  : kw === "print" ? parsePrintStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "read" ? parseReadStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "restore" ? finishStmt(toks, pos, prog, lineNum, srcLine, { tag: "restore" })
  : kw === "data" ? parseDataStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "dim" ? parseDimStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "option" ? parseOptionStmt(toks, pos, prog, lineNum, srcLine)
  : kw === "end" ? finishStmt(toks, pos, prog, lineNum, srcLine, { tag: "end" })
  : finishStmt(toks, pos, prog, lineNum, srcLine, { tag: "noop" });

const parseDefStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const name = peekAt(toks, pos).text.toLowerCase();
  const hasParams = peekAt(toks, pos + 1).text === "(";
  const paramsRes = hasParams
    ? parseDefParams(toks, pos + 2, list<string>())
    : { value: list<string>(), pos: pos + 1 };
  const pEq = peekAt(toks, paramsRes.pos).text === "=" ? paramsRes.pos + 1 : paramsRes.pos;
  const body = parseNumExpr(toks, pEq);
  return finishStmt(toks, body.pos, prog, lineNum, srcLine, {
    tag: "def", name: name, params: paramsRes.value, expr: body.value,
  });
};

const parseLetStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const isStr = peekAt(toks, pos + 1).text === "$";
  return isStr
    ? parseLetStrStmt(toks, pos, prog, lineNum, srcLine)
    : parseLetNumStmt(toks, pos, prog, lineNum, srcLine);
};

const parseLetStrStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const name = peekAt(toks, pos).text.toLowerCase();
  const expr = parseStrExpr(toks, pos + 3); // skip '$' and '='
  return finishStmt(toks, expr.pos, prog, lineNum, srcLine, { tag: "letStr", name: name, expr: expr.value });
};

const parseLetNumStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const v = parseVarRef(toks, pos);
  const expr = parseNumExpr(toks, v.pos + 1); // skip '='
  return finishStmt(toks, expr.pos, prog, lineNum, srcLine, { tag: "letNum", variable: v.value, expr: expr.value });
};

const parseGotoStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const t = parseNonNegInt(toks, pos);
  return finishStmt(toks, t.pos, prog, lineNum, srcLine, { tag: "goto", target: t.value });
};

const parseGosubStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const t = parseNonNegInt(toks, pos);
  return finishStmt(toks, t.pos, prog, lineNum, srcLine, { tag: "gosub", target: t.value });
};

const parseIfStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const cond = parseCond(toks, pos);
  const tgt = parseNonNegInt(toks, cond.pos + 1); // skip 'then'
  return finishStmt(toks, tgt.pos, prog, lineNum, srcLine, { tag: "if", cond: cond.value, target: tgt.value });
};

const parseOnStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const e = parseNumExpr(toks, pos);
  const pGoto = peekAt(toks, e.pos).text.toLowerCase() === "go" ? e.pos + 2 : e.pos + 1;
  const tgts = parseTargetList(toks, pGoto, list<Int>());
  return finishStmt(toks, tgts.pos, prog, lineNum, srcLine, { tag: "on", expr: e.value, targets: tgts.value });
};

const parseForStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const variable = peekAt(toks, pos).text.toLowerCase();
  const initE = parseNumExpr(toks, pos + 2); // skip '='
  const limitE = parseNumExpr(toks, initE.pos + 1); // skip 'to'
  const hasStep = peekAt(toks, limitE.pos).text.toLowerCase() === "step";
  const oneExpr: NumExpr = { tag: "const", value: 1.0 };
  const stepRes = hasStep
    ? parseNumExpr(toks, limitE.pos + 1)
    : { value: oneExpr, pos: limitE.pos };
  const bodyStart = consumeNewLine(toks, stepRes.pos);
  // Parse loop body until matching NEXT statement
  const body = parseStatements(toks, bodyStart, prog);
  const nextLine = body.stmt.lineNumber;
  const forStmt: Stmt = {
    lineNumber: lineNum,
    sourceLine: srcLine,
    kind: { tag: "for", variable: variable, initial: initE.value, limit: limitE.value, step: stepRes.value, nextLine: nextLine },
  };
  const patchedNext: Stmt = {
    lineNumber: nextLine,
    sourceLine: body.stmt.sourceLine,
    kind: { tag: "next", variable: variable, forLine: lineNum },
  };
  const stmts1 = body.prog.statements.set(lineNum, forStmt).set(nextLine, patchedNext);
  return {
    prog: { statements: stmts1, data: body.prog.data, base: body.prog.base },
    stmt: forStmt,
    pos: body.pos,
  };
};

const parsePrintStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const items = parsePrintItems(toks, pos, list<PrintItem>());
  return finishStmt(toks, items.pos, prog, lineNum, srcLine, { tag: "print", items: items.value });
};

const parseReadStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const items = parseVarRefList(toks, pos, list<VarRef>());
  return finishStmt(toks, items.pos, prog, lineNum, srcLine, { tag: "read", items: items.value });
};

const parseDataStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const items = parseDataList(toks, pos, prog.data);
  const prog1: Program = { statements: prog.statements, data: items.value, base: prog.base };
  return finishStmt(toks, items.pos, prog1, lineNum, srcLine, { tag: "noop" });
};

const parseDimStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const items = parseDimItems(toks, pos, list<DimItem>());
  return finishStmt(toks, items.pos, prog, lineNum, srcLine, { tag: "dim", items: items.value });
};

const parseOptionStmt = (toks: List<Token>, pos: Int, prog: Program, lineNum: Int, srcLine: Int): { prog: Program; stmt: Stmt; pos: Int } => {
  const b = parseNonNegInt(toks, pos + 1); // skip 'base'
  const prog1: Program = { statements: prog.statements, data: prog.data, base: b.value };
  return finishStmt(toks, b.pos, prog1, lineNum, srcLine, { tag: "noop" });
};

const parseStatements = (toks: List<Token>, pos: Int, prog: Program): { prog: Program; stmt: Stmt; pos: Int } => {
  const one = parseStatement(toks, pos, prog);
  const atEof = match(peekAt(toks, one.pos).kind, { eof: () => true, _: () => false });
  return isBlockEndKind(one.stmt.kind) || atEof
    ? one
    : parseStatements(toks, one.pos, one.prog);
};

const parseProgram = (source: string): Program => {
  const toks = lex(source);
  const empty: Program = { statements: dict<Int, Stmt>(), data: list<number>(), base: 0 };
  return parseStatements(toks, 0, empty).prog;
};

// ---- Runtime State & Interpreter ----

type Value =
  | { tag: "scalar"; value: number }
  | { tag: "array1"; data: List<number> }
  | { tag: "array2"; dim1: Int; dim2: Int; data: List<number> }
  | { tag: "func"; params: List<string>; expr: NumExpr };

type ForState = {
  variable: string;
  limit: number;
  step: number;
};

type State = {
  values: Dict<string, Value>;
  strings: Dict<string, string>;
  forStates: Dict<Int, ForState>;
  nextLine: Option<Int>;
  subStack: List<Int>;
  dataIndex: Int;
  rng: U32;
  outLen: Int;
  outLines: Int;
  outHash: Int;
};

const initialState = (): State => ({
  values: dict<string, Value>(),
  strings: dict<string, string>(),
  forStates: dict<Int, ForState>(),
  nextLine: some(0),
  subStack: list<Int>(),
  dataIndex: 0,
  rng: initialRngSeed,
  outLen: 0,
  outLines: 0,
  outHash: 0,
});

const signFloat = (x: number): number => x > 0.0 ? 1.0 : x < 0.0 ? -1.0 : 0.0;

const formatNum = (x: number): string => x === 0.0 ? "0" : text(x);

const hashBytesLoop = (b: Bytes, i: Int, n: Int, h: Int): Int =>
  i >= n ? h : hashBytesLoop(b, i + 1, n, h.mulWrapping(31).addWrapping(byteAt(b, i)).and(0x7fffffff));

const emitOutputLine = (st: State, line: string): State => {
  const b = utf8(line);
  const h1 = hashBytesLoop(b, 0, b.length(), st.outHash);
  const h2 = h1.mulWrapping(31).addWrapping(10).and(0x7fffffff); // include '\n'
  return {
    values: st.values,
    strings: st.strings,
    forStates: st.forStates,
    nextLine: st.nextLine,
    subStack: st.subStack,
    dataIndex: st.dataIndex,
    rng: st.rng,
    outLen: st.outLen + b.length() + 1,
    outLines: st.outLines + 1,
    outHash: h2,
  };
};

const setValues = (st: State, values: Dict<string, Value>): State => ({
  values: values, strings: st.strings, forStates: st.forStates, nextLine: st.nextLine,
  subStack: st.subStack, dataIndex: st.dataIndex, rng: st.rng,
  outLen: st.outLen, outLines: st.outLines, outHash: st.outHash,
});

const setNextLine = (st: State, next: Option<Int>): State => ({
  values: st.values, strings: st.strings, forStates: st.forStates, nextLine: next,
  subStack: st.subStack, dataIndex: st.dataIndex, rng: st.rng,
  outLen: st.outLen, outLines: st.outLines, outHash: st.outHash,
});

const evalExprList = (st: State, exprs: List<NumExpr>, i: Int, acc: List<number>): { state: State; values: List<number> } =>
  i >= exprs.len()
    ? { state: st, values: acc }
    : evalExprListStep(evalNumExpr(st, exprs.at(i)), exprs, i, acc);

const evalExprListStep = (
  res: { state: State; value: number },
  exprs: List<NumExpr>,
  i: Int,
  acc: List<number>,
): { state: State; values: List<number> } =>
  evalExprList(res.state, exprs, i + 1, acc.append(res.value));

const bindFuncParams = (
  vals: Dict<string, Value>,
  names: List<string>,
  args: List<number>,
  i: Int,
): Dict<string, Value> =>
  i >= names.len()
    ? vals
    : bindFuncParams(vals.set(names.at(i), { tag: "scalar", value: args.at(i) }), names, args, i + 1);

const evalApply = (st: State, name: string, args: List<number>): { state: State; value: number } =>
  name === "rnd" ? evalRnd(st)
  : name === "abs" ? { state: st, value: args.at(0).abs() }
  : name === "atn" ? { state: st, value: args.at(0).atan() }
  : name === "cos" ? { state: st, value: args.at(0).cos() }
  : name === "exp" ? { state: st, value: args.at(0).exp() }
  : name === "int" ? { state: st, value: args.at(0).floor() }
  : name === "log" ? { state: st, value: args.at(0).log() }
  : name === "sgn" ? { state: st, value: signFloat(args.at(0)) }
  : name === "sin" ? { state: st, value: args.at(0).sin() }
  : name === "sqr" ? { state: st, value: args.at(0).sqrt() }
  : name === "tan" ? { state: st, value: args.at(0).tan() }
  : evalUserValue(st, name, args);

const evalRnd = (st: State): { state: State; value: number } => {
  const r = nextRng(st.rng);
  return {
    state: {
      values: st.values, strings: st.strings, forStates: st.forStates, nextLine: st.nextLine,
      subStack: st.subStack, dataIndex: st.dataIndex, rng: r.seed,
      outLen: st.outLen, outLines: st.outLines, outHash: st.outHash,
    },
    value: r.value,
  };
};

const evalUserValue = (st: State, name: string, args: List<number>): { state: State; value: number } =>
  match(st.values.get(name), {
    none: () => ({ state: st, value: 0.0 }),
    some: (found) => match(found.value, {
      scalar: (s) => ({ state: st, value: s.value }),
      array1: (a) => {
        const idx = args.at(0).floor().toInt().orElse(0);
        return { state: st, value: a.data.get(idx).orElse(0.0) };
      },
      array2: (a) => {
        const i0 = args.at(0).floor().toInt().orElse(0);
        const i1 = args.at(1).floor().toInt().orElse(0);
        return { state: st, value: a.data.get(i0 * a.dim2 + i1).orElse(0.0) };
      },
      func: (f) => {
        const scopedVals = bindFuncParams(st.values, f.params, args, 0);
        const res = evalNumExpr(setValues(st, scopedVals), f.expr);
        return { state: setValues(res.state, st.values), value: res.value };
      },
    }),
  });

const evalNumExpr = (st: State, expr: NumExpr): { state: State; value: number } => match(expr, {
  const: (c) => ({ state: st, value: c.value }),
  apply: (a) => {
    const ev = evalExprList(st, a.params, 0, list<number>());
    return evalApply(ev.state, a.name, ev.values);
  },
  neg: (n) => {
    const r = evalNumExpr(st, n.term);
    return { state: r.state, value: -r.value };
  },
  pow: (b) => {
    const l = evalNumExpr(st, b.left);
    const r = evalNumExpr(l.state, b.right);
    return { state: r.state, value: l.value.pow(r.value) };
  },
  mul: (b) => {
    const l = evalNumExpr(st, b.left);
    const r = evalNumExpr(l.state, b.right);
    return { state: r.state, value: l.value * r.value };
  },
  div: (b) => {
    const l = evalNumExpr(st, b.left);
    const r = evalNumExpr(l.state, b.right);
    return { state: r.state, value: l.value / r.value };
  },
  add: (b) => {
    const l = evalNumExpr(st, b.left);
    const r = evalNumExpr(l.state, b.right);
    return { state: r.state, value: l.value + r.value };
  },
  sub: (b) => {
    const l = evalNumExpr(st, b.left);
    const r = evalNumExpr(l.state, b.right);
    return { state: r.state, value: l.value - r.value };
  },
});

const evalStrExpr = (st: State, expr: StrExpr): string => match(expr, {
  strConst: (c) => c.value,
  strVar: (v) => st.strings.get(v.name).orElse(""),
});

const evalCond = (st: State, cond: Cond): { state: State; holds: boolean } => match(cond, {
  numCmp: (c) => {
    const l = evalNumExpr(st, c.left);
    const r = evalNumExpr(l.state, c.right);
    const holds =
      c.op === "=" ? l.value === r.value
      : c.op === "<>" ? l.value !== r.value
      : c.op === "<" ? l.value < r.value
      : c.op === ">" ? l.value > r.value
      : c.op === "<=" ? l.value <= r.value
      : l.value >= r.value;
    return { state: r.state, holds: holds };
  },
  strCmp: (c) => {
    const l = evalStrExpr(st, c.left);
    const r = evalStrExpr(st, c.right);
    return { state: st, holds: c.op === "=" ? l === r : l !== r };
  },
});

const assignVar = (st: State, ref: VarRef, value: number): State => {
  const ev = evalExprList(st, ref.params, 0, list<number>());
  const nParams = ev.values.len();
  return nParams === 0
    ? setValues(ev.state, ev.state.values.set(ref.name, { tag: "scalar", value: value }))
    : nParams === 1
    ? assignArray1(ev.state, ref.name, ev.values.at(0).floor().toInt().orElse(0), value)
    : assignArray2(
        ev.state,
        ref.name,
        ev.values.at(0).floor().toInt().orElse(0),
        ev.values.at(1).floor().toInt().orElse(0),
        value,
      );
};

const assignArray1 = (st: State, name: string, idx: Int, value: number): State => {
  const arr = match(st.values.get(name), {
    some: (found) => match(found.value, {
      array1: (a) => a.data,
      _: () => filled(11, 0.0),
    }),
    none: () => filled(11, 0.0),
  });
  return setValues(st, st.values.set(name, { tag: "array1", data: arr.set(idx, value) }));
};

type Arr2 = { dim1: Int; dim2: Int; data: List<number> };

const assignArray2 = (st: State, name: string, i0: Int, i1: Int, value: number): State => {
  const defaultArr2: Arr2 = { dim1: 11, dim2: 11, data: filled(121, 0.0) };
  const cur: Arr2 = match(st.values.get(name), {
    some: (found): Arr2 => match(found.value, {
      array2: (a): Arr2 => ({ dim1: a.dim1, dim2: a.dim2, data: a.data }),
      _: (): Arr2 => defaultArr2,
    }),
    none: (): Arr2 => defaultArr2,
  });
  return setValues(st, st.values.set(name, {
    tag: "array2", dim1: cur.dim1, dim2: cur.dim2, data: cur.data.set(i0 * cur.dim2 + i1, value),
  }));
};

const padToMultiple = (s: string, mod: Int): string => {
  const n = s.length();
  const rem = match(mod.nonZero(), { none: () => 0, some: (nz) => n % nz.value });
  return rem === 0 ? s : padSpaces(s, mod - rem);
};

const padSpaces = (s: string, count: Int): string =>
  count <= 0 ? s : padSpaces(`${s} `, count - 1);

const evalPrintItems = (st: State, items: List<PrintItem>, i: Int, buf: string): { state: State; text: string } =>
  i >= items.len()
    ? { state: st, text: buf }
    : match(items.at(i), {
        comma: () => evalPrintItems(st, items, i + 1, padToMultiple(buf, 14)),
        tab: (t) => {
          const ev = evalNumExpr(st, t.value);
          const col = ev.value.round().toInt().orElse(1);
          const m = col < 1 ? 1 : col;
          return evalPrintItems(ev.state, items, i + 1, padToMultiple(buf, m));
        },
        str: (s) => evalPrintItems(st, items, i + 1, `${buf}${evalStrExpr(st, s.value)}`),
        num: (n) => {
          const ev = evalNumExpr(st, n.value);
          return evalPrintItems(ev.state, items, i + 1, `${buf}${formatNum(ev.value)}`);
        },
      });

const execReadLoop = (st: State, prog: Program, items: List<VarRef>, i: Int): State =>
  i >= items.len()
    ? st
    : execReadStep(st, prog, items, i);

const execReadStep = (st: State, prog: Program, items: List<VarRef>, i: Int): State => {
  const v = prog.data.get(st.dataIndex).orElse(0.0);
  const st1: State = {
    values: st.values, strings: st.strings, forStates: st.forStates, nextLine: st.nextLine,
    subStack: st.subStack, dataIndex: st.dataIndex + 1, rng: st.rng,
    outLen: st.outLen, outLines: st.outLines, outHash: st.outHash,
  };
  return execReadLoop(assignVar(st1, items.at(i), v), prog, items, i + 1);
};

const execDimLoop = (st: State, items: List<DimItem>, i: Int): State =>
  i >= items.len() ? st : execDimLoop(execDimOne(st, items.at(i)), items, i + 1);

const execDimOne = (st: State, item: DimItem): State => {
  const nBounds = item.bounds.len();
  return nBounds === 1
    ? setValues(st, st.values.set(item.name, {
        tag: "array1",
        data: filled((item.bounds.at(0) + 1).natural().orElse(1), 0.0),
      }))
    : execDimTwo(st, item.name, item.bounds.at(0) + 1, item.bounds.at(1) + 1);
};

const execDimTwo = (st: State, name: string, d1: Int, d2: Int): State =>
  setValues(st, st.values.set(name, {
    tag: "array2",
    dim1: d1,
    dim2: d2,
    data: filled((d1 * d2).natural().orElse(1), 0.0),
  }));

const execStmt = (st: State, prog: Program, stmt: Stmt): State => match(stmt.kind, {
  def: (d) => setValues(st, st.values.set(d.name, { tag: "func", params: d.params, expr: d.expr })),
  letNum: (l) => {
    const ev = evalNumExpr(st, l.expr);
    return assignVar(ev.state, l.variable, ev.value);
  },
  letStr: (l) => ({
    values: st.values,
    strings: st.strings.set(l.name, evalStrExpr(st, l.expr)),
    forStates: st.forStates,
    nextLine: st.nextLine,
    subStack: st.subStack,
    dataIndex: st.dataIndex,
    rng: st.rng,
    outLen: st.outLen,
    outLines: st.outLines,
    outHash: st.outHash,
  }),
  goto: (g) => setNextLine(st, some(g.target)),
  gosub: (g) => {
    const retLine = match(st.nextLine, { none: () => stmt.lineNumber + 1, some: (n) => n.value });
    return {
      values: st.values, strings: st.strings, forStates: st.forStates,
      nextLine: some(g.target),
      subStack: st.subStack.append(retLine),
      dataIndex: st.dataIndex, rng: st.rng,
      outLen: st.outLen, outLines: st.outLines, outHash: st.outHash,
    };
  },
  if: (s) => {
    const ev = evalCond(st, s.cond);
    return ev.holds ? setNextLine(ev.state, some(s.target)) : ev.state;
  },
  return: () => {
    const n = st.subStack.len();
    return n <= 0
      ? setNextLine(st, none())
      : {
          values: st.values, strings: st.strings, forStates: st.forStates,
          nextLine: some(st.subStack.at(n - 1)),
          subStack: st.subStack.dropLast(),
          dataIndex: st.dataIndex, rng: st.rng,
          outLen: st.outLen, outLines: st.outLines, outHash: st.outHash,
        };
  },
  stop: () => setNextLine(st, none()),
  on: (o) => {
    const ev = evalNumExpr(st, o.expr);
    const idx = ev.value.floor().toInt().orElse(1) - 1;
    return setNextLine(ev.state, o.targets.get(idx));
  },
  for: (f) => {
    const eInit = evalNumExpr(st, f.initial);
    const eLim = evalNumExpr(eInit.state, f.limit);
    const eStep = evalNumExpr(eLim.state, f.step);
    const vals1 = eStep.state.values.set(f.variable, { tag: "scalar", value: eInit.value });
    const fs1 = eStep.state.forStates.set(stmt.lineNumber, { variable: f.variable, limit: eLim.value, step: eStep.value });
    const stopNow = (eInit.value - eLim.value) * signFloat(eStep.value) > 0.0;
    return {
      values: vals1, strings: eStep.state.strings, forStates: fs1,
      nextLine: stopNow ? some(f.nextLine + 1) : eStep.state.nextLine,
      subStack: eStep.state.subStack, dataIndex: eStep.state.dataIndex, rng: eStep.state.rng,
      outLen: eStep.state.outLen, outLines: eStep.state.outLines, outHash: eStep.state.outHash,
    };
  },
  next: (nx) => match(st.forStates.get(nx.forLine), {
    none: () => st,
    some: (fs) => {
      const cur = match(st.values.get(fs.value.variable), {
        some: (v) => match(v.value, { scalar: (sc) => sc.value, _: () => 0.0 }),
        none: () => 0.0,
      });
      const updated = cur + fs.value.step;
      const st1 = setValues(st, st.values.set(fs.value.variable, { tag: "scalar", value: updated }));
      const shouldStop = (updated - fs.value.limit) * signFloat(fs.value.step) > 0.0;
      return shouldStop ? st1 : setNextLine(st1, some(nx.forLine + 1));
    },
  }),
  print: (p) => {
    const ev = evalPrintItems(st, p.items, 0, "");
    return emitOutputLine(ev.state, ev.text);
  },
  read: (r) => execReadLoop(st, prog, r.items, 0),
  restore: () => ({
    values: st.values, strings: st.strings, forStates: st.forStates, nextLine: st.nextLine,
    subStack: st.subStack, dataIndex: 0, rng: st.rng,
    outLen: st.outLen, outLines: st.outLines, outHash: st.outHash,
  }),
  dim: (d) => execDimLoop(st, d.items, 0),
  end: () => setNextLine(st, none()),
  noop: () => st,
});

const runProgramLoop = (st: State, prog: Program): State =>
  match(st.nextLine, {
    none: () => st,
    some: (ln) => match(prog.statements.ceilingKey(ln.value), {
      none: () => st,
      some: (key) => match(prog.statements.get(key.value), {
        none: () => st,
        some: (stmt) => runProgramLoop(execStmt(setNextLine(st, some(key.value + 1)), prog, stmt.value), prog),
      }),
    }),
  });

const runBasicProgram = (source: string): { outLen: Int; outLines: Int; outHash: Int } => {
  const prog = parseProgram(source);
  const done = runProgramLoop(initialState(), prog);
  return { outLen: done.outLen, outLines: done.outLines, outHash: done.outHash };
};

// ---- Official ARES-6/Basic Benchmark Programs + Structured Subroutine/Matrix Program ----

const progHello: string = "10 print \"hello, world!\"\n20 end";
const progCount: string = "10 let x = 0\n20 let x = x + 1\n30 print x\n40 if x < 10 then 20\n50 end";
const progRnd1: string = "10 print int(rnd * 100)\n20 end\n";
const progRndLoop: string = "10 let value = int(rnd * 2000)\n20 print value\n30 if value <> 100 then 10\n40 end";
const progPrimeSieve: string = join(list(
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
), "\n");

const progSubroutinesAndMatrix: string = join(list(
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
), "\n");

const programs: List<string> = list(
  progHello,
  progCount,
  progRnd1,
  progRndLoop,
  progPrimeSieve,
  progSubroutinesAndMatrix,
);

type Summary = { len: Int; lines: Int; hash: Int };

const runProgramsOnce = (idx: Int, acc: Summary): Summary =>
  idx >= programs.len()
    ? acc
    : runProgramsStep(idx, acc, runBasicProgram(programs.at(idx)));

const runProgramsStep = (idx: Int, acc: Summary, r: { outLen: Int; outLines: Int; outHash: Int }): Summary =>
  runProgramsOnce(idx + 1, {
    len: acc.len + r.outLen,
    lines: acc.lines + r.outLines,
    hash: acc.hash.mulWrapping(131).addWrapping(r.outHash).and(0x7fffffff),
  });

const runRounds = (n: Int, acc: Summary): string =>
  n <= 0
    ? `${acc.len.show()} ${acc.lines.show()} ${acc.hash.show()}`
    : runRounds(n - 1, runProgramsOnce(0, acc));

export const main: Main = runRounds(20, { len: 0, lines: 0, hash: 0 });
