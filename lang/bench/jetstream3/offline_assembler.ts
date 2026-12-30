// OfflineAssembler: LLInt .asm tokenizer, recursive-descent parser, AST builder,
// canonical AST dumper, and target lowering pass (RexBench / JetStream 3.0).
// Faithfully ports RexBench/OfflineAssembler ({registers,instructions,ast,parser}.js)
// over realistic LLInt assembly extracted from InitBytecodes.asm & LowLevelInterpreter.asm.

// ---- Register & Instruction Tables (from registers.js & instructions.js) ----

const makeSet = (items: List<string>): Dict<string, boolean> =>
  items.fold(dict<string, boolean>(), (m, s) => m.set(s, true));

const gprSet: Dict<string, boolean> = makeSet(list(
  "t0", "t1", "t2", "t3", "t4", "t5", "cfr", "a0", "a1", "a2", "a3",
  "r0", "r1", "sp", "lr", "pc",
  "csr0", "csr1", "csr2", "csr3", "csr4", "csr5", "csr6", "csr7", "csr8", "csr9",
));

const fprSet: Dict<string, boolean> = makeSet(list(
  "ft0", "ft1", "ft2", "ft3", "ft4", "ft5", "fa0", "fa1", "fa2", "fa3",
  "csfr0", "csfr1", "csfr2", "csfr3", "csfr4", "csfr5", "csfr6", "csfr7", "fr",
));

const instructionSet: Dict<string, boolean> = makeSet(list(
  "emit", "addi", "andi", "lshifti", "lshiftp", "lshiftq", "muli", "negi", "negp", "negq",
  "noti", "ori", "rshifti", "urshifti", "rshiftp", "urshiftp", "rshiftq", "urshiftq",
  "subi", "xori", "loadi", "loadis", "loadb", "loadbs", "loadh", "loadhs", "storei", "storeb",
  "loadd", "moved", "stored", "addd", "divd", "subd", "muld", "sqrtd", "ci2d", "fii2d", "fd2ii",
  "fq2d", "fd2q", "bdeq", "bdneq", "bdgt", "bdgteq", "bdlt", "bdlteq", "bdequn", "bdnequn",
  "bdgtun", "bdgtequn", "bdltun", "bdltequn", "btd2i", "td2i", "bcd2i", "movdz", "pop", "push",
  "move", "sxi2q", "zxi2q", "nop", "bieq", "bineq", "bia", "biaeq", "bib", "bibeq", "bigt",
  "bigteq", "bilt", "bilteq", "bbeq", "bbneq", "bba", "bbaeq", "bbb", "bbbeq", "bbgt", "bbgteq",
  "bblt", "bblteq", "btis", "btiz", "btinz", "btbs", "btbz", "btbnz", "jmp", "baddio", "baddis",
  "baddiz", "baddinz", "bsubio", "bsubis", "bsubiz", "bsubinz", "bmulio", "bmulis", "bmuliz",
  "bmulinz", "borio", "boris", "boriz", "borinz", "break", "call", "ret", "cbeq", "cbneq",
  "cba", "cbaeq", "cbb", "cbbeq", "cbgt", "cbgteq", "cblt", "cblteq", "cieq", "cineq", "cia",
  "ciaeq", "cib", "cibeq", "cigt", "cigteq", "cilt", "cilteq", "tis", "tiz", "tinz", "tbs",
  "tbz", "tbnz", "tps", "tpz", "tpnz", "peek", "poke", "bpeq", "bpneq", "bpa", "bpaeq", "bpb",
  "bpbeq", "bpgt", "bpgteq", "bplt", "bplteq", "addp", "mulp", "andp", "orp", "subp", "xorp",
  "loadp", "cpeq", "cpneq", "cpa", "cpaeq", "cpb", "cpbeq", "cpgt", "cpgteq", "cplt", "cplteq",
  "storep", "btps", "btpz", "btpnz", "baddpo", "baddps", "baddpz", "baddpnz", "tqs", "tqz",
  "tqnz", "bqeq", "bqneq", "bqa", "bqaeq", "bqb", "bqbeq", "bqgt", "bqgteq", "bqlt", "bqlteq",
  "addq", "mulq", "andq", "orq", "subq", "xorq", "loadq", "cqeq", "cqneq", "cqa", "cqaeq",
  "cqb", "cqbeq", "cqgt", "cqgteq", "cqlt", "cqlteq", "storeq", "btqs", "btqz", "btqnz",
  "baddqo", "baddqs", "baddqz", "baddqnz", "bo", "bs", "bz", "bnz", "leai", "leap", "memfence",
  "cdqi", "idivi", "clrbp", "mvlbl", "pcrtoaddr", "nopFixCortexA53Err835769",
  "smulli", "addis", "subis", "oris", "addps",
  "la", "movz", "movn", "setcallreg", "slt", "sltu", "pichdr",
  "cloopCrash", "cloopCallJSFunction", "cloopCallNative", "cloopCallSlowPath",
  "cloopCallSlowPathVoid", "cloopDo",
));

const keywordSet: Dict<string, boolean> = makeSet(list(
  "true", "false", "if", "then", "else", "elsif", "end", "and", "or", "not",
  "global", "macro", "const", "constexpr", "sizeof", "error", "include",
));

const isGpr = (s: string): boolean => gprSet.get(s).orElse(false);
const isFpr = (s: string): boolean => fprSet.get(s).orElse(false);
const isRegisterName = (s: string): boolean => isGpr(s) || isFpr(s);
const isInstructionName = (s: string): boolean => instructionSet.get(s).orElse(false);
const isKeywordName = (s: string): boolean =>
  keywordSet.get(s).orElse(false) || isRegisterName(s) || isInstructionName(s);
const isBranchOp = (op: string): boolean => op.startsWith("b");
const hasFallThroughOp = (op: string): boolean => op !== "ret" && op !== "jmp";

// ---- Tokenizer (from parser.js lex) ----

type TokKind =
  | { tag: "word" }
  | { tag: "label" }
  | { tag: "localLabel" }
  | { tag: "int"; value: Int }
  | { tag: "str" }
  | { tag: "punct" }
  | { tag: "nl" }
  | { tag: "ann"; isGlobal: boolean }
  | { tag: "eof" };

type Token = {
  kind: TokKind;
  text: string;
  line: Int;
};

const byteAt = (b: Bytes, i: Int): Int => b.at(i).orElse(-1);
const isDigit = (c: Int): boolean => c >= 48 && c <= 57;
const isOctDigit = (c: Int): boolean => c >= 48 && c <= 55;
const isHexDigit = (c: Int): boolean =>
  (c >= 48 && c <= 57) || (c >= 65 && c <= 70) || (c >= 97 && c <= 102);
const hexVal = (c: Int): Int =>
  c >= 48 && c <= 57 ? c - 48 : c >= 65 && c <= 70 ? c - 55 : c - 87;
const isAlpha = (c: Int): boolean => (c >= 65 && c <= 90) || (c >= 97 && c <= 122);
const isWordCont = (c: Int): boolean => isAlpha(c) || isDigit(c) || c === 95 || c === 46;
const isLabelCont = (c: Int): boolean => isAlpha(c) || isDigit(c) || c === 95;
const sliceStr = (b: Bytes, from: Int, to: Int): string => b.slice(from, to).text().orElse("");

const scanToEol = (b: Bytes, i: Int, n: Int): Int =>
  i < n && byteAt(b, i) !== 10 ? scanToEol(b, i + 1, n) : i;

const scanSpaces = (b: Bytes, i: Int, n: Int): Int => {
  const c = byteAt(b, i);
  return i < n && (c === 32 || c === 9 || c === 13) ? scanSpaces(b, i + 1, n) : i;
};

const scanWord = (b: Bytes, i: Int, n: Int): Int =>
  i < n && isWordCont(byteAt(b, i)) ? scanWord(b, i + 1, n) : i;

const scanLabel = (b: Bytes, i: Int, n: Int): Int =>
  i < n && isLabelCont(byteAt(b, i)) ? scanLabel(b, i + 1, n) : i;

const scanHex = (b: Bytes, i: Int, n: Int, acc: Int): { end: Int; value: Int } =>
  i < n && isHexDigit(byteAt(b, i))
    ? scanHex(b, i + 1, n, acc.mulWrapping(16).addWrapping(hexVal(byteAt(b, i))))
    : { end: i, value: acc };

const scanOct = (b: Bytes, i: Int, n: Int, acc: Int): { end: Int; value: Int } =>
  i < n && isOctDigit(byteAt(b, i))
    ? scanOct(b, i + 1, n, acc.mulWrapping(8).addWrapping(byteAt(b, i) - 48))
    : { end: i, value: acc };

const scanDec = (b: Bytes, i: Int, n: Int, acc: Int): { end: Int; value: Int } =>
  i < n && isDigit(byteAt(b, i))
    ? scanDec(b, i + 1, n, acc.mulWrapping(10).addWrapping(byteAt(b, i) - 48))
    : { end: i, value: acc };

const scanStringEnd = (b: Bytes, i: Int, n: Int): Int =>
  i >= n || byteAt(b, i) === 10 ? i
  : byteAt(b, i) === 34 ? i + 1
  : scanStringEnd(b, i + 1, n);

const lexLoop = (
  b: Bytes,
  pos: Int,
  n: Int,
  line: Int,
  wsFound: boolean,
  pendingAnn: Option<{ isGlobal: boolean; text: string }>,
  out: List<Token>,
): List<Token> =>
  pos >= n
    ? out.append({ kind: { tag: "eof" }, text: "", line: line })
    : lexOne(b, pos, n, line, wsFound, pendingAnn, out);

const lexOne = (
  b: Bytes,
  pos: Int,
  n: Int,
  line: Int,
  wsFound: boolean,
  pendingAnn: Option<{ isGlobal: boolean; text: string }>,
  out: List<Token>,
): List<Token> => {
  const c = byteAt(b, pos);
  const c1 = pos + 1 < n ? byteAt(b, pos + 1) : -1;
  return c === 35 // '#' comment
    ? lexLoop(b, scanToEol(b, pos + 1, n), n, line, false, pendingAnn, out)
    : c === 47 && c1 === 47 // '//' annotation
    ? lexAnnotation(b, pos, scanToEol(b, pos + 2, n), n, line, wsFound, out)
    : c === 10 // '\n'
    ? lexNewline(b, pos, n, line, pendingAnn, out)
    : c === 32 || c === 9 || c === 13 // whitespace
    ? lexLoop(b, scanSpaces(b, pos + 1, n), n, line, true, pendingAnn, out)
    : isAlpha(c)
    ? lexWord(b, pos, scanWord(b, pos + 1, n), n, line, pendingAnn, out)
    : c === 46 // '.' local label
    ? lexLocLabel(b, pos, scanLabel(b, pos + 1, n), n, line, pendingAnn, out)
    : c === 95 // '_' label
    ? lexGlobLabel(b, pos, scanLabel(b, pos + 1, n), n, line, pendingAnn, out)
    : c === 48 && c1 === 120 && pos + 2 < n && isHexDigit(byteAt(b, pos + 2)) // 0x...
    ? lexIntRes(b, scanHex(b, pos + 2, n, 0), n, line, pendingAnn, out)
    : c === 48 && isOctDigit(c1) // 0... octal
    ? lexIntRes(b, scanOct(b, pos + 1, n, 0), n, line, pendingAnn, out)
    : isDigit(c)
    ? lexIntRes(b, scanDec(b, pos, n, 0), n, line, pendingAnn, out)
    : c === 58 && c1 === 58 // '::'
    ? lexLoop(b, pos + 2, n, line, false, pendingAnn, out.append({ kind: { tag: "punct" }, text: "::", line: line }))
    : c === 34 // '"' string literal
    ? lexStr(b, pos, scanStringEnd(b, pos + 1, n), n, line, pendingAnn, out)
    : lexLoop(b, pos + 1, n, line, false, pendingAnn, out.append({
        kind: { tag: "punct" }, text: sliceStr(b, pos, pos + 1), line: line,
      }));
};

const lexAnnotation = (
  b: Bytes,
  pos: Int,
  end: Int,
  n: Int,
  line: Int,
  wsFound: boolean,
  out: List<Token>,
): List<Token> =>
  lexLoop(b, end, n, line, false, some({ isGlobal: !wsFound, text: sliceStr(b, pos, end) }), out);

const lexNewline = (
  b: Bytes,
  pos: Int,
  n: Int,
  line: Int,
  pendingAnn: Option<{ isGlobal: boolean; text: string }>,
  out: List<Token>,
): List<Token> => {
  const out1 = match(pendingAnn, {
    none: () => out,
    some: (a) => out.append({ kind: { tag: "ann", isGlobal: a.value.isGlobal }, text: a.value.text, line: line }),
  });
  return lexLoop(b, pos + 1, n, line + 1, false, none(), out1.append({ kind: { tag: "nl" }, text: "\n", line: line }));
};

const lexWord = (
  b: Bytes,
  start: Int,
  end: Int,
  n: Int,
  line: Int,
  pendingAnn: Option<{ isGlobal: boolean; text: string }>,
  out: List<Token>,
): List<Token> =>
  lexLoop(b, end, n, line, false, pendingAnn, out.append({ kind: { tag: "word" }, text: sliceStr(b, start, end), line: line }));

const lexLocLabel = (
  b: Bytes,
  start: Int,
  end: Int,
  n: Int,
  line: Int,
  pendingAnn: Option<{ isGlobal: boolean; text: string }>,
  out: List<Token>,
): List<Token> =>
  lexLoop(b, end, n, line, false, pendingAnn, out.append({ kind: { tag: "localLabel" }, text: sliceStr(b, start, end), line: line }));

const lexGlobLabel = (
  b: Bytes,
  start: Int,
  end: Int,
  n: Int,
  line: Int,
  pendingAnn: Option<{ isGlobal: boolean; text: string }>,
  out: List<Token>,
): List<Token> =>
  lexLoop(b, end, n, line, false, pendingAnn, out.append({ kind: { tag: "label" }, text: sliceStr(b, start, end), line: line }));

const lexIntRes = (
  b: Bytes,
  res: { end: Int; value: Int },
  n: Int,
  line: Int,
  pendingAnn: Option<{ isGlobal: boolean; text: string }>,
  out: List<Token>,
): List<Token> =>
  lexLoop(b, res.end, n, line, false, pendingAnn, out.append({
    kind: { tag: "int", value: res.value }, text: res.value.show(), line: line,
  }));

const lexStr = (
  b: Bytes,
  start: Int,
  end: Int,
  n: Int,
  line: Int,
  pendingAnn: Option<{ isGlobal: boolean; text: string }>,
  out: List<Token>,
): List<Token> =>
  lexLoop(b, end, n, line, false, pendingAnn, out.append({
    kind: { tag: "str" }, text: sliceStr(b, start, end), line: line,
  }));

const lexAsm = (source: string): List<Token> => {
  const b = utf8(source);
  return lexLoop(b, 0, b.length(), 1, false, none(), list<Token>());
};

// ---- AST Types (from ast.js) ----

type Pred =
  | { tag: "pTrue" }
  | { tag: "pFalse" }
  | { tag: "pSetting"; name: string }
  | { tag: "pAnd"; left: Pred; right: Pred }
  | { tag: "pOr"; left: Pred; right: Pred }
  | { tag: "pNot"; child: Pred };

type Op =
  | { tag: "imm"; value: Int }
  | { tag: "strLit"; value: string }
  | { tag: "reg"; name: string }
  | { tag: "fpReg"; name: string }
  | { tag: "varRef"; name: string }
  | { tag: "structOffset"; structName: string; fieldName: string }
  | { tag: "sizeOf"; structName: string }
  | { tag: "constExpr"; value: string }
  | { tag: "labelRef"; name: string }
  | { tag: "localLabelRef"; name: string }
  | { tag: "addImm"; left: Op; right: Op }
  | { tag: "subImm"; left: Op; right: Op }
  | { tag: "mulImm"; left: Op; right: Op }
  | { tag: "andImm"; left: Op; right: Op }
  | { tag: "orImm"; left: Op; right: Op }
  | { tag: "xorImm"; left: Op; right: Op }
  | { tag: "negImm"; child: Op }
  | { tag: "bitnotImm"; child: Op }
  | { tag: "addr"; base: Op; offset: Op }
  | { tag: "baseIndex"; base: Op; index: Op; scale: Int; offset: Op }
  | { tag: "absAddr"; address: Op }
  | { tag: "macroLambda"; params: List<string>; body: List<Node> };

type Node =
  | { tag: "constDecl"; name: string; value: Op }
  | { tag: "errorNode" }
  | { tag: "skip" }
  | { tag: "ifThenElse"; pred: Pred; thenBody: List<Node>; elseBody: List<Node> }
  | { tag: "macroDef"; name: string; params: List<string>; body: List<Node> }
  | { tag: "macroCall"; name: string; operands: List<Op>; annotation: Option<string> }
  | { tag: "instr"; opcode: string; operands: List<Op>; annotation: Option<string> }
  | { tag: "labelDef"; name: string }
  | { tag: "localLabelDef"; name: string }
  | { tag: "globalDecl"; name: string }
  | { tag: "seq"; items: List<Node> };

// ---- Token classification helpers ----

const eofToken: Token = { kind: { tag: "eof" }, text: "", line: 0 };
const tokAt = (toks: List<Token>, i: Int): Token => toks.get(i).orElse(eofToken);

const isIdentTok = (t: Token): boolean => match(t.kind, {
  word: () => !isKeywordName(t.text),
  _: () => false,
});

const isRegTok = (t: Token): boolean => match(t.kind, {
  word: () => isRegisterName(t.text),
  _: () => false,
});

const isVarTok = (t: Token): boolean => isIdentTok(t) || isRegTok(t);

const isInstrTok = (t: Token): boolean => match(t.kind, {
  word: () => isInstructionName(t.text),
  _: () => false,
});

const isIntTok = (t: Token): boolean => match(t.kind, { int: () => true, _: () => false });
const isStrTok = (t: Token): boolean => match(t.kind, { str: () => true, _: () => false });
const isLabelTok = (t: Token): boolean => match(t.kind, { label: () => true, _: () => false });
const isLocalLabelTok = (t: Token): boolean => match(t.kind, { localLabel: () => true, _: () => false });
const isAnnTok = (t: Token): boolean => match(t.kind, { ann: () => true, _: () => false });
const isNlTok = (t: Token): boolean => match(t.kind, { nl: () => true, _: () => false });
const isEofTok = (t: Token): boolean => match(t.kind, { eof: () => true, _: () => false });

const skipNl = (toks: List<Token>, pos: Int): Int =>
  isNlTok(tokAt(toks, pos)) ? skipNl(toks, pos + 1) : pos;

// ---- Recursive-Descent Parser (from parser.js Parser) ----

type PRes<T> = { value: T; pos: Int };

const parsePredAtom = (toks: List<Token>, pos: Int): PRes<Pred> => {
  const t = tokAt(toks, pos);
  return t.text === "not"
    ? parsePredNot(toks, pos + 1)
    : t.text === "("
    ? parsePredParen(toks, skipNl(toks, pos + 1))
    : t.text === "true"
    ? { value: { tag: "pTrue" }, pos: pos + 1 }
    : t.text === "false"
    ? { value: { tag: "pFalse" }, pos: pos + 1 }
    : { value: { tag: "pSetting", name: t.text }, pos: pos + 1 };
};

const parsePredNot = (toks: List<Token>, pos: Int): PRes<Pred> => {
  const c = parsePredAtom(toks, pos);
  return { value: { tag: "pNot", child: c.value }, pos: c.pos };
};

const parsePredParen = (toks: List<Token>, pos: Int): PRes<Pred> => {
  const inner = parsePred(toks, pos);
  return { value: inner.value, pos: inner.pos + 1 }; // consume ')'
};

const parsePredAndTail = (toks: List<Token>, pos: Int, left: Pred): PRes<Pred> =>
  tokAt(toks, pos).text === "and"
    ? parsePredAndStep(toks, skipNl(toks, pos + 1), left)
    : { value: left, pos: pos };

const parsePredAndStep = (toks: List<Token>, pos: Int, left: Pred): PRes<Pred> => {
  const r = parsePredAtom(toks, pos);
  return parsePredAndTail(toks, r.pos, { tag: "pAnd", left: left, right: r.value });
};

const parsePredAnd = (toks: List<Token>, pos: Int): PRes<Pred> => {
  const first = parsePredAtom(toks, pos);
  return parsePredAndTail(toks, first.pos, first.value);
};

const parsePredOrTail = (toks: List<Token>, pos: Int, left: Pred): PRes<Pred> =>
  tokAt(toks, pos).text === "or"
    ? parsePredOrStep(toks, skipNl(toks, pos + 1), left)
    : { value: left, pos: pos };

const parsePredOrStep = (toks: List<Token>, pos: Int, left: Pred): PRes<Pred> => {
  const r = parsePredAnd(toks, pos);
  return parsePredOrTail(toks, r.pos, { tag: "pOr", left: left, right: r.value });
};

const parsePred = (toks: List<Token>, pos: Int): PRes<Pred> => {
  const first = parsePredAnd(toks, pos);
  return parsePredOrTail(toks, first.pos, first.value);
};

const parseVariable = (toks: List<Token>, pos: Int): PRes<Op> => {
  const t = tokAt(toks, pos);
  const op: Op = isFpr(t.text)
    ? { tag: "fpReg", name: t.text }
    : isGpr(t.text)
    ? { tag: "reg", name: t.text }
    : { tag: "varRef", name: t.text };
  return { value: op, pos: pos + 1 };
};

const parseColonColonTail = (toks: List<Token>, pos: Int, acc: List<string>): PRes<List<string>> =>
  tokAt(toks, pos).text === "::"
    ? parseColonColonTail(toks, pos + 2, acc.append(tokAt(toks, pos + 1).text))
    : { value: acc, pos: pos };

const parseColonColon = (toks: List<Token>, pos: Int): PRes<List<string>> => {
  const p0 = skipNl(toks, pos);
  return parseColonColonTail(toks, p0 + 1, list(tokAt(toks, p0).text));
};

const parseTextInParensLoop = (toks: List<Token>, pos: Int, depth: Int, parts: List<string>): PRes<string> => {
  const t = tokAt(toks, pos);
  return isEofTok(t) || (t.text === ")" && depth === 0)
    ? { value: join(parts, ""), pos: pos + 1 }
    : parseTextInParensLoop(
        toks,
        pos + 1,
        t.text === "(" ? depth + 1 : t.text === ")" ? depth - 1 : depth,
        parts.append(t.text),
      );
};

const parseAddress = (toks: List<Token>, pos: Int, offset: Op): PRes<Op> => {
  const p1 = pos + 1; // skip '['
  return tokAt(toks, p1).text === "]"
    ? { value: { tag: "absAddr", address: offset }, pos: p1 + 1 }
    : parseAddressBase(toks, p1, offset);
};

const parseAddressBase = (toks: List<Token>, pos: Int, offset: Op): PRes<Op> => {
  const a = parseVariable(toks, pos);
  return tokAt(toks, a.pos).text === "]"
    ? { value: { tag: "addr", base: a.value, offset: offset }, pos: a.pos + 1 }
    : parseAddressIndex(toks, a.pos + 1, a.value, offset); // skip ','
};

const parseAddressIndex = (toks: List<Token>, pos: Int, base: Op, offset: Op): PRes<Op> => {
  const b = parseVariable(toks, pos);
  return tokAt(toks, b.pos).text === "]"
    ? { value: { tag: "baseIndex", base: base, index: b.value, scale: 1, offset: offset }, pos: b.pos + 1 }
    : parseAddressScale(toks, b.pos + 1, base, b.value, offset); // skip ','
};

const parseAddressScale = (toks: List<Token>, pos: Int, base: Op, index: Op, offset: Op): PRes<Op> => {
  const scTok = tokAt(toks, pos);
  const sc = match(scTok.kind, { int: (n) => n.value, _: () => 1 });
  return {
    value: { tag: "baseIndex", base: base, index: index, scale: sc, offset: offset },
    pos: pos + 2, // skip scale and ']'
  };
};

const parseExprAtom = (toks: List<Token>, pos: Int): PRes<Op> => {
  const p0 = skipNl(toks, pos);
  const t = tokAt(toks, p0);
  return t.text === "-"
    ? parseNegAtom(toks, p0 + 1)
    : t.text === "~"
    ? parseBitnotAtom(toks, p0 + 1)
    : t.text === "("
    ? parseParenAtom(toks, p0 + 1)
    : isIntTok(t)
    ? { value: { tag: "imm", value: match(t.kind, { int: (n) => n.value, _: () => 0 }) }, pos: p0 + 1 }
    : isStrTok(t)
    ? { value: { tag: "strLit", value: t.text.slice(1, t.text.length() - 1) }, pos: p0 + 1 }
    : isIdentTok(t)
    ? parseIdentOrStruct(toks, p0)
    : isRegTok(t)
    ? parseVariable(toks, p0)
    : t.text === "sizeof"
    ? parseSizeofAtom(toks, p0 + 1)
    : t.text === "constexpr"
    ? parseConstexprAtom(toks, skipNl(toks, p0 + 1))
    : isLabelTok(t)
    ? { value: { tag: "labelRef", name: t.text }, pos: p0 + 1 }
    : isLocalLabelTok(t)
    ? { value: { tag: "localLabelRef", name: t.text }, pos: p0 + 1 }
    : { value: { tag: "imm", value: 0 }, pos: p0 + 1 };
};

const parseNegAtom = (toks: List<Token>, pos: Int): PRes<Op> => {
  const c = parseExprAtom(toks, pos);
  return { value: { tag: "negImm", child: c.value }, pos: c.pos };
};

const parseBitnotAtom = (toks: List<Token>, pos: Int): PRes<Op> => {
  const c = parseExprAtom(toks, pos);
  return { value: { tag: "bitnotImm", child: c.value }, pos: c.pos };
};

const parseParenAtom = (toks: List<Token>, pos: Int): PRes<Op> => {
  const e = parseExpr(toks, pos);
  return { value: e.value, pos: e.pos + 1 }; // consume ')'
};

const parseIdentOrStruct = (toks: List<Token>, pos: Int): PRes<Op> => {
  const cc = parseColonColon(toks, pos);
  const n = cc.value.len();
  return n > 1
    ? {
        value: {
          tag: "structOffset",
          structName: join(cc.value.take(n - 1), "::"),
          fieldName: cc.value.at(n - 1),
        },
        pos: cc.pos,
      }
    : { value: { tag: "varRef", name: cc.value.at(0) }, pos: cc.pos };
};

const parseSizeofAtom = (toks: List<Token>, pos: Int): PRes<Op> => {
  const cc = parseColonColon(toks, pos);
  return { value: { tag: "sizeOf", structName: join(cc.value, "::") }, pos: cc.pos };
};

const parseConstexprAtom = (toks: List<Token>, pos: Int): PRes<Op> =>
  tokAt(toks, pos).text === "("
    ? parseConstexprParens(toks, pos + 1)
    : parseConstexprColon(toks, pos);

const parseConstexprParens = (toks: List<Token>, pos: Int): PRes<Op> => {
  const inner = parseTextInParensLoop(toks, pos, 0, list<string>());
  return { value: { tag: "constExpr", value: inner.value }, pos: inner.pos };
};

const parseConstexprColon = (toks: List<Token>, pos: Int): PRes<Op> => {
  const cc = parseColonColon(toks, pos);
  return { value: { tag: "constExpr", value: join(cc.value, "::") }, pos: cc.pos };
};

const parseExprMulTail = (toks: List<Token>, pos: Int, left: Op): PRes<Op> =>
  tokAt(toks, pos).text === "*"
    ? parseExprMulStep(toks, pos + 1, left)
    : { value: left, pos: pos };

const parseExprMulStep = (toks: List<Token>, pos: Int, left: Op): PRes<Op> => {
  const r = parseExprAtom(toks, pos);
  return parseExprMulTail(toks, r.pos, { tag: "mulImm", left: left, right: r.value });
};

const parseExprMul = (toks: List<Token>, pos: Int): PRes<Op> => {
  const first = parseExprAtom(toks, skipNl(toks, pos));
  return parseExprMulTail(toks, first.pos, first.value);
};

const parseExprAddTail = (toks: List<Token>, pos: Int, left: Op): PRes<Op> => {
  const s = tokAt(toks, pos).text;
  return s === "+"
    ? parseExprAddStep(toks, pos + 1, left, true)
    : s === "-"
    ? parseExprAddStep(toks, pos + 1, left, false)
    : { value: left, pos: pos };
};

const parseExprAddStep = (toks: List<Token>, pos: Int, left: Op, isAdd: boolean): PRes<Op> => {
  const r = parseExprMul(toks, pos);
  return parseExprAddTail(
    toks,
    r.pos,
    isAdd ? { tag: "addImm", left: left, right: r.value } : { tag: "subImm", left: left, right: r.value },
  );
};

const parseExprAdd = (toks: List<Token>, pos: Int): PRes<Op> => {
  const first = parseExprMul(toks, skipNl(toks, pos));
  return parseExprAddTail(toks, first.pos, first.value);
};

const parseExprAndTail = (toks: List<Token>, pos: Int, left: Op): PRes<Op> =>
  tokAt(toks, pos).text === "&"
    ? parseExprAndStep(toks, pos + 1, left)
    : { value: left, pos: pos };

const parseExprAndStep = (toks: List<Token>, pos: Int, left: Op): PRes<Op> => {
  const r = parseExprAdd(toks, pos);
  return parseExprAndTail(toks, r.pos, { tag: "andImm", left: left, right: r.value });
};

const parseExprAnd = (toks: List<Token>, pos: Int): PRes<Op> => {
  const first = parseExprAdd(toks, skipNl(toks, pos));
  return parseExprAndTail(toks, first.pos, first.value);
};

const parseExprOrTail = (toks: List<Token>, pos: Int, left: Op): PRes<Op> => {
  const s = tokAt(toks, pos).text;
  return s === "|"
    ? parseExprOrStep(toks, pos + 1, left, true)
    : s === "^"
    ? parseExprOrStep(toks, pos + 1, left, false)
    : { value: left, pos: pos };
};

const parseExprOrStep = (toks: List<Token>, pos: Int, left: Op, isOr: boolean): PRes<Op> => {
  const r = parseExprAnd(toks, pos);
  return parseExprOrTail(
    toks,
    r.pos,
    isOr ? { tag: "orImm", left: left, right: r.value } : { tag: "xorImm", left: left, right: r.value },
  );
};

const parseExpr = (toks: List<Token>, pos: Int): PRes<Op> => {
  const first = parseExprAnd(toks, skipNl(toks, pos));
  return parseExprOrTail(toks, first.pos, first.value);
};

const couldBeExpr = (t: Token): boolean =>
  t.text === "-" || t.text === "~" || t.text === "constexpr" || t.text === "sizeof"
  || t.text === "(" || isIntTok(t) || isStrTok(t) || isVarTok(t);

const parseOperand = (toks: List<Token>, pos: Int): PRes<Op> => {
  const p0 = skipNl(toks, pos);
  const t = tokAt(toks, p0);
  return couldBeExpr(t)
    ? parseExprOrAddress(toks, p0)
    : t.text === "["
    ? parseAddress(toks, p0, { tag: "imm", value: 0 })
    : isLabelTok(t)
    ? { value: { tag: "labelRef", name: t.text }, pos: p0 + 1 }
    : isLocalLabelTok(t)
    ? { value: { tag: "localLabelRef", name: t.text }, pos: p0 + 1 }
    : { value: { tag: "imm", value: 0 }, pos: p0 + 1 };
};

const parseExprOrAddress = (toks: List<Token>, pos: Int): PRes<Op> => {
  const e = parseExpr(toks, pos);
  return tokAt(toks, e.pos).text === "[" ? parseAddress(toks, e.pos, e.value) : e;
};

const parseMacroVarsLoop = (toks: List<Token>, pos: Int, acc: List<string>): PRes<List<string>> => {
  const p0 = skipNl(toks, pos);
  const t = tokAt(toks, p0);
  return t.text === ")" || isEofTok(t)
    ? { value: acc, pos: p0 + 1 }
    : parseMacroVarAfterName(toks, skipNl(toks, p0 + 1), acc.append(t.text));
};

const parseMacroVarAfterName = (toks: List<Token>, pos: Int, acc: List<string>): PRes<List<string>> => {
  const t = tokAt(toks, pos);
  return t.text === ")"
    ? { value: acc, pos: pos + 1 }
    : parseMacroVarsLoop(toks, pos + 1, acc); // skip ','
};

const parseMacroVars = (toks: List<Token>, pos: Int): PRes<List<string>> => {
  const p0 = skipNl(toks, pos);
  return parseMacroVarsLoop(toks, p0 + 1, list<string>()); // skip '('
};

// Stop conditions for parseSequence:
// stopMode 0 = EOF, 1 = else|end|elsif, 2 = end
const isSeqStop = (t: Token, stopMode: Int): boolean =>
  isEofTok(t)
  || (stopMode === 1 && (t.text === "else" || t.text === "end" || t.text === "elsif"))
  || (stopMode === 2 && t.text === "end");

const parseInstrOperands = (
  toks: List<Token>,
  pos: Int,
  stopMode: Int,
  acc: List<Op>,
): { ops: List<Op>; ann: Option<string>; pos: Int } => {
  const op = parseOperand(toks, pos);
  const acc1 = acc.append(op.value);
  const next = tokAt(toks, op.pos);
  return isSeqStop(next, stopMode)
    ? { ops: acc1, ann: none(), pos: op.pos }
    : next.text === ","
    ? parseInstrOperands(toks, op.pos + 1, stopMode, acc1)
    : isAnnTok(next)
    ? { ops: acc1, ann: some(next.text), pos: op.pos + 2 } // consume annotation + newline
    : isNlTok(next)
    ? { ops: acc1, ann: none(), pos: op.pos + 1 }
    : { ops: acc1, ann: none(), pos: op.pos };
};

const parseMacroCallArgs = (
  toks: List<Token>,
  pos: Int,
  files: Dict<string, string>,
  acc: List<Op>,
): PRes<List<Op>> => {
  const p0 = skipNl(toks, pos);
  const t = tokAt(toks, p0);
  return t.text === ")" || isEofTok(t)
    ? { value: acc, pos: p0 + 1 }
    : parseMacroCallOneArg(toks, p0, files, acc);
};

const parseMacroCallOneArg = (
  toks: List<Token>,
  pos: Int,
  files: Dict<string, string>,
  acc: List<Op>,
): PRes<List<Op>> => {
  const t = tokAt(toks, pos);
  const arg = t.text === "macro"
    ? parseAnonMacro(toks, pos + 1, files)
    : parseOperand(toks, pos);
  const pNext = skipNl(toks, arg.pos);
  const sep = tokAt(toks, pNext);
  return sep.text === ")"
    ? { value: acc.append(arg.value), pos: pNext + 1 }
    : parseMacroCallArgs(toks, pNext + 1, files, acc.append(arg.value)); // skip ','
};

const parseAnonMacro = (toks: List<Token>, pos: Int, files: Dict<string, string>): PRes<Op> => {
  const vars = parseMacroVars(toks, pos);
  const body = parseSequence(toks, vars.pos, 2, files, list<Node>());
  return {
    value: { tag: "macroLambda", params: vars.value, body: body.value },
    pos: body.pos + 1, // consume 'end'
  };
};

const parseElsifChain = (
  toks: List<Token>,
  pos: Int,
  files: Dict<string, string>,
  pred: Pred,
  thenBody: List<Node>,
): PRes<Node> => {
  const t = tokAt(toks, pos);
  return t.text === "elsif"
    ? parseElsifBranch(toks, skipNl(toks, pos + 1), files, pred, thenBody)
    : t.text === "else"
    ? parseElseBranch(toks, pos + 1, files, pred, thenBody)
    : {
        value: { tag: "ifThenElse", pred: pred, thenBody: thenBody, elseBody: list<Node>({ tag: "skip" }) },
        pos: pos + 1, // consume 'end'
      };
};

const parseElsifBranch = (
  toks: List<Token>,
  pos: Int,
  files: Dict<string, string>,
  outerPred: Pred,
  outerThen: List<Node>,
): PRes<Node> => {
  const p = parsePred(toks, pos);
  const pAfter = tokAt(toks, p.pos).text === "then" || isNlTok(tokAt(toks, p.pos)) ? p.pos + 1 : p.pos;
  const body = parseSequence(toks, skipNl(toks, pAfter), 1, files, list<Node>());
  const nested = parseElsifChain(toks, body.pos, files, p.value, body.value);
  return {
    value: { tag: "ifThenElse", pred: outerPred, thenBody: outerThen, elseBody: list(nested.value) },
    pos: nested.pos,
  };
};

const parseElseBranch = (
  toks: List<Token>,
  pos: Int,
  files: Dict<string, string>,
  outerPred: Pred,
  outerThen: List<Node>,
): PRes<Node> => {
  const body = parseSequence(toks, pos, 2, files, list<Node>());
  return {
    value: { tag: "ifThenElse", pred: outerPred, thenBody: outerThen, elseBody: body.value },
    pos: body.pos + 1, // consume 'end'
  };
};

const parseSequence = (
  toks: List<Token>,
  pos: Int,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const t = tokAt(toks, pos);
  return isSeqStop(t, stopMode)
    ? { value: acc, pos: pos }
    : parseSeqItem(toks, pos, t, stopMode, files, acc);
};

const parseSeqItem = (
  toks: List<Token>,
  pos: Int,
  t: Token,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> =>
  match(t.kind, {
    nl: () => parseSequence(toks, pos + 1, stopMode, files, acc),
    ann: (a) => parseSequence(
      toks,
      pos + 2, // consume annotation + newline
      stopMode,
      files,
      acc.append({
        tag: "instr",
        opcode: a.isGlobal ? "globalAnnotation" : "localAnnotation",
        operands: list<Op>(),
        annotation: some(t.text),
      }),
    ),
    label: () => parseSequence(toks, pos + 2, stopMode, files, acc.append({ tag: "labelDef", name: t.text })),
    localLabel: () => parseSequence(toks, pos + 2, stopMode, files, acc.append({ tag: "localLabelDef", name: t.text })),
    _: () => parseSeqWord(toks, pos, t, stopMode, files, acc),
  });

const parseSeqWord = (
  toks: List<Token>,
  pos: Int,
  t: Token,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> =>
  t.text === "const"
    ? parseConstDeclNode(toks, pos + 1, stopMode, files, acc)
    : t.text === "error"
    ? parseSequence(toks, pos + 1, stopMode, files, acc.append({ tag: "errorNode" }))
    : t.text === "if"
    ? parseIfNode(toks, skipNl(toks, pos + 1), stopMode, files, acc)
    : t.text === "macro"
    ? parseMacroDefNode(toks, skipNl(toks, pos + 1), stopMode, files, acc)
    : t.text === "global"
    ? parseGlobalNode(toks, skipNl(toks, pos + 1), stopMode, files, acc)
    : t.text === "include"
    ? parseIncludeNode(toks, pos + 1, stopMode, files, acc)
    : isInstrTok(t)
    ? parseInstrNode(toks, pos + 1, t.text, stopMode, files, acc)
    : isIdentTok(t) && tokAt(toks, pos + 1).text === "("
    ? parseMacroCallNode(toks, pos + 2, t.text, stopMode, files, acc)
    : parseSequence(toks, pos + 1, stopMode, files, acc);

const parseConstDeclNode = (
  toks: List<Token>,
  pos: Int,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const name = tokAt(toks, pos).text;
  const val = parseOperand(toks, pos + 2); // skip '='
  return parseSequence(toks, val.pos, stopMode, files, acc.append({ tag: "constDecl", name: name, value: val.value }));
};

const parseIfNode = (
  toks: List<Token>,
  pos: Int,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const pred = parsePred(toks, pos);
  const pAfter = tokAt(toks, pred.pos).text === "then" || isNlTok(tokAt(toks, pred.pos)) ? pred.pos + 1 : pred.pos;
  const thenBody = parseSequence(toks, skipNl(toks, pAfter), 1, files, list<Node>());
  const node = parseElsifChain(toks, thenBody.pos, files, pred.value, thenBody.value);
  return parseSequence(toks, node.pos, stopMode, files, acc.append(node.value));
};

const parseMacroDefNode = (
  toks: List<Token>,
  pos: Int,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const name = tokAt(toks, pos).text;
  const vars = parseMacroVars(toks, pos + 1);
  const body = parseSequence(toks, vars.pos, 2, files, list<Node>());
  return parseSequence(
    toks,
    body.pos + 1, // consume 'end'
    stopMode,
    files,
    acc.append({ tag: "macroDef", name: name, params: vars.value, body: body.value }),
  );
};

const parseGlobalNode = (
  toks: List<Token>,
  pos: Int,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const name = tokAt(toks, pos).text;
  return parseSequence(toks, pos + 1, stopMode, files, acc.append({ tag: "globalDecl", name: name }));
};

const parseIncludeNode = (
  toks: List<Token>,
  pos: Int,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const modName = tokAt(toks, pos).text;
  const fileName = `${modName}.asm`;
  const included = match(files.get(fileName), {
    none: () => list<Node>(),
    some: (src) => parseFile(src.value, files),
  });
  return parseSequence(toks, pos + 1, stopMode, files, acc.append({ tag: "seq", items: included }));
};

const parseInstrNode = (
  toks: List<Token>,
  pos: Int,
  opcode: string,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const next = tokAt(toks, pos);
  return isSeqStop(next, stopMode)
    ? { value: acc.append({ tag: "instr", opcode: opcode, operands: list<Op>(), annotation: none() }), pos: pos }
    : isAnnTok(next)
    ? parseSequence(toks, pos + 2, stopMode, files, acc.append({
        tag: "instr", opcode: opcode, operands: list<Op>(), annotation: some(next.text),
      }))
    : isNlTok(next)
    ? parseSequence(toks, pos + 1, stopMode, files, acc.append({
        tag: "instr", opcode: opcode, operands: list<Op>(), annotation: none(),
      }))
    : parseInstrWithOps(toks, pos, opcode, stopMode, files, acc);
};

const parseInstrWithOps = (
  toks: List<Token>,
  pos: Int,
  opcode: string,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const res = parseInstrOperands(toks, pos, stopMode, list<Op>());
  return parseSequence(toks, res.pos, stopMode, files, acc.append({
    tag: "instr", opcode: opcode, operands: res.ops, annotation: res.ann,
  }));
};

const parseMacroCallNode = (
  toks: List<Token>,
  pos: Int,
  name: string,
  stopMode: Int,
  files: Dict<string, string>,
  acc: List<Node>,
): PRes<List<Node>> => {
  const args = parseMacroCallArgs(toks, pos, files, list<Op>());
  const after = tokAt(toks, args.pos);
  const ann = isAnnTok(after) ? some(after.text) : none<string>();
  const nextPos = isAnnTok(after) ? args.pos + 2 : args.pos;
  return parseSequence(toks, nextPos, stopMode, files, acc.append({
    tag: "macroCall", name: name, operands: args.value, annotation: ann,
  }));
};

const parseFile = (source: string, files: Dict<string, string>): List<Node> => {
  const toks = lexAsm(source);
  return parseSequence(toks, 0, 0, files, list<Node>()).value;
};

// ---- Canonical AST Dumper (matches ast.js .dump()) ----

const dumpPred = (p: Pred): string => match(p, {
  pTrue: () => "true",
  pFalse: () => "false",
  pSetting: (s) => s.name,
  pAnd: (a) => `(${dumpPred(a.left)} and ${dumpPred(a.right)})`,
  pOr: (o) => `(${dumpPred(o.left)} or ${dumpPred(o.right)})`,
  pNot: (n) => `(not${dumpPred(n.child)})`,
});

const dumpOp = (op: Op): string => match(op, {
  imm: (x) => x.value.show(),
  strLit: (x) => `"${x.value}"`,
  reg: (x) => x.name,
  fpReg: (x) => x.name,
  varRef: (x) => x.name,
  structOffset: (x) => `${x.structName}::${x.fieldName}`,
  sizeOf: (x) => `sizeof ${x.structName}`,
  constExpr: (x) => `constexpr (${x.value})`,
  labelRef: (x) => x.name,
  localLabelRef: (x) => x.name,
  addImm: (x) => `(${dumpOp(x.left)} + ${dumpOp(x.right)})`,
  subImm: (x) => `(${dumpOp(x.left)} - ${dumpOp(x.right)})`,
  mulImm: (x) => `(${dumpOp(x.left)} * ${dumpOp(x.right)})`,
  andImm: (x) => `(${dumpOp(x.left)} & ${dumpOp(x.right)})`,
  orImm: (x) => `(${dumpOp(x.left)} | ${dumpOp(x.right)})`,
  xorImm: (x) => `(${dumpOp(x.left)} ^ ${dumpOp(x.right)})`,
  negImm: (x) => `(-${dumpOp(x.child)})`,
  bitnotImm: (x) => `(~${dumpOp(x.child)})`,
  addr: (x) => `${dumpOp(x.offset)}[${dumpOp(x.base)}]`,
  baseIndex: (x) => `${dumpOp(x.offset)}[${dumpOp(x.base)}, ${dumpOp(x.index)}, ${x.scale.show()}]`,
  absAddr: (x) => `${dumpOp(x.address)}[]`,
  macroLambda: (x) => `macro (${join(x.params, ", ")})\n${dumpSeq(x.body)}\nend`,
});

const dumpNode = (node: Node): string => match(node, {
  constDecl: (c) => `const ${c.name} = ${dumpOp(c.value)}`,
  errorNode: () => "    error",
  skip: () => "    skip",
  ifThenElse: (x) => `if ${dumpPred(x.pred)}\n${dumpSeq(x.thenBody)}\nelse\n${dumpSeq(x.elseBody)}\nend`,
  macroDef: (m) => `macro ${m.name}(${join(m.params, ", ")})\n${dumpSeq(m.body)}\nend`,
  macroCall: (m) => `    ${m.name}(${join(m.operands.map(dumpOp), ", ")})`,
  instr: (i) => `    ${i.opcode} ${join(i.operands.map(dumpOp), ", ")}`,
  labelDef: (l) => `${l.name}:`,
  localLabelDef: (l) => `${l.name}:`,
  globalDecl: (g) => `global ${g.name}`,
  seq: (s) => dumpSeq(s.items),
});

const dumpSeq = (nodes: List<Node>): string => join(nodes.map(dumpNode), "\n");

// ---- AST Lowering & Platform Resolution Pass ----
// Evaluates target predicates, folds constant expressions, expands macros/lambdas,
// and profiles lowered instruction statistics.

type MacroEntry = { params: List<string>; body: List<Node> };

type LowerEnv = {
  settings: Dict<string, boolean>;
  consts: Dict<string, Op>;
  macros: Dict<string, MacroEntry>;
};

type LowerStats = {
  instrCount: Int;
  branchCount: Int;
  termCount: Int;
  addrCount: Int;
  structCount: Int;
  labelCount: Int;
  constFolded: Int;
  hash: Int;
};

const evalPred = (settings: Dict<string, boolean>, p: Pred): boolean => match(p, {
  pTrue: () => true,
  pFalse: () => false,
  pSetting: (s) => settings.get(s.name).orElse(false),
  pAnd: (a) => evalPred(settings, a.left) && evalPred(settings, a.right),
  pOr: (o) => evalPred(settings, o.left) || evalPred(settings, o.right),
  pNot: (n) => !evalPred(settings, n.child),
});

const resolveOp = (env: LowerEnv, op: Op, depth: Int): Op =>
  depth > 8 ? op : match(op, {
    varRef: (v) => match(env.consts.get(v.name), {
      none: () => op,
      some: (bound) => resolveOp(env, bound.value, depth + 1),
    }),
    addImm: (x) => foldBinOp(resolveOp(env, x.left, depth), resolveOp(env, x.right, depth), 1),
    subImm: (x) => foldBinOp(resolveOp(env, x.left, depth), resolveOp(env, x.right, depth), 2),
    mulImm: (x) => foldBinOp(resolveOp(env, x.left, depth), resolveOp(env, x.right, depth), 3),
    andImm: (x) => foldBinOp(resolveOp(env, x.left, depth), resolveOp(env, x.right, depth), 4),
    orImm: (x) => foldBinOp(resolveOp(env, x.left, depth), resolveOp(env, x.right, depth), 5),
    xorImm: (x) => foldBinOp(resolveOp(env, x.left, depth), resolveOp(env, x.right, depth), 6),
    negImm: (x) => foldUnaryOp(resolveOp(env, x.child, depth), true),
    bitnotImm: (x) => foldUnaryOp(resolveOp(env, x.child, depth), false),
    addr: (x) => ({ tag: "addr", base: resolveOp(env, x.base, depth), offset: resolveOp(env, x.offset, depth) }),
    baseIndex: (x) => ({
      tag: "baseIndex",
      base: resolveOp(env, x.base, depth),
      index: resolveOp(env, x.index, depth),
      scale: x.scale,
      offset: resolveOp(env, x.offset, depth),
    }),
    absAddr: (x) => ({ tag: "absAddr", address: resolveOp(env, x.address, depth) }),
    _: () => op,
  });

const foldBinOp = (l: Op, r: Op, kind: Int): Op =>
  match(l, {
    imm: (li) => match(r, {
      imm: (ri): Op => ({
        tag: "imm",
        value: kind === 1 ? li.value.addWrapping(ri.value)
          : kind === 2 ? li.value.subWrapping(ri.value)
          : kind === 3 ? li.value.mulWrapping(ri.value)
          : kind === 4 ? li.value.and(ri.value)
          : kind === 5 ? li.value.or(ri.value)
          : li.value.xor(ri.value),
      }),
      _: (): Op => rebuildBinOp(l, r, kind),
    }),
    _: (): Op => rebuildBinOp(l, r, kind),
  });

const rebuildBinOp = (l: Op, r: Op, kind: Int): Op =>
  kind === 1 ? { tag: "addImm", left: l, right: r }
  : kind === 2 ? { tag: "subImm", left: l, right: r }
  : kind === 3 ? { tag: "mulImm", left: l, right: r }
  : kind === 4 ? { tag: "andImm", left: l, right: r }
  : kind === 5 ? { tag: "orImm", left: l, right: r }
  : { tag: "xorImm", left: l, right: r };

const foldUnaryOp = (c: Op, isNeg: boolean): Op =>
  match(c, {
    imm: (ci): Op => ({ tag: "imm", value: isNeg ? (0).subWrapping(ci.value) : ci.value.not() }),
    _: (): Op => isNeg ? { tag: "negImm", child: c } : { tag: "bitnotImm", child: c },
  });

const hashStr = (s: string, init: Int): Int => {
  const b = utf8(s);
  return hashBytes(b, 0, b.length(), init);
};

const hashBytes = (b: Bytes, i: Int, n: Int, h: Int): Int =>
  i >= n ? h : hashBytes(b, i + 1, n, h.mulWrapping(31).addWrapping(byteAt(b, i)).and(0x7fffffff));

const tallyOp = (st: LowerStats, op: Op): LowerStats => match(op, {
  imm: (x) => ({
    instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
    addrCount: st.addrCount, structCount: st.structCount, labelCount: st.labelCount,
    constFolded: st.constFolded + 1,
    hash: st.hash.mulWrapping(31).addWrapping(x.value.and(0xffff)).and(0x7fffffff),
  }),
  structOffset: (x) => ({
    instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
    addrCount: st.addrCount, structCount: st.structCount + 1, labelCount: st.labelCount,
    constFolded: st.constFolded,
    hash: hashStr(x.fieldName, hashStr(x.structName, st.hash)),
  }),
  addr: (x) => {
    const s1 = tallyOp(tallyOp(st, x.base), x.offset);
    return {
      instrCount: s1.instrCount, branchCount: s1.branchCount, termCount: s1.termCount,
      addrCount: s1.addrCount + 1, structCount: s1.structCount, labelCount: s1.labelCount,
      constFolded: s1.constFolded, hash: s1.hash,
    };
  },
  baseIndex: (x) => {
    const s1 = tallyOp(tallyOp(tallyOp(st, x.base), x.index), x.offset);
    return {
      instrCount: s1.instrCount, branchCount: s1.branchCount, termCount: s1.termCount,
      addrCount: s1.addrCount + 1, structCount: s1.structCount, labelCount: s1.labelCount,
      constFolded: s1.constFolded,
      hash: s1.hash.mulWrapping(31).addWrapping(x.scale).and(0x7fffffff),
    };
  },
  absAddr: (x) => {
    const s1 = tallyOp(st, x.address);
    return {
      instrCount: s1.instrCount, branchCount: s1.branchCount, termCount: s1.termCount,
      addrCount: s1.addrCount + 1, structCount: s1.structCount, labelCount: s1.labelCount,
      constFolded: s1.constFolded, hash: s1.hash,
    };
  },
  addImm: (x) => tallyOp(tallyOp(st, x.left), x.right),
  subImm: (x) => tallyOp(tallyOp(st, x.left), x.right),
  mulImm: (x) => tallyOp(tallyOp(st, x.left), x.right),
  andImm: (x) => tallyOp(tallyOp(st, x.left), x.right),
  orImm: (x) => tallyOp(tallyOp(st, x.left), x.right),
  xorImm: (x) => tallyOp(tallyOp(st, x.left), x.right),
  negImm: (x) => tallyOp(st, x.child),
  bitnotImm: (x) => tallyOp(st, x.child),
  reg: (x) => ({
    instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
    addrCount: st.addrCount, structCount: st.structCount, labelCount: st.labelCount,
    constFolded: st.constFolded, hash: hashStr(x.name, st.hash),
  }),
  fpReg: (x) => ({
    instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
    addrCount: st.addrCount, structCount: st.structCount, labelCount: st.labelCount,
    constFolded: st.constFolded, hash: hashStr(x.name, st.hash),
  }),
  labelRef: (x) => ({
    instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
    addrCount: st.addrCount, structCount: st.structCount, labelCount: st.labelCount,
    constFolded: st.constFolded, hash: hashStr(x.name, st.hash),
  }),
  localLabelRef: (x) => ({
    instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
    addrCount: st.addrCount, structCount: st.structCount, labelCount: st.labelCount,
    constFolded: st.constFolded, hash: hashStr(x.name, st.hash),
  }),
  _: () => st,
});

const bindMacroArgs = (
  env: LowerEnv,
  params: List<string>,
  args: List<Op>,
  i: Int,
): LowerEnv =>
  i >= params.len() || i >= args.len()
    ? env
    : bindMacroOneArg(env, params, args, i, params.at(i), args.at(i));

const bindMacroOneArg = (
  env: LowerEnv,
  params: List<string>,
  args: List<Op>,
  i: Int,
  pName: string,
  arg: Op,
): LowerEnv =>
  match(arg, {
    macroLambda: (lam) => bindMacroArgs(
      { settings: env.settings, consts: env.consts, macros: env.macros.set(pName, { params: lam.params, body: lam.body }) },
      params, args, i + 1,
    ),
    _: () => bindMacroArgs(
      { settings: env.settings, consts: env.consts.set(pName, arg), macros: env.macros },
      params, args, i + 1,
    ),
  });

const lowerNodes = (
  nodes: List<Node>,
  i: Int,
  env: LowerEnv,
  st: LowerStats,
  depth: Int,
): { env: LowerEnv; stats: LowerStats } =>
  i >= nodes.len()
    ? { env: env, stats: st }
    : lowerNodeStep(nodes, i, lowerOneNode(nodes.at(i), env, st, depth), depth);

const lowerNodeStep = (
  nodes: List<Node>,
  i: Int,
  res: { env: LowerEnv; stats: LowerStats },
  depth: Int,
): { env: LowerEnv; stats: LowerStats } =>
  lowerNodes(nodes, i + 1, res.env, res.stats, depth);

const lowerOneNode = (
  node: Node,
  env: LowerEnv,
  st: LowerStats,
  depth: Int,
): { env: LowerEnv; stats: LowerStats } => match(node, {
  constDecl: (c) => {
    const resolved = resolveOp(env, c.value, 0);
    return {
      env: { settings: env.settings, consts: env.consts.set(c.name, resolved), macros: env.macros },
      stats: tallyOp(st, resolved),
    };
  },
  errorNode: () => ({ env: env, stats: st }),
  skip: () => ({ env: env, stats: st }),
  ifThenElse: (x) => evalPred(env.settings, x.pred)
    ? lowerNodes(x.thenBody, 0, env, st, depth)
    : lowerNodes(x.elseBody, 0, env, st, depth),
  macroDef: (m) => ({
    env: { settings: env.settings, consts: env.consts, macros: env.macros.set(m.name, { params: m.params, body: m.body }) },
    stats: st,
  }),
  macroCall: (mc) => depth >= 6
    ? { env: env, stats: st }
    : match(env.macros.get(mc.name), {
        none: () => {
          // External macro (e.g. setEntryAddress): tally resolved operands
          const resolvedOps = mc.operands.map((o) => resolveOp(env, o, 0));
          const st1 = resolvedOps.fold(st, tallyOp);
          return {
            env: env,
            stats: {
              instrCount: st1.instrCount + 1, branchCount: st1.branchCount, termCount: st1.termCount,
              addrCount: st1.addrCount, structCount: st1.structCount, labelCount: st1.labelCount,
              constFolded: st1.constFolded, hash: hashStr(mc.name, st1.hash),
            },
          };
        },
        some: (def) => {
          const resolvedArgs = mc.operands.map((o) => resolveOp(env, o, 0));
          const callEnv = bindMacroArgs(env, def.value.params, resolvedArgs, 0);
          const inner = lowerNodes(def.value.body, 0, callEnv, st, depth + 1);
          return { env: env, stats: inner.stats };
        },
      }),
  instr: (ins) => {
    const resolvedOps = ins.operands.map((o) => resolveOp(env, o, 0));
    const st1 = resolvedOps.fold(st, tallyOp);
    return {
      env: env,
      stats: {
        instrCount: st1.instrCount + 1,
        branchCount: isBranchOp(ins.opcode) ? st1.branchCount + 1 : st1.branchCount,
        termCount: !hasFallThroughOp(ins.opcode) ? st1.termCount + 1 : st1.termCount,
        addrCount: st1.addrCount,
        structCount: st1.structCount,
        labelCount: st1.labelCount,
        constFolded: st1.constFolded,
        hash: hashStr(ins.opcode, st1.hash),
      },
    };
  },
  labelDef: (l) => ({
    env: env,
    stats: {
      instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
      addrCount: st.addrCount, structCount: st.structCount, labelCount: st.labelCount + 1,
      constFolded: st.constFolded, hash: hashStr(l.name, st.hash),
    },
  }),
  localLabelDef: (l) => ({
    env: env,
    stats: {
      instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
      addrCount: st.addrCount, structCount: st.structCount, labelCount: st.labelCount + 1,
      constFolded: st.constFolded, hash: hashStr(l.name, st.hash),
    },
  }),
  globalDecl: (g) => ({
    env: env,
    stats: {
      instrCount: st.instrCount, branchCount: st.branchCount, termCount: st.termCount,
      addrCount: st.addrCount, structCount: st.structCount, labelCount: st.labelCount + 1,
      constFolded: st.constFolded, hash: hashStr(g.name, st.hash),
    },
  }),
  seq: (s) => lowerNodes(s.items, 0, env, st, depth),
});

// ---- Realistic LLInt .asm Corpora Extracted from InitBytecodes.asm & LowLevelInterpreter.asm ----

const initBytecodesAsm: string = join(list(
  "# Autogenerated from JavaScriptCore/bytecode/BytecodeList.json",
  "setEntryAddress(0, _llint_op_enter)",
  "setEntryAddress(1, _llint_op_get_scope)",
  "setEntryAddress(2, _llint_op_create_direct_arguments)",
  "setEntryAddress(3, _llint_op_create_scoped_arguments)",
  "setEntryAddress(4, _llint_op_create_cloned_arguments)",
  "setEntryAddress(5, _llint_op_create_this)",
  "setEntryAddress(6, _llint_op_get_argument)",
  "setEntryAddress(7, _llint_op_argument_count)",
  "setEntryAddress(8, _llint_op_to_this)",
  "setEntryAddress(9, _llint_op_check_tdz)",
  "setEntryAddress(10, _llint_op_new_object)",
  "setEntryAddress(11, _llint_op_new_array)",
  "setEntryAddress(12, _llint_op_new_array_with_size)",
  "setEntryAddress(13, _llint_op_new_array_with_spread)",
  "setEntryAddress(14, _llint_op_spread)",
  "setEntryAddress(15, _llint_op_new_array_buffer)",
  "setEntryAddress(16, _llint_op_new_regexp)",
  "setEntryAddress(17, _llint_op_mov)",
  "setEntryAddress(18, _llint_op_not)",
  "setEntryAddress(19, _llint_op_eq)",
  "setEntryAddress(20, _llint_op_eq_null)",
  "setEntryAddress(21, _llint_op_neq)",
  "setEntryAddress(22, _llint_op_neq_null)",
  "setEntryAddress(23, _llint_op_stricteq)",
  "setEntryAddress(24, _llint_op_nstricteq)",
  "setEntryAddress(25, _llint_op_less)",
  "setEntryAddress(26, _llint_op_lesseq)",
  "setEntryAddress(27, _llint_op_greater)",
  "setEntryAddress(28, _llint_op_greatereq)",
  "setEntryAddress(29, _llint_op_inc)",
  "setEntryAddress(30, _llint_op_dec)",
  "setEntryAddress(31, _llint_op_to_number)",
  "setEntryAddress(32, _llint_op_to_string)",
  "setEntryAddress(33, _llint_op_negate)",
  "setEntryAddress(34, _llint_op_add)",
  "setEntryAddress(35, _llint_op_mul)",
  "setEntryAddress(36, _llint_op_div)",
  "setEntryAddress(37, _llint_op_mod)",
  "setEntryAddress(38, _llint_op_sub)",
  "setEntryAddress(39, _llint_op_pow)",
  "setEntryAddress(40, _llint_op_lshift)",
  "setEntryAddress(41, _llint_op_rshift)",
  "setEntryAddress(42, _llint_op_urshift)",
  "setEntryAddress(43, _llint_op_unsigned)",
  "setEntryAddress(44, _llint_op_bitand)",
  "setEntryAddress(45, _llint_op_bitxor)",
  "setEntryAddress(46, _llint_op_bitor)",
  "setEntryAddress(47, _llint_op_typeof)",
  "setEntryAddress(48, _llint_op_get_by_id)",
  "setEntryAddress(49, _llint_op_put_by_id)",
  "setEntryAddress(50, _llint_op_get_by_val)",
  "setEntryAddress(51, _llint_op_put_by_val)",
  "setEntryAddress(52, _llint_op_jmp)",
  "setEntryAddress(53, _llint_op_jtrue)",
  "setEntryAddress(54, _llint_op_jfalse)",
  "setEntryAddress(55, _llint_op_loop_hint)",
  "setEntryAddress(56, _llint_op_call)",
  "setEntryAddress(57, _llint_op_tail_call)",
  "setEntryAddress(58, _llint_op_ret)",
  "setEntryAddress(59, _llint_op_construct)",
  "setEntryAddress(60, _llint_op_debug)",
  "setEntryAddress(61, _llint_op_end)",
  "setEntryAddress(62, _llint_program_prologue)",
  "setEntryAddress(63, _llint_function_for_call_prologue)",
  "",
), "\n");

const lowLevelInterpreterAsm: string = join(list(
  "# Extracted from WebKit JavaScriptCore/llint/LowLevelInterpreter.asm",
  "if ARMv7k",
  "end",
  "if ARMv7s",
  "end",
  "",
  "const PtrSize = 8",
  "if JSVALUE64",
  "    const CallFrameHeaderSlots = 5",
  "else",
  "    const CallFrameHeaderSlots = 4",
  "    const CallFrameAlignSlots = 1",
  "end",
  "const SlotSize = 8",
  "const JSEnvironmentRecord_variables = (sizeof JSEnvironmentRecord + SlotSize - 1) & ~(SlotSize - 1)",
  "const DirectArguments_storage = (sizeof DirectArguments + SlotSize - 1) & ~(SlotSize - 1)",
  "const StackAlignment = 16",
  "const StackAlignmentSlots = 2",
  "const StackAlignmentMask = StackAlignment - 1",
  "const CallerFrameAndPCSize = 2 * PtrSize",
  "const CallerFrame = 0",
  "const ReturnPC = CallerFrame + PtrSize",
  "const CodeBlock = ReturnPC + PtrSize",
  "const Callee = CodeBlock + SlotSize",
  "const ArgumentCount = Callee + SlotSize",
  "const ThisArgumentOffset = ArgumentCount + SlotSize",
  "const FirstArgumentOffset = ThisArgumentOffset + SlotSize",
  "const CallFrameHeaderSize = ThisArgumentOffset",
  "",
  "if JSVALUE64",
  "    const TagBitTypeOther = 0x2",
  "    const TagBitBool      = 0x4",
  "    const TagBitUndefined = 0x8",
  "    const ValueEmpty      = 0x0",
  "    const ValueFalse      = TagBitTypeOther | TagBitBool",
  "    const ValueTrue       = TagBitTypeOther | TagBitBool | 1",
  "    const ValueUndefined  = TagBitTypeOther | TagBitUndefined",
  "    const ValueNull       = TagBitTypeOther",
  "    const TagTypeNumber   = 0xffff000000000000",
  "    const TagMask         = TagTypeNumber | TagBitTypeOther",
  "else",
  "    const Int32Tag = -1",
  "    const BooleanTag = -2",
  "    const NullTag = -3",
  "    const UndefinedTag = -4",
  "    const CellTag = -5",
  "end",
  "",
  "const PutByIdPrimaryTypeMask = constexpr PutByIdPrimaryTypeMask",
  "const ResolveTypeMask = constexpr GetPutInfo::typeBits",
  "const MarkedBlockSize = constexpr (sizeof(void*) * 4096)",
  "const MarkedBlockMask = ~(MarkedBlockSize - 1)",
  "const BlackThreshold = 010",
  "const ArithProfileInt = 0x100000",
  "const ArithProfileNumber = 0x200000",
  "",
  "if X86_64 or ARM64 or C_LOOP",
  "    const maxFrameExtentForSlowPathCall = 0",
  "elsif ARM or ARMv7_TRADITIONAL or ARMv7",
  "    const maxFrameExtentForSlowPathCall = 24",
  "elsif X86 or X86_WIN",
  "    const maxFrameExtentForSlowPathCall = 40",
  "elsif MIPS",
  "    const maxFrameExtentForSlowPathCall = 40",
  "elsif X86_64_WIN",
  "    const maxFrameExtentForSlowPathCall = 64",
  "end",
  "",
  "if X86_64 or X86_64_WIN or ARM64",
  "    const CalleeSaveSpaceAsVirtualRegisters = 3",
  "else",
  "    const CalleeSaveSpaceAsVirtualRegisters = 0",
  "end",
  "const CalleeSaveSpaceStackAligned = (CalleeSaveSpaceAsVirtualRegisters * SlotSize + StackAlignment - 1) & ~StackAlignmentMask",
  "",
  "if JSVALUE64",
  "    const PC = t4",
  "    if ARM64",
  "        const PB = csr7",
  "        const tagTypeNumber = csr8",
  "        const tagMask = csr9",
  "    elsif X86_64",
  "        const PB = csr2",
  "        const tagTypeNumber = csr3",
  "        const tagMask = csr4",
  "    elsif C_LOOP",
  "        const PB = csr0",
  "        const tagTypeNumber = csr1",
  "        const tagMask = csr2",
  "    end",
  "    macro loadisFromInstruction(offset, dest)",
  "        loadis offset * 8[PB, PC, 8], dest",
  "    end",
  "    macro loadpFromInstruction(offset, dest)",
  "        loadp offset * 8[PB, PC, 8], dest",
  "    end",
  "    macro storeisToInstruction(value, offset)",
  "        storei value, offset * 8[PB, PC, 8]",
  "    end",
  "else",
  "    const PC = t4",
  "    macro loadisFromInstruction(offset, dest)",
  "        loadis offset * 4[PC], dest",
  "    end",
  "end",
  "",
  "if BIG_ENDIAN",
  "    const TagOffset = 0",
  "    const PayloadOffset = 4",
  "else",
  "    const TagOffset = 4",
  "    const PayloadOffset = 0",
  "end",
  "",
  "macro crash()",
  "    if C_LOOP",
  "        cloopCrash",
  "    else",
  "        call _llint_crash",
  "    end",
  "end",
  "",
  "macro assert(assertion)",
  "    if ASSERT_ENABLED",
  "        assertion(.ok)",
  "        crash()",
  "    .ok:",
  "    end",
  "end",
  "",
  "macro preserveCallerPCAndCFR()",
  "    if C_LOOP or ARM or ARMv7 or MIPS",
  "        push lr",
  "        push cfr",
  "    elsif X86 or X86_WIN or X86_64 or X86_64_WIN",
  "        push cfr",
  "    elsif ARM64",
  "        push cfr, lr",
  "    else",
  "        error",
  "    end",
  "    move sp, cfr",
  "end",
  "",
  "macro restoreCallerPCAndCFR()",
  "    move cfr, sp",
  "    if C_LOOP or ARM or ARMv7 or MIPS",
  "        pop cfr",
  "        pop lr",
  "    elsif X86 or X86_WIN or X86_64 or X86_64_WIN",
  "        pop cfr",
  "    elsif ARM64",
  "        pop lr, cfr",
  "    end",
  "end",
  "",
  "macro preserveCalleeSavesUsedByLLInt()",
  "    subp CalleeSaveSpaceStackAligned, sp",
  "    if ARM64",
  "        emit \"stp x27, x28, [x29, #-16]\"",
  "        emit \"stp xzr, x26, [x29, #-32]\"",
  "    elsif X86_64",
  "        storep csr4, -8[cfr]",
  "        storep csr3, -16[cfr]",
  "        storep csr2, -24[cfr]",
  "    end",
  "end",
  "",
  "macro restoreCalleeSavesUsedByLLInt()",
  "    if ARM64",
  "        emit \"ldp xzr, x26, [x29, #-32]\"",
  "        emit \"ldp x27, x28, [x29, #-16]\"",
  "    elsif X86_64",
  "        loadp -24[cfr], csr2",
  "        loadp -16[cfr], csr3",
  "        loadp -8[cfr], csr4",
  "    end",
  "end",
  "",
  "macro getFrameRegisterSizeForCodeBlock(codeBlock, size)",
  "    loadi CodeBlock::m_numCalleeLocals[codeBlock], size",
  "    lshiftp 3, size",
  "    addp maxFrameExtentForSlowPathCall, size",
  "end",
  "",
  "macro restoreStackPointerAfterCall()",
  "    loadp CodeBlock[cfr], t2",
  "    getFrameRegisterSizeForCodeBlock(t2, t2)",
  "    if ARMv7",
  "        subp cfr, t2, t2",
  "        move t2, sp",
  "    else",
  "        subp cfr, t2, sp",
  "    end",
  "end",
  "",
  "macro checkStackPointerAlignment(tempReg, location)",
  "    if not (ARM64 or C_LOOP)",
  "        andp sp, StackAlignmentMask, tempReg",
  "        btpz tempReg, .stackPointerOkay",
  "        move location, tempReg",
  "        break",
  "    .stackPointerOkay:",
  "    end",
  "end",
  "",
  "macro arrayProfile(cellAndIndexingType, profile, scratch)",
  "    const cell = cellAndIndexingType",
  "    const indexingType = cellAndIndexingType",
  "    loadi JSCell::m_structureID[cell], scratch",
  "    storei scratch, ArrayProfile::m_lastSeenStructureID[profile]",
  "    loadb JSCell::m_indexingTypeAndMisc[cell], indexingType",
  "end",
  "",
  "macro checkSwitchToJIT(increment, action)",
  "    loadp CodeBlock[cfr], t0",
  "    baddis increment, CodeBlock::m_llintExecuteCounter + BaselineExecutionCounter::m_counter[t0], .continue",
  "    action()",
  ".continue:",
  "end",
  "",
  "macro callOpcodeSlowPath(slowPath)",
  "    call slowPath",
  "    restoreStackPointerAfterCall()",
  "end",
  "",
  "macro dispatch(advance)",
  "    addp advance, PC",
  "    jmp [PB, PC, 8]",
  "end",
  "",
  "macro prepareForTailCall(callee, temp1, temp2, temp3)",
  "    restoreCalleeSavesUsedByLLInt()",
  "    loadi PayloadOffset + ArgumentCount[cfr], temp2",
  "    loadp CodeBlock[cfr], temp1",
  "    loadp CodeBlock::m_numParameters[temp1], temp1",
  "    bilteq temp1, temp2, .noArityFixup",
  "    move temp1, temp2",
  ".noArityFixup:",
  "    muli SlotSize, temp2",
  "    addi StackAlignment - 1 + CallFrameHeaderSize, temp2",
  "    andi ~StackAlignmentMask, temp2",
  "    move cfr, temp1",
  "    addp temp2, temp1",
  "    subp temp2, temp1",
  "    loadp [cfr], cfr",
  ".copyLoop:",
  "    subi PtrSize, temp2",
  "    loadp [sp, temp2, 1], temp3",
  "    storep temp3, [temp1, temp2, 1]",
  "    btinz temp2, .copyLoop",
  "    move temp1, sp",
  "    jmp callee",
  "end",
  "",
  "// Global entry points",
  "global _llint_program_prologue",
  "global _llint_function_for_call_prologue",
  "",
  "_llint_program_prologue:",
  "    preserveCallerPCAndCFR()",
  "    preserveCalleeSavesUsedByLLInt()",
  "    checkStackPointerAlignment(t2, 0xbad0001)",
  "    loadp CodeBlock[cfr], t1 // load current code block",
  "    loadp CodeBlock::m_instructions[t1], PB",
  "    move 0, PC",
  "    loadp 0x1000[], t3",
  "    dispatch(0)",
  "",
  "_llint_op_add:",
  "    loadisFromInstruction(2, t0)",
  "    loadisFromInstruction(3, t1)",
  "    loadq [cfr, t0, 8], t0",
  "    loadq [cfr, t1, 8], t1",
  "    baddio t1, t0, .slowAdd",
  "    loadisFromInstruction(1, t2)",
  "    storeq t0, [cfr, t2, 8]",
  "    dispatch(5)",
  ".slowAdd:",
  "    callOpcodeSlowPath(_slow_path_add)",
  "    dispatch(5)",
  "",
  "_llint_op_get_by_val:",
  "    loadisFromInstruction(2, t0)",
  "    loadisFromInstruction(3, t1)",
  "    arrayProfile(t0, t3, t2)",
  "    loadp JSObject::m_butterfly[t0], t2",
  "    loadq [t2, t1, 8], t0",
  "    loadisFromInstruction(1, t3)",
  "    storeq t0, [cfr, t3, 8]",
  "    dispatch(6)",
  "",
  "_llint_op_tail_call:",
  "    loadpFromInstruction(1, t0)",
  "    prepareForTailCall(t0, t1, t2, t3)",
  "",
  "_llint_op_loop_hint:",
  "    checkSwitchToJIT(",
  "        10,",
  "        macro ()",
  "            callOpcodeSlowPath(_llint_replace)",
  "        end)",
  "    assert(macro (ok) bilt t0, 1024, ok end)",
  "    dispatch(1)",
  "",
  "_llint_op_debug:",
  "    loadp CodeBlock[cfr], t0",
  "    loadi CodeBlock::m_debuggerRequests[t0], t0",
  "    btiz t0, .opDebugDone",
  "    callOpcodeSlowPath(_llint_slow_path_debug)",
  ".opDebugDone:",
  "    dispatch(constexpr op_debug_length)",
  "",
  "_llint_op_ret:",
  "    restoreCalleeSavesUsedByLLInt()",
  "    restoreCallerPCAndCFR()",
  "    ret",
  "",
  "include InitBytecodes",
  "",
), "\n");

const asmFiles: Dict<string, string> = dict<string, string>()
  .set("LowLevelInterpreter.asm", lowLevelInterpreterAsm)
  .set("InitBytecodes.asm", initBytecodesAsm);

const x64Settings: Dict<string, boolean> = makeSet(list("JSVALUE64", "X86_64", "ASSERT_ENABLED"));
const arm64Settings: Dict<string, boolean> = makeSet(list("JSVALUE64", "ARM64", "ASSERT_ENABLED"));

const zeroStats: LowerStats = {
  instrCount: 0, branchCount: 0, termCount: 0, addrCount: 0,
  structCount: 0, labelCount: 0, constFolded: 0, hash: 0,
};

type RunSummary = {
  dumpLines: Int;
  dumpHash: Int;
  instrTotal: Int;
  branchTotal: Int;
  addrTotal: Int;
  structTotal: Int;
  foldTotal: Int;
  lowerHash: Int;
};

const runIteration = (acc: RunSummary): RunSummary => {
  const ast = parseFile(lowLevelInterpreterAsm, asmFiles);
  const dumped = dumpSeq(ast);
  const dLines = dumped.split("\n").len();
  const dHash = hashStr(dumped, 0);

  const envX64: LowerEnv = { settings: x64Settings, consts: dict<string, Op>(), macros: dict<string, MacroEntry>() };
  const sX64 = lowerNodes(ast, 0, envX64, zeroStats, 0).stats;

  const envArm64: LowerEnv = { settings: arm64Settings, consts: dict<string, Op>(), macros: dict<string, MacroEntry>() };
  const sArm64 = lowerNodes(ast, 0, envArm64, zeroStats, 0).stats;

  return {
    dumpLines: acc.dumpLines + dLines,
    dumpHash: acc.dumpHash.mulWrapping(131).addWrapping(dHash).and(0x7fffffff),
    instrTotal: acc.instrTotal + sX64.instrCount + sArm64.instrCount,
    branchTotal: acc.branchTotal + sX64.branchCount + sArm64.branchCount,
    addrTotal: acc.addrTotal + sX64.addrCount + sArm64.addrCount,
    structTotal: acc.structTotal + sX64.structCount + sArm64.structCount,
    foldTotal: acc.foldTotal + sX64.constFolded + sArm64.constFolded,
    lowerHash: acc.lowerHash.mulWrapping(131).addWrapping(sX64.hash).mulWrapping(31).addWrapping(sArm64.hash).and(0x7fffffff),
  };
};

const runRounds = (n: Int, acc: RunSummary): string =>
  n <= 0
    ? `${acc.dumpLines.show()} ${acc.dumpHash.show()} ${acc.instrTotal.show()} ${acc.branchTotal.show()} ${acc.addrTotal.show()} ${acc.structTotal.show()} ${acc.foldTotal.show()} ${acc.lowerHash.show()}`
    : runRounds(n - 1, runIteration(acc));

const emptySummary: RunSummary = {
  dumpLines: 0, dumpHash: 0, instrTotal: 0, branchTotal: 0,
  addrTotal: 0, structTotal: 0, foldTotal: 0, lowerHash: 0,
};

export const main: Main = runRounds(120, emptySummary);
